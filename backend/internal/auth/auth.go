package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Role identifies the kind of principal a token represents.
type Role string

const (
	RoleCustomer Role = "customer" // customer (user Mini App)
	RoleRenter   Role = "renter"   // shop / renter (renter Mini App)
	RoleAdmin    Role = "admin"    // web admin
)

// Claims is the JWT payload for all three principal kinds.
type Claims struct {
	Role       Role   `json:"role"`
	TelegramID int64  `json:"tid,omitempty"` // for customer / renter
	Username   string `json:"usr,omitempty"` // telegram username (customer / renter)
	jwt.RegisteredClaims
}

// Manager issues and verifies session tokens.
type Manager struct {
	secret []byte
}

func NewManager(secret string) *Manager { return &Manager{secret: []byte(secret)} }

// Issue returns a signed JWT. subject is the app_users.id / admins.id (as a
// string) depending on role.
func (m *Manager) Issue(subject string, role Role, telegramID int64, username string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		Role:       role,
		TelegramID: telegramID,
		Username:   username,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   subject,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

// Parse verifies a token's signature and expiry and returns its claims.
func (m *Manager) Parse(tokenStr string) (*Claims, error) {
	tok, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := tok.Claims.(*Claims)
	if !ok || !tok.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}
