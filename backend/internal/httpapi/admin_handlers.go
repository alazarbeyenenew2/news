package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/medicine-finder/backend/internal/domain"
	"github.com/medicine-finder/backend/internal/store"
)

// GET /api/admin/overview
func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	o, err := s.store.Overview(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "overview failed")
		return
	}
	writeJSON(w, http.StatusOK, o)
}

// GET /api/admin/pharmacies?status=&limit=&offset=
func (s *Server) handleAdminListPharmacies(w http.ResponseWriter, r *http.Request) {
	qp := r.URL.Query()
	limit, _ := strconv.Atoi(qp.Get("limit"))
	offset, _ := strconv.Atoi(qp.Get("offset"))
	list, err := s.store.ListPharmacies(r.Context(), qp.Get("status"), limit, offset)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "list failed")
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// GET /api/admin/pharmacies/{id}
func (s *Server) handleAdminGetPharmacy(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	ph, err := s.store.GetPharmacy(r.Context(), id)
	if err == store.ErrNotFound {
		writeErr(w, http.StatusNotFound, "not found")
		return
	} else if err != nil {
		writeErr(w, http.StatusInternalServerError, "lookup failed")
		return
	}
	products, _ := s.store.ListProductsByPharmacy(r.Context(), id)
	writeJSON(w, http.StatusOK, map[string]any{"pharmacy": ph, "products": products})
}

// POST /api/admin/pharmacies/{id}/approve
func (s *Server) handleApprove(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	claims := claimsFrom(r.Context())
	if err := s.store.SetApproval(r.Context(), id, claims.Subject, true, ""); err != nil {
		writeErr(w, http.StatusInternalServerError, "approve failed")
		return
	}
	// Let the owner know (best effort).
	if s.pharmacyBot.Enabled() {
		if ph, err := s.store.GetPharmacy(r.Context(), id); err == nil {
			go s.pharmacyBot.SendMessage(r.Context(), ph.OwnerTelegramID,
				"✅ Your pharmacy <b>"+ph.Name+"</b> has been approved and is now live in search.", nil)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// POST /api/admin/pharmacies/{id}/reject  body {reason}
func (s *Server) handleReject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	claims := claimsFrom(r.Context())
	var req struct {
		Reason string `json:"reason"`
	}
	_ = decode(r, &req)
	if err := s.store.SetApproval(r.Context(), id, claims.Subject, false, req.Reason); err != nil {
		writeErr(w, http.StatusInternalServerError, "reject failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// POST /api/admin/pharmacies/{id}/trial  body {days}
func (s *Server) handleSetTrial(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Days int `json:"days"`
	}
	if err := decode(r, &req); err != nil || req.Days <= 0 {
		writeErr(w, http.StatusBadRequest, "days must be a positive integer")
		return
	}
	if err := s.store.SetTrial(r.Context(), id, req.Days); err != nil {
		writeErr(w, http.StatusInternalServerError, "set trial failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// POST /api/admin/pharmacies/{id}/flag  body {flagged}
func (s *Server) handleFlag(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Flagged bool `json:"flagged"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.SetFlagged(r.Context(), id, req.Flagged); err != nil {
		writeErr(w, http.StatusInternalServerError, "flag failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// GET /api/admin/verifications
func (s *Server) handleAdminVerifications(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListVerifications(r.Context(), 100)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "list failed")
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func analyticsParams(r *http.Request) (days, limit int) {
	days, _ = strconv.Atoi(r.URL.Query().Get("days"))
	if days <= 0 {
		days = 30
	}
	limit, _ = strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 20
	}
	return
}

// GET /api/admin/analytics/most-searched
func (s *Server) handleMostSearched(w http.ResponseWriter, r *http.Request) {
	days, limit := analyticsParams(r)
	list, err := s.store.MostSearched(r.Context(), days, limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "query failed")
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// GET /api/admin/analytics/not-found
func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	days, limit := analyticsParams(r)
	list, err := s.store.NotFound(r.Context(), days, limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "query failed")
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// GET /api/admin/settings
func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	all, err := s.store.AllSettings(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "lookup failed")
		return
	}
	writeJSON(w, http.StatusOK, all)
}

// PUT /api/admin/settings/{key}
func (s *Server) handleUpdateSetting(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	var value json.RawMessage
	if err := decode(r, &value); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON value")
		return
	}
	if err := s.store.UpdateSetting(r.Context(), key, value); err != nil {
		writeErr(w, http.StatusInternalServerError, "update failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// GET /api/admin/medicines?limit=&offset=
func (s *Server) handleAdminListMedicines(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	list, err := s.store.ListMedicines(r.Context(), limit, offset)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "list failed")
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// POST /api/admin/medicines
func (s *Server) handleAdminCreateMedicine(w http.ResponseWriter, r *http.Request) {
	var m domain.Medicine
	if err := decode(r, &m); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if m.GenericName == "" {
		writeErr(w, http.StatusBadRequest, "generic_name is required")
		return
	}
	created, err := s.store.CreateMedicine(r.Context(), &m)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "create failed")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}
