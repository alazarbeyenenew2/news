package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// Bot is a minimal Telegram Bot API client — enough to send notifications with
// inline buttons and answer callback queries.
type Bot struct {
	token   string
	baseURL string
	client  *http.Client
}

func NewBot(token string) *Bot {
	// TELEGRAM_API_BASE lets tests/local runs point the client at a stand-in
	// server; it defaults to the real Telegram API.
	base := strings.TrimRight(os.Getenv("TELEGRAM_API_BASE"), "/")
	if base == "" {
		base = "https://api.telegram.org"
	}
	return &Bot{token: token, baseURL: base, client: &http.Client{Timeout: 15 * time.Second}}
}

// Enabled reports whether a token was configured.
func (b *Bot) Enabled() bool { return b != nil && b.token != "" }

type InlineButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data,omitempty"`
	URL          string `json:"url,omitempty"`
}

type InlineKeyboard struct {
	InlineKeyboard [][]InlineButton `json:"inline_keyboard"`
}

func (b *Bot) call(ctx context.Context, method string, payload any) error {
	if !b.Enabled() {
		return nil // no-op when not configured (dev)
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	url := fmt.Sprintf("%s/bot%s/%s", b.baseURL, b.token, method)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		var e struct {
			Description string `json:"description"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&e)
		return fmt.Errorf("telegram %s: %s (%d)", method, e.Description, resp.StatusCode)
	}
	return nil
}

// SendMessage sends plain text, optionally with an inline keyboard.
func (b *Bot) SendMessage(ctx context.Context, chatID int64, text string, kb *InlineKeyboard) error {
	payload := map[string]any{
		"chat_id":    chatID,
		"text":       text,
		"parse_mode": "HTML",
	}
	if kb != nil {
		payload["reply_markup"] = kb
	}
	return b.call(ctx, "sendMessage", payload)
}

// AnswerCallbackQuery acknowledges a button tap (removes the loading spinner).
func (b *Bot) AnswerCallbackQuery(ctx context.Context, callbackID, text string) error {
	return b.call(ctx, "answerCallbackQuery", map[string]any{
		"callback_query_id": callbackID,
		"text":              text,
	})
}

// SetWebhook registers a webhook URL for receiving updates.
func (b *Bot) SetWebhook(ctx context.Context, url string) error {
	return b.call(ctx, "setWebhook", map[string]any{"url": url})
}

// ---- Incoming update types (only what we consume) ----

type Update struct {
	UpdateID      int64          `json:"update_id"`
	Message       *Message       `json:"message"`
	CallbackQuery *CallbackQuery `json:"callback_query"`
}

type Message struct {
	MessageID int64  `json:"message_id"`
	From      *User  `json:"from"`
	Chat      *Chat  `json:"chat"`
	Text      string `json:"text"`
}

type Chat struct {
	ID int64 `json:"id"`
}

type CallbackQuery struct {
	ID      string   `json:"id"`
	From    *User    `json:"from"`
	Message *Message `json:"message"`
	Data    string   `json:"data"`
}
