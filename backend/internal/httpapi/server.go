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

// Server wires the HTTP handlers to the store, auth and the Telegram bot.
type Server struct {
	cfg   config.Config
	store *store.Store
	jwt   *auth.Manager
	bot   *telegram.Bot // customer/notification bot
}

func NewServer(cfg config.Config, st *store.Store, jwt *auth.Manager, bot *telegram.Bot) *Server {
	return &Server{cfg: cfg, store: st, jwt: jwt, bot: bot}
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

	// Uploaded images (public, read-only).
	r.Get("/uploads/*", s.serveUploads)

	r.Route("/api", func(r chi.Router) {
		// ---- Customer Mini App (storefront) ----
		r.Post("/auth/telegram", s.handleCustomerAuth)
		r.Get("/home", s.handleHome)
		r.Get("/categories", s.handleListCategories)
		r.Get("/items", s.handleListItems)
		r.Get("/items/{id}", s.handleGetItem)
		r.Get("/shops/nearby", s.handleShopsNearby)
		r.Get("/shops/{id}", s.handleGetShop)
		r.Group(func(r chi.Router) {
			r.Use(s.requireRole(auth.RoleCustomer))
			r.Get("/wishlist", s.handleGetWishlist)
			r.Post("/items/{id}/wishlist", s.handleAddWishlist)
			r.Delete("/items/{id}/wishlist", s.handleRemoveWishlist)
			r.Post("/items/{id}/book", s.handleCreateBooking)
			r.Get("/bookings", s.handleCustomerBookings)
			r.Post("/bookings/{id}/cancel", s.handleCancelBooking)
		})

		// ---- Renter Mini App ----
		r.Post("/renter/auth/telegram", s.handleRenterAuth)
		r.Post("/renter/login", s.handleRenterLogin) // email/password (seeded/test accounts)
		r.Group(func(r chi.Router) {
			r.Use(s.requireRole(auth.RoleRenter))
			r.Get("/renter/me", s.handleRenterMe)
			r.Post("/renter", s.handleRenterRegister)
			r.Post("/renter/upload", s.handleRenterUploadImage)
			r.Get("/renter/items", s.handleRenterItems)
			r.Post("/renter/items", s.handleRenterCreateItem)
			r.Put("/renter/items/{id}", s.handleRenterUpdateItem)
			r.Patch("/renter/items/{id}/status", s.handleRenterItemStatus)
			r.Delete("/renter/items/{id}", s.handleRenterDeleteItem)
			r.Get("/renter/bookings", s.handleRenterBookings)
			r.Post("/renter/bookings/{id}/{action}", s.handleRenterBookingAction)
		})

		// ---- Admin web ----
		r.Post("/admin/login", s.handleAdminLogin)
		r.Group(func(r chi.Router) {
			r.Use(s.requireRole(auth.RoleAdmin))
			r.Get("/admin/overview", s.handleOverview)
			r.Get("/admin/shops", s.handleAdminListShops)
			r.Get("/admin/shops/{id}", s.handleAdminGetShop)
			r.Post("/admin/shops/{id}/approve", s.handleApproveShop)
			r.Post("/admin/shops/{id}/reject", s.handleRejectShop)
			r.Get("/admin/categories", s.handleAdminListCategories)
			r.Post("/admin/categories", s.handleAdminCreateCategory)
		})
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
