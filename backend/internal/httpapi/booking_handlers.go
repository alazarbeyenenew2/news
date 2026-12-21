package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/medicine-finder/backend/internal/store"
)

type bookingReq struct {
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

// POST /api/items/{id}/book — customer reserves an item (pending).
func (s *Server) handleCreateBooking(w http.ResponseWriter, r *http.Request) {
	var req bookingReq
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	bk, err := s.store.CreateBooking(r.Context(), store.BookingInput{
		ItemID: chi.URLParam(r, "id"),
		UserID: claimsFrom(r.Context()).Subject,
		Start:  req.StartDate,
		End:    req.EndDate,
	})
	switch err {
	case nil:
		writeJSON(w, http.StatusOK, map[string]any{"booking": bk})
	case store.ErrBadDates:
		writeErr(w, http.StatusBadRequest, "please pick valid rental dates")
	case store.ErrItemUnavailable:
		writeErr(w, http.StatusConflict, "this item isn't available for those dates")
	case store.ErrNotFound:
		writeErr(w, http.StatusNotFound, "item not found")
	default:
		serverError(w, "could not create booking", err)
	}
}

// GET /api/bookings — the customer's bookings.
func (s *Server) handleCustomerBookings(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListCustomerBookings(r.Context(), claimsFrom(r.Context()).Subject)
	if err != nil {
		serverError(w, "could not load bookings", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bookings": list, "count": len(list)})
}

// POST /api/bookings/{id}/cancel — customer cancels before pickup.
func (s *Server) handleCancelBooking(w http.ResponseWriter, r *http.Request) {
	err := s.store.CancelBooking(r.Context(), claimsFrom(r.Context()).Subject, chi.URLParam(r, "id"))
	switch err {
	case nil:
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	case store.ErrBadTransition:
		writeErr(w, http.StatusConflict, "this booking can no longer be cancelled")
	default:
		serverError(w, "could not cancel booking", err)
	}
}

// GET /api/renter/bookings — bookings for the renter's shop.
func (s *Server) handleRenterBookings(w http.ResponseWriter, r *http.Request) {
	sh, err := s.renterShop(r)
	if err == store.ErrNotFound {
		writeErr(w, http.StatusBadRequest, "register your shop first")
		return
	} else if err != nil {
		serverError(w, "could not load shop", err)
		return
	}
	list, err := s.store.ListShopBookings(r.Context(), sh.ID)
	if err != nil {
		serverError(w, "could not load bookings", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bookings": list, "count": len(list)})
}

// POST /api/renter/bookings/{id}/{action} — confirm | decline | pickup | return.
func (s *Server) handleRenterBookingAction(w http.ResponseWriter, r *http.Request) {
	sh, err := s.renterShop(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "register your shop first")
		return
	}
	err = s.store.RenterBookingAction(r.Context(), sh.ID, chi.URLParam(r, "id"), chi.URLParam(r, "action"))
	switch err {
	case nil:
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	case store.ErrBadTransition:
		writeErr(w, http.StatusConflict, "that action isn't allowed for this booking")
	case store.ErrNotFound:
		writeErr(w, http.StatusNotFound, "booking not found")
	default:
		serverError(w, "could not update booking", err)
	}
}
