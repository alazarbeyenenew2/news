package httpapi

import (
	"context"
	"html"
	"log"
	"time"

	"github.com/medicine-finder/backend/internal/telegram"
)

// notify sends a Telegram message to a user, fire-and-forget: a slow or failed
// send never blocks or breaks the API response. It is a no-op when the bot is
// unconfigured (dev) or the recipient's Telegram id is unknown.
func (s *Server) notify(telegramID int64, text string) {
	if telegramID == 0 || s.bot == nil || !s.bot.Enabled() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := s.bot.SendMessage(ctx, telegramID, text, (*telegram.InlineKeyboard)(nil)); err != nil {
			log.Printf("notify %d: %v", telegramID, err)
		}
	}()
}

// esc escapes a value for Telegram's HTML parse mode.
func esc(s string) string { return html.EscapeString(s) }
