package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/medicine-finder/backend/internal/domain"
	"github.com/medicine-finder/backend/internal/telegram"
)

// POST /api/telegram/webhook/pharmacy — handles inline-button taps from the
// pharmacy bot's stock-verification notifications.
func (s *Server) handlePharmacyWebhook(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var upd telegram.Update
	if err := json.NewDecoder(r.Body).Decode(&upd); err != nil {
		w.WriteHeader(http.StatusOK) // never make Telegram retry on a parse error
		return
	}
	cq := upd.CallbackQuery
	if cq == nil || cq.From == nil || cq.Data == "" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// data = "verify:have:<productID>" | "verify:out:<productID>"
	parts := strings.SplitN(cq.Data, ":", 3)
	if len(parts) != 3 || parts[0] != "verify" {
		w.WriteHeader(http.StatusOK)
		return
	}
	haveIt := parts[1] == "have"
	productID := parts[2]

	ctx := r.Context()
	owns, err := s.store.OwnsProduct(ctx, productID, cq.From.ID)
	if err != nil || !owns {
		_ = s.pharmacyBot.AnswerCallbackQuery(ctx, cq.ID, "Not authorized")
		w.WriteHeader(http.StatusOK)
		return
	}

	if err := s.store.OwnerRespond(ctx, productID, haveIt); err != nil {
		_ = s.pharmacyBot.AnswerCallbackQuery(ctx, cq.ID, "Something went wrong")
		w.WriteHeader(http.StatusOK)
		return
	}

	msg := "Thanks — kept visible in search."
	if !haveIt {
		msg = "Marked out of stock and hidden. Reactivate when restocked."
	}
	_ = s.pharmacyBot.AnswerCallbackQuery(ctx, cq.ID, msg)
	if cq.Message != nil && cq.Message.Chat != nil {
		_ = s.pharmacyBot.SendMessage(ctx, cq.Message.Chat.ID, "📝 "+msg, nil)
	}
	w.WriteHeader(http.StatusOK)
}

type paymentWebhookReq struct {
	PharmacyID  string  `json:"pharmacy_id"`
	Amount      float64 `json:"amount"`
	Currency    string  `json:"currency"`
	ProviderRef string  `json:"provider_ref"`
	Status      string  `json:"status"` // "success" to activate
	ReceiptURL  string  `json:"receipt_url"`
}

// POST /api/payments/webhook/{provider} — Telebirr / Chapa success callback.
//
// In production, verify the provider's signature here before trusting the
// payload. For now it records a successful payment and extends the subscription.
func (s *Server) handlePaymentWebhook(w http.ResponseWriter, r *http.Request) {
	provider := chi.URLParam(r, "provider")
	var req paymentWebhookReq
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Status != "success" {
		writeJSON(w, http.StatusOK, map[string]any{"ignored": true})
		return
	}
	if req.PharmacyID == "" || req.Amount <= 0 {
		writeErr(w, http.StatusBadRequest, "pharmacy_id and amount required")
		return
	}
	p, err := s.store.RecordSuccessfulPayment(r.Context(), &domain.Payment{
		PharmacyID:  req.PharmacyID,
		Provider:    provider,
		ProviderRef: req.ProviderRef,
		Amount:      req.Amount,
		Currency:    req.Currency,
		ReceiptURL:  req.ReceiptURL,
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not record payment")
		return
	}
	// Notify the owner.
	if s.pharmacyBot.Enabled() {
		if ph, err := s.store.GetPharmacy(r.Context(), req.PharmacyID); err == nil {
			go s.pharmacyBot.SendMessage(r.Context(), ph.OwnerTelegramID,
				"💳 Payment received. Your subscription is active and your pharmacy is listed.", nil)
		}
	}
	writeJSON(w, http.StatusOK, p)
}
