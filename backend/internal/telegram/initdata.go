package telegram

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// User is the Telegram user object embedded in Mini App initData.
type User struct {
	ID           int64  `json:"id"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	Username     string `json:"username"`
	LanguageCode string `json:"language_code"`
	PhotoURL     string `json:"photo_url"`
}

var (
	ErrNoHash    = errors.New("initData missing hash")
	ErrBadHash   = errors.New("initData hash mismatch")
	ErrNoUser    = errors.New("initData missing user")
	ErrExpired   = errors.New("initData expired")
	ErrMalformed = errors.New("initData malformed")
)

// CheckInitData validates the signed initData string Telegram passes to a Mini
// App and returns the authenticated user. It verifies the HMAC signature
// against the bot token and rejects data older than maxAge.
//
// Algorithm (per Telegram docs):
//
//	secret_key = HMAC_SHA256(bot_token, "WebAppData")
//	hash       = HMAC_SHA256(data_check_string, secret_key)
//
// where data_check_string is all fields except `hash`, sorted by key and
// joined as "key=value" with newlines.
func CheckInitData(initData, botToken string, maxAge time.Duration) (*User, error) {
	if botToken == "" {
		return nil, errors.New("empty bot token")
	}
	values, err := url.ParseQuery(initData)
	if err != nil {
		return nil, ErrMalformed
	}

	hash := values.Get("hash")
	if hash == "" {
		return nil, ErrNoHash
	}
	values.Del("hash")

	// Build the data-check-string: sorted "key=value" lines.
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var sb strings.Builder
	for i, k := range keys {
		if i > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString(k)
		sb.WriteByte('=')
		sb.WriteString(values.Get(k))
	}

	secret := hmacSHA256([]byte("WebAppData"), []byte(botToken))
	computed := hex.EncodeToString(hmacSHA256(secret, []byte(sb.String())))
	if !hmac.Equal([]byte(computed), []byte(hash)) {
		return nil, ErrBadHash
	}

	// Freshness check.
	if maxAge > 0 {
		if ad := values.Get("auth_date"); ad != "" {
			sec, err := strconv.ParseInt(ad, 10, 64)
			if err == nil {
				if time.Since(time.Unix(sec, 0)) > maxAge {
					return nil, ErrExpired
				}
			}
		}
	}

	rawUser := values.Get("user")
	if rawUser == "" {
		return nil, ErrNoUser
	}
	var u User
	if err := json.Unmarshal([]byte(rawUser), &u); err != nil {
		return nil, ErrMalformed
	}
	if u.ID == 0 {
		return nil, ErrNoUser
	}
	return &u, nil
}

// ParseUserUnsafe extracts the user WITHOUT verifying the signature. Only for
// local development when no bot token is configured — never trust it in
// production.
func ParseUserUnsafe(initData string) (*User, error) {
	values, err := url.ParseQuery(initData)
	if err != nil {
		return nil, ErrMalformed
	}
	rawUser := values.Get("user")
	if rawUser == "" {
		return nil, ErrNoUser
	}
	var u User
	if err := json.Unmarshal([]byte(rawUser), &u); err != nil {
		return nil, ErrMalformed
	}
	if u.ID == 0 {
		return nil, ErrNoUser
	}
	return &u, nil
}

func hmacSHA256(key, data []byte) []byte {
	m := hmac.New(sha256.New, key)
	m.Write(data)
	return m.Sum(nil)
}
