package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/medicine-finder/backend/internal/auth"
	"github.com/medicine-finder/backend/internal/config"
	"github.com/medicine-finder/backend/internal/store"
	"github.com/medicine-finder/backend/internal/telegram"
)

// Server wires the HTTP handlers to the store, auth and Telegram bots.
type Server struct {
	cfg         config.Config
	store       *store.Store
	jwt         *auth.Manager
	userBot     *telegram.Bot
	pharmacyBot *telegram.Bot
}

func NewServer(cfg config.Config, st *store.Store, jwt *auth.Manager, userBot, pharmacyBot *telegram.Bot) *Server {
	return &Server{cfg: cfg, store: st, jwt: jwt, userBot: userBot, pharmacyBot: pharmacyBot}
}

// Router builds the full HTTP route tree.
func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(30 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   s.cfg.CORSOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })

	r.Route("/api", func(r chi.Router) {
		// ---- User Mini App ----
		r.Post("/auth/telegram", s.handleUserAuth)
		r.Get("/medicines/search", s.handleMedicineSearch)
		r.Get("/search", s.handleNearbySearch)
		r.Get("/pharmacies/nearby", s.handleNearbyPharmacies)
		r.Get("/pharmacies/{id}", s.handlePharmacyPublic)
		r.Group(func(r chi.Router) {
			r.Use(s.requireRole(auth.RoleUser))
			r.Post("/products/{id}/report", s.handleReport)
		})

		// ---- Pharmacy Mini App ----
		r.Post("/pharmacy/auth/telegram", s.handlePharmacyAuth)
		r.Post("/pharmacy/login", s.handlePharmacyLogin) // email/password (seeded/test accounts)
		r.Group(func(r chi.Router) {
			r.Use(s.requireRole(auth.RolePharmacy))
			r.Get("/pharmacy/me", s.handlePharmacyMe)
			r.Post("/pharmacy", s.handlePharmacyRegister)
			r.Put("/pharmacy", s.handlePharmacyUpdate)
			r.Get("/pharmacy/products", s.handleListOwnProducts)
			r.Post("/pharmacy/products", s.handleCreateProduct)
			r.Put("/pharmacy/products/{id}", s.handleUpdateProduct)
			r.Patch("/pharmacy/products/{id}/active", s.handleSetActive)
			r.Delete("/pharmacy/products/{id}", s.handleDeleteProduct)
			r.Get("/pharmacy/subscription", s.handleGetSubscription)
			r.Get("/pharmacy/payments", s.handleListPayments)
			r.Post("/pharmacy/payments/checkout", s.handleCheckout)
			r.Post("/pharmacy/verify/{productID}", s.handleOwnerRespond)
		})

		// ---- Admin web ----
		r.Post("/admin/login", s.handleAdminLogin)
		r.Group(func(r chi.Router) {
			r.Use(s.requireRole(auth.RoleAdmin))
			r.Get("/admin/overview", s.handleOverview)
			r.Get("/admin/pharmacies", s.handleAdminListPharmacies)
			r.Get("/admin/pharmacies/{id}", s.handleAdminGetPharmacy)
			r.Post("/admin/pharmacies/{id}/approve", s.handleApprove)
			r.Post("/admin/pharmacies/{id}/reject", s.handleReject)
			r.Post("/admin/pharmacies/{id}/trial", s.handleSetTrial)
			r.Post("/admin/pharmacies/{id}/flag", s.handleFlag)
			r.Get("/admin/verifications", s.handleAdminVerifications)
			r.Get("/admin/analytics/most-searched", s.handleMostSearched)
			r.Get("/admin/analytics/not-found", s.handleNotFound)
			r.Get("/admin/settings", s.handleGetSettings)
			r.Put("/admin/settings/{key}", s.handleUpdateSetting)
			r.Get("/admin/medicines", s.handleAdminListMedicines)
			r.Post("/admin/medicines", s.handleAdminCreateMedicine)
		})

		// ---- Payment provider callbacks (Telebirr / Chapa) ----
		r.Post("/payments/webhook/{provider}", s.handlePaymentWebhook)

		// ---- Telegram webhook (pharmacy bot inline-button callbacks) ----
		r.Post("/telegram/webhook/pharmacy", s.handlePharmacyWebhook)
	})

	return r
}

// ---- response helpers ----

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

type apiError struct {
	Error string `json:"error"`
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, apiError{Error: msg})
}

// serverError logs the underlying error (which may contain SQL detail) and
// returns a generic 500 to the client.
func serverError(w http.ResponseWriter, msg string, err error) {
	log.Printf("500 %s: %v", msg, err)
	writeJSON(w, http.StatusInternalServerError, apiError{Error: msg})
}

func decode(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return errors.New("invalid request body")
	}
	return nil
}
