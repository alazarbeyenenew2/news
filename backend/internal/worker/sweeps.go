package worker

import (
	"context"
	"log"
	"time"

	"github.com/medicine-finder/backend/internal/store"
	"github.com/medicine-finder/backend/internal/telegram"
)

// Run starts the periodic maintenance sweeps and blocks until ctx is canceled.
//   - subscription enforcement (list/unlist pharmacies by payment state)
//   - stock-verification auto-hide (hide unanswered reported products)
func Run(ctx context.Context, st *store.Store, pharmacyBot *telegram.Bot, interval time.Duration) {
	if interval <= 0 {
		interval = time.Hour
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	runOnce(ctx, st, pharmacyBot) // run immediately on boot
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runOnce(ctx, st, pharmacyBot)
		}
	}
}

func runOnce(ctx context.Context, st *store.Store, pharmacyBot *telegram.Bot) {
	// 1. Subscription enforcement.
	unlisted, err := st.EnforcementSweep(ctx)
	if err != nil {
		log.Printf("enforcement sweep: %v", err)
	} else if len(unlisted) > 0 {
		log.Printf("enforcement: %d pharmacies unlisted (unpaid)", len(unlisted))
		if pharmacyBot.Enabled() {
			for _, id := range unlisted {
				if ph, err := st.GetPharmacy(ctx, id); err == nil {
					_ = pharmacyBot.SendMessage(ctx, ph.OwnerTelegramID,
						"⏳ Your subscription has lapsed, so <b>"+ph.Name+
							"</b> is no longer shown in search. Renew to be listed again.", nil)
				}
			}
		}
	}

	// 2. Stock-verification auto-hide.
	_, minReports := st.VerificationConfig(ctx)
	hidden, err := st.AutoHideSweep(ctx, minReports)
	if err != nil {
		log.Printf("auto-hide sweep: %v", err)
		return
	}
	if len(hidden) > 0 {
		log.Printf("auto-hide: %d products hidden (unanswered reports)", len(hidden))
		if pharmacyBot.Enabled() {
			for _, h := range hidden {
				_ = pharmacyBot.SendMessage(ctx, h.OwnerTelegramID,
					"🔕 <b>"+h.ProductName+"</b> at "+h.PharmacyName+
						" was hidden after unconfirmed out-of-stock reports. Reactivate it when back in stock.", nil)
			}
		}
	}
}
