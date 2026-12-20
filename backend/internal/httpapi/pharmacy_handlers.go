package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/medicine-finder/backend/internal/domain"
	"github.com/medicine-finder/backend/internal/store"
)

type pharmacyReq struct {
	Name               string              `json:"name"`
	OwnerName          string              `json:"owner_name"`
	Phone              string              `json:"phone"`
	LicenseNumber      string              `json:"license_number"`
	LicensePhotoURL    string              `json:"license_photo_url"`
	StorefrontPhotoURL string              `json:"storefront_photo_url"`
	Lat                *float64            `json:"lat"`
	Lng                *float64            `json:"lng"`
	Address            string              `json:"address"`
	OpeningHours       domain.OpeningHours `json:"opening_hours"`
}

func (p pharmacyReq) toInput() store.PharmacyInput {
	return store.PharmacyInput{
		Name:               p.Name,
		OwnerName:          p.OwnerName,
		Phone:              p.Phone,
		LicenseNumber:      p.LicenseNumber,
		LicensePhotoURL:    p.LicensePhotoURL,
		StorefrontPhotoURL: p.StorefrontPhotoURL,
		Lat:                p.Lat,
		Lng:                p.Lng,
		Address:            p.Address,
		OpeningHours:       p.OpeningHours,
	}
}

// GET /api/pharmacy/me
func (s *Server) handlePharmacyMe(w http.ResponseWriter, r *http.Request) {
	claims := claimsFrom(r.Context())
	ph, err := s.store.GetPharmacyByOwner(r.Context(), claims.TelegramID)
	if err == store.ErrNotFound {
		writeJSON(w, http.StatusOK, map[string]any{"registered": false})
		return
	} else if err != nil {
		writeErr(w, http.StatusInternalServerError, "lookup failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"registered": true, "pharmacy": ph})
}

// POST /api/pharmacy
func (s *Server) handlePharmacyRegister(w http.ResponseWriter, r *http.Request) {
	claims := claimsFrom(r.Context())
	if existing, _ := s.store.GetPharmacyByOwner(r.Context(), claims.TelegramID); existing != nil {
		writeErr(w, http.StatusConflict, "pharmacy already registered")
		return
	}
	var req pharmacyReq
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Name == "" {
		writeErr(w, http.StatusBadRequest, "name is required")
		return
	}
	trialDays := s.store.TrialDays(r.Context())
	ph, err := s.store.CreatePharmacy(r.Context(), claims.TelegramID, req.toInput(), trialDays)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not register")
		return
	}
	writeJSON(w, http.StatusCreated, ph)
}

// PUT /api/pharmacy
func (s *Server) handlePharmacyUpdate(w http.ResponseWriter, r *http.Request) {
	claims := claimsFrom(r.Context())
	ph, err := s.store.GetPharmacyByOwner(r.Context(), claims.TelegramID)
	if err != nil {
		writeErr(w, http.StatusNotFound, "no pharmacy to update")
		return
	}
	var req pharmacyReq
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := s.store.UpdatePharmacy(r.Context(), ph.ID, req.toInput())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "update failed")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// --- products ---

type productReq struct {
	MedicineID *string  `json:"medicine_id"`
	CustomName string   `json:"custom_name"`
	Price      *float64 `json:"price"`
	Currency   string   `json:"currency"`
	PhotoURL   string   `json:"photo_url"`
}

func (p productReq) toInput() store.ProductInput {
	return store.ProductInput{
		MedicineID: p.MedicineID,
		CustomName: p.CustomName,
		Price:      p.Price,
		Currency:   p.Currency,
		PhotoURL:   p.PhotoURL,
	}
}

func (s *Server) ownPharmacy(r *http.Request) (*domain.Pharmacy, error) {
	claims := claimsFrom(r.Context())
	return s.store.GetPharmacyByOwner(r.Context(), claims.TelegramID)
}

// GET /api/pharmacy/products
func (s *Server) handleListOwnProducts(w http.ResponseWriter, r *http.Request) {
	ph, err := s.ownPharmacy(r)
	if err != nil {
		writeErr(w, http.StatusNotFound, "register your pharmacy first")
		return
	}
	products, err := s.store.ListProductsByPharmacy(r.Context(), ph.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "list failed")
		return
	}
	writeJSON(w, http.StatusOK, products)
}

