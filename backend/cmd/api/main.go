package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/medicine-finder/backend/internal/auth"
	"github.com/medicine-finder/backend/internal/config"
	"github.com/medicine-finder/backend/internal/db"
	"github.com/medicine-finder/backend/internal/httpapi"
	"github.com/medicine-finder/backend/internal/store"
	"github.com/medicine-finder/backend/internal/telegram"
	"github.com/medicine-finder/backend/internal/worker"
)

func main() {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	st := store.New(pool)
	bootstrapAdmin(ctx, st, cfg)
	seedSampleData(ctx, st, cfg)

	jwtMgr := auth.NewManager(cfg.JWTSecret)
	userBot := telegram.NewBot(cfg.UserBotToken)
	pharmacyBot := telegram.NewBot(cfg.PharmacyBotToken)

	// Register the pharmacy-bot webhook if we have a public URL.
	if cfg.PublicBaseURL != "" && pharmacyBot.Enabled() {
		hookURL := strings.TrimRight(cfg.PublicBaseURL, "/") + "/api/telegram/webhook/pharmacy"
		if err := pharmacyBot.SetWebhook(ctx, hookURL); err != nil {
			log.Printf("set pharmacy webhook: %v", err)
		} else {
			log.Printf("pharmacy webhook set to %s", hookURL)
		}
	}

	// Background maintenance sweeps.
	go worker.Run(ctx, st, pharmacyBot, time.Hour)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpapi.NewServer(cfg, st, jwtMgr, userBot, pharmacyBot).Router(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("listening on %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

// bootstrapAdmin creates the first admin from env if none exists yet.
func bootstrapAdmin(ctx context.Context, st *store.Store, cfg config.Config) {
	n, err := st.CountAdmins(ctx)
	if err != nil {
		log.Printf("count admins: %v", err)
		return
	}
	if n > 0 || cfg.AdminEmail == "" || cfg.AdminPassword == "" {
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("hash admin password: %v", err)
		return
	}
	if _, err := st.CreateAdmin(ctx, cfg.AdminEmail, string(hash), "Owner"); err != nil {
		log.Printf("create admin: %v", err)
		return
	}
	log.Printf("bootstrapped admin: %s", cfg.AdminEmail)
}

// seedSampleData loads sample pharmacies, products and logins when
// SEED_SAMPLE_DATA is enabled (testing only). Idempotent.
func seedSampleData(ctx context.Context, st *store.Store, cfg config.Config) {
	if !cfg.SeedSampleData {
		return
	}
	// Long trial so seeded pharmacies stay listed throughout testing.
	seeded, err := st.SeedSampleData(ctx, cfg.SeedPassword, 3650)
	if err != nil {
		log.Printf("seed sample data: %v", err)
		return
	}
	if len(seeded) == 0 {
		log.Printf("seed sample data: already present, skipping")
		return
	}
	log.Printf("seeded %d sample pharmacies (login password: %q):", len(seeded), cfg.SeedPassword)
	for _, p := range seeded {
		log.Printf("  %-26s %s", p.Name, p.Email)
	}
}
