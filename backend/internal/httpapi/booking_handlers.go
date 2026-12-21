package httpapi

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/medicine-finder/backend/internal/store"
)

func nameOr(name, fallback string) string {
	if name == "" {
		return fallback
	}
	return name
}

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
		// Tell the shop owner a request came in.
		if p, e := s.store.BookingParties(r.Context(), bk.ID); e == nil {
			s.notify(p.OwnerTelegramID, fmt.Sprintf(
				"📥 <b>New booking request</b>\n%s wants to rent <b>%s</b>\n🗓 %s → %s\n\nOpen Qeme to confirm or decline.",
				esc(nameOr(p.CustomerName, "A customer")), esc(p.ItemName), p.StartDate, p.EndDate))
		}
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
	bookingID := chi.URLParam(r, "id")
	err := s.store.CancelBooking(r.Context(), claimsFrom(r.Context()).Subject, bookingID)
	switch err {
	case nil:
		if p, e := s.store.BookingParties(r.Context(), bookingID); e == nil {
			s.notify(p.OwnerTelegramID, fmt.Sprintf(
				"🚫 <b>Booking cancelled</b>\n%s cancelled their booking for <b>%s</b>\n🗓 %s → %s",
				esc(nameOr(p.CustomerName, "A customer")), esc(p.ItemName), p.StartDate, p.EndDate))
		}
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

// notifyBookingAction tells the customer about an owner's action on their booking.
func (s *Server) notifyBookingAction(r *http.Request, bookingID, action string) {
	p, err := s.store.BookingParties(r.Context(), bookingID)
	if err != nil {
		return
	}
	item := esc(p.ItemName)
	shop := esc(p.ShopName)
	dates := fmt.Sprintf("🗓 %s → %s", p.StartDate, p.EndDate)
	var msg string
	switch action {
	case "confirm":
		msg = fmt.Sprintf("✅ <b>Booking confirmed</b>\n%s confirmed your rental of <b>%s</b>\n%s\n\nPay the rental and deposit at pickup.", shop, item, dates)
	case "decline":
		msg = fmt.Sprintf("❌ <b>Booking declined</b>\n%s couldn't take your booking for <b>%s</b>. Please try other dates or another item.", shop, item)
	case "pickup":
		msg = fmt.Sprintf("👗 <b>Picked up</b>\nEnjoy <b>%s</b>! Please return it by %s.", item, p.EndDate)
	case "return":
		msg = fmt.Sprintf("🔄 <b>Return received</b>\nThanks for returning <b>%s</b>. Your deposit will be refunded.", item)
	default:
		return
	}
	s.notify(p.CustomerTelegramID, msg)
}

// POST /api/renter/bookings/{id}/{action} — confirm | decline | pickup | return.
func (s *Server) handleRenterBookingAction(w http.ResponseWriter, r *http.Request) {
	sh, err := s.renterShop(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "register your shop first")
		return
	}
	bookingID := chi.URLParam(r, "id")
	action := chi.URLParam(r, "action")
	err = s.store.RenterBookingAction(r.Context(), sh.ID, bookingID, action)
	switch err {
	case nil:
		s.notifyBookingAction(r, bookingID, action)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	case store.ErrBadTransition:
		writeErr(w, http.StatusConflict, "that action isn't allowed for this booking")
	case store.ErrNotFound:
		writeErr(w, http.StatusNotFound, "booking not found")
	default:
		serverError(w, "could not update booking", err)
	}
}
