package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/medicine-finder/backend/internal/domain"
	"github.com/medicine-finder/backend/internal/store"
	"github.com/medicine-finder/backend/internal/telegram"
)

// minSearchResults is the number of nearby matches the expanding search tries
// to reach before it stops widening the radius.
const minSearchResults = 5

// GET /api/medicines/search?q=... — typeahead over the medicine catalog.
func (s *Server) handleMedicineSearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if len(q) < 2 {
		writeJSON(w, http.StatusOK, []any{})
		return
	}
	meds, err := s.store.SearchMedicines(r.Context(), q, 15)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "search failed")
		return
	}
	writeJSON(w, http.StatusOK, meds)
}

// GET /api/search?q=&medicine_id=&lat=&lng=&radius=&sort= — nearby availability.
func (s *Server) handleNearbySearch(w http.ResponseWriter, r *http.Request) {
	qp := r.URL.Query()
	lat, errLat := strconv.ParseFloat(qp.Get("lat"), 64)
	lng, errLng := strconv.ParseFloat(qp.Get("lng"), 64)
	if errLat != nil || errLng != nil {
		writeErr(w, http.StatusBadRequest, "lat and lng are required")
		return
	}
	sp := store.SearchParams{
		Query:       qp.Get("q"),
		Lat:         lat,
		Lng:         lng,
		SortByPrice: qp.Get("sort") == "price",
	}
	if mid := qp.Get("medicine_id"); mid != "" {
		sp.MedicineID = &mid
	}
	if sp.Query == "" && sp.MedicineID == nil {
		writeErr(w, http.StatusBadRequest, "q or medicine_id is required")
		return
	}

	// By default, expand the radius from the user's location until we have at
	// least minSearchResults, capped to Ethiopia. An explicit radius forces a
	// single fixed-radius search instead.
	var (
		results []domain.SearchResult
		radiusM float64
		err     error
	)
	if radius, perr := strconv.ParseFloat(qp.Get("radius"), 64); perr == nil && radius > 0 {
		sp.RadiusM = radius
		radiusM = radius
		results, err = s.store.SearchNearby(r.Context(), sp)
	} else {
		results, radiusM, err = s.store.SearchNearbyExpanding(r.Context(), sp, minSearchResults)
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "search failed")
		return
	}

	// Log the search for analytics (demand data).
	go func(q string, mid *string, lat, lng float64, n int) {
		s.store.LogSearch(context.Background(), q, mid, nil, &lat, &lng, n)
	}(firstNonEmpty(sp.Query, qp.Get("medicine_id")), sp.MedicineID, lat, lng, len(results))

	writeJSON(w, http.StatusOK, map[string]any{
		"results":   results,
		"radius_m":  radiusM,
		"count":     len(results),
		"maxed_out": radiusM >= store.MaxEthiopiaRadiusM && len(results) < minSearchResults,
	})
}

// GET /api/pharmacies/nearby?lat=&lng=&radius=&limit= — all listed pharmacies
// around the user, for the map view (independent of any medicine).
func (s *Server) handleNearbyPharmacies(w http.ResponseWriter, r *http.Request) {
	qp := r.URL.Query()
	lat, errLat := strconv.ParseFloat(qp.Get("lat"), 64)
	lng, errLng := strconv.ParseFloat(qp.Get("lng"), 64)
	if errLat != nil || errLng != nil {
		writeErr(w, http.StatusBadRequest, "lat and lng are required")
		return
	}
	radius, _ := strconv.ParseFloat(qp.Get("radius"), 64)
	limit, _ := strconv.Atoi(qp.Get("limit"))

	pharmacies, err := s.store.ListPharmaciesNearby(r.Context(), lat, lng, radius, limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "lookup failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"pharmacies": pharmacies,
		"count":      len(pharmacies),
	})
}

// GET /api/pharmacies/{id} — public pharmacy detail with its visible products.
func (s *Server) handlePharmacyPublic(w http.ResponseWriter, r *http.Request) {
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
	// Only expose active, non-hidden products publicly.
	visible := products[:0]
	for _, p := range products {
		if p.IsActive && !p.AutoHidden {
			visible = append(visible, p)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"pharmacy": ph,
		"products": visible,
		"is_open":  store.IsOpenNow(ph.OpeningHours),
	})
}

// POST /api/products/{id}/report — user reports a product as not available.
func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	productID := chi.URLParam(r, "id")
	claims := claimsFrom(r.Context())

	autoHideHours, _ := s.store.VerificationConfig(r.Context())
	res, err := s.store.AddReport(r.Context(), productID, claims.TelegramID, autoHideHours)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not record report")
		return
	}

	// Notify the pharmacy owner on the first report of a round.
	if res.FirstReport && s.pharmacyBot.Enabled() {
		go s.notifyOwnerOfReport(context.Background(), productID)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "report_count": res.ReportCount})
}

func (s *Server) notifyOwnerOfReport(ctx context.Context, productID string) {
	name, pharmacyName, ownerID, err := s.store.ProductOwner(ctx, productID)
	if err != nil {
		return
	}
	text := fmt.Sprintf(
		"⚠️ A customer reported that <b>%s</b> may be out of stock at <b>%s</b>.\n\nDo you still have it?",
		name, pharmacyName)
	kb := &telegram.InlineKeyboard{InlineKeyboard: [][]telegram.InlineButton{{
		{Text: "✅ Yes, we have it", CallbackData: "verify:have:" + productID},
		{Text: "❌ Out of stock", CallbackData: "verify:out:" + productID},
	}}}
	_ = s.pharmacyBot.SendMessage(ctx, ownerID, text, kb)
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
