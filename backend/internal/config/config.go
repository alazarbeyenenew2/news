package config

import (
	"os"
	"strconv"
	"strings"
)

// Config holds all runtime configuration, loaded from environment variables.
type Config struct {
	DatabaseURL string
	HTTPAddr    string
	JWTSecret   string
	CORSOrigins []string

	UserBotToken     string
	PharmacyBotToken string
	PublicBaseURL    string

	// Directory where uploaded images are stored and served from /uploads.
	UploadDir string

	// Bootstrap admin: if set and no admin exists, one is created on boot.
	AdminEmail    string
	AdminPassword string

	// Stock-verification defaults (admin can override per-pharmacy later).
	VerifyAutoHideHours int
	VerifyMinReports    int

	// Seed sample pharmacies + products on boot (testing only). Each seeded
	// pharmacy gets an email/password login (shared SeedPassword).
	SeedSampleData bool
	SeedPassword   string

	// Telegram usernames (without @) that are auto-approved as shop owners and
	// may post freely.
	SuperOwnerUsernames []string
}

// Load reads configuration from the environment, applying sensible defaults.
func Load() Config {
	return Config{
		DatabaseURL:         env("DATABASE_URL", "postgres://pharmacy:pharmacy@localhost:5432/pharmacy?sslmode=disable"),
		HTTPAddr:            env("HTTP_ADDR", ":8080"),
		JWTSecret:           env("JWT_SECRET", "change-me"),
		CORSOrigins:         splitCSV(env("CORS_ORIGINS", "http://localhost:3000,http://localhost:3001,http://localhost:3002")),
		UserBotToken:        env("USER_BOT_TOKEN", ""),
		PharmacyBotToken:    env("PHARMACY_BOT_TOKEN", ""),
		PublicBaseURL:       env("PUBLIC_BASE_URL", ""),
		UploadDir:           env("UPLOAD_DIR", "./uploads"),
		AdminEmail:          env("ADMIN_EMAIL", ""),
		AdminPassword:       env("ADMIN_PASSWORD", ""),
		VerifyAutoHideHours: envInt("VERIFY_AUTOHIDE_HOURS", 24),
		VerifyMinReports:    envInt("VERIFY_MIN_REPORTS", 2),
		SeedSampleData:      envBool("SEED_SAMPLE_DATA", false),
		SeedPassword:        env("SEED_PASSWORD", "pharma1234"),
		SuperOwnerUsernames: splitCSV(strings.ToLower(env("SUPER_OWNER_USERNAMES", "alazarbeyene"))),
	}
}

func envBool(key string, def bool) bool {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "1", "true", "yes", "on":
			return true
		case "0", "false", "no", "off":
			return false
		}
	}
	return def
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