// POST /api/pharmacy/products
func (s *Server) handleCreateProduct(w http.ResponseWriter, r *http.Request) {
	ph, err := s.ownPharmacy(r)
	if err != nil {
		writeErr(w, http.StatusNotFound, "register your pharmacy first")
		return
	}
	var req productReq
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.MedicineID == nil && req.CustomName == "" {
		writeErr(w, http.StatusBadRequest, "medicine_id or custom_name is required")
		return
	}
	p, err := s.store.CreateProduct(r.Context(), ph.ID, req.toInput())
	if err != nil {
		serverError(w, "could not add product", err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

// PUT /api/pharmacy/products/{id}
func (s *Server) handleUpdateProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !s.assertOwnsProduct(w, r, id) {
		return
	}
	var req productReq
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	p, err := s.store.UpdateProduct(r.Context(), id, req.toInput())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "update failed")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

type activeReq struct {
	Active bool `json:"active"`
}

// PATCH /api/pharmacy/products/{id}/active
func (s *Server) handleSetActive(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !s.assertOwnsProduct(w, r, id) {
		return
	}
	var req activeReq
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.SetProductActive(r.Context(), id, req.Active); err != nil {
		writeErr(w, http.StatusInternalServerError, "update failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "active": req.Active})
}

// DELETE /api/pharmacy/products/{id}
func (s *Server) handleDeleteProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !s.assertOwnsProduct(w, r, id) {
		return
	}
	if err := s.store.DeleteProduct(r.Context(), id); err != nil {
		writeErr(w, http.StatusInternalServerError, "delete failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) assertOwnsProduct(w http.ResponseWriter, r *http.Request, productID string) bool {
	claims := claimsFrom(r.Context())
	ok, err := s.store.OwnsProduct(r.Context(), productID, claims.TelegramID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "lookup failed")
		return false
	}
	if !ok {
		writeErr(w, http.StatusForbidden, "not your product")
		return false
	}
	return true
}

// POST /api/pharmacy/verify/{productID}  body {have: bool}
func (s *Server) handleOwnerRespond(w http.ResponseWriter, r *http.Request) {
	productID := chi.URLParam(r, "productID")
	if !s.assertOwnsProduct(w, r, productID) {
		return
	}
	var req struct {
		Have bool `json:"have"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.OwnerRespond(r.Context(), productID, req.Have); err != nil {
		writeErr(w, http.StatusInternalServerError, "could not record response")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "kept_visible": req.Have})
}

// --- subscription & payments ---

// GET /api/pharmacy/subscription
func (s *Server) handleGetSubscription(w http.ResponseWriter, r *http.Request) {
	ph, err := s.ownPharmacy(r)
	if err != nil {
		writeErr(w, http.StatusNotFound, "register your pharmacy first")
		return
	}
	sub, err := s.store.GetSubscription(r.Context(), ph.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "lookup failed")
		return
	}
	writeJSON(w, http.StatusOK, sub)
}

// GET /api/pharmacy/payments
func (s *Server) handleListPayments(w http.ResponseWriter, r *http.Request) {
	ph, err := s.ownPharmacy(r)
	if err != nil {
		writeErr(w, http.StatusNotFound, "register your pharmacy first")
		return
	}
	payments, err := s.store.ListPayments(r.Context(), ph.ID, 50)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "lookup failed")
		return
	}
	writeJSON(w, http.StatusOK, payments)
}

type checkoutReq struct {
	Provider string `json:"provider"` // telebirr | chapa
}

// POST /api/pharmacy/payments/checkout — begin a subscription payment.
//
// This returns the amount and a provider checkout URL. In production the
// provider (Telebirr/Chapa) calls back to /api/payments/webhook/{provider}
// on success, which records the payment and extends the subscription.
func (s *Server) handleCheckout(w http.ResponseWriter, r *http.Request) {
	ph, err := s.ownPharmacy(r)
	if err != nil {
		writeErr(w, http.StatusNotFound, "register your pharmacy first")
		return
	}
	var req checkoutReq
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Provider != "telebirr" && req.Provider != "chapa" {
		writeErr(w, http.StatusBadRequest, "provider must be telebirr or chapa")
		return
	}

	var cfg struct {
		MonthlyPrice float64 `json:"monthly_price"`
		Currency     string  `json:"currency"`
	}
	_ = s.store.GetSetting(r.Context(), "subscription", &cfg)
	if cfg.MonthlyPrice == 0 {
		cfg.MonthlyPrice = 500
	}
	if cfg.Currency == "" {
		cfg.Currency = "ETB"
	}

	// NOTE: integrate the real provider SDK here to create a hosted checkout.
	writeJSON(w, http.StatusOK, map[string]any{
		"pharmacy_id":  ph.ID,
		"provider":     req.Provider,
		"amount":       cfg.MonthlyPrice,
		"currency":     cfg.Currency,
		"checkout_url": "", // filled by provider integration (Phase 2)
		"instructions": "Payment provider integration pending. On success the provider calls the payment webhook.",
	})
}
