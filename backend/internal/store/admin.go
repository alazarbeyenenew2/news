package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/medicine-finder/backend/internal/domain"
)

func (s *Store) CountAdmins(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM admins`).Scan(&n)
	return n, err
}

// Overview returns platform-wide counts for the admin dashboard.
func (s *Store) Overview(ctx context.Context) (map[string]int, error) {
	out := map[string]int{}
	queries := map[string]string{
		"customers":      `SELECT count(*) FROM app_users`,
		"shops":          `SELECT count(*) FROM shops`,
		"shops_pending":  `SELECT count(*) FROM shops WHERE status='pending'`,
		"shops_approved": `SELECT count(*) FROM shops WHERE status='approved'`,
		"items":          `SELECT count(*) FROM items`,
		"items_rented":   `SELECT count(*) FROM items WHERE status='rented'`,
		"bookings":       `SELECT count(*) FROM bookings`,
		"categories":     `SELECT count(*) FROM categories`,
	}
	for k, q := range queries {
		var n int
		if err := s.pool.QueryRow(ctx, q).Scan(&n); err != nil {
			return nil, err
		}
		out[k] = n
	}
	return out, nil
}

func (s *Store) CreateAdmin(ctx context.Context, email, passwordHash, name string) (*domain.Admin, error) {
	var a domain.Admin
	err := s.pool.QueryRow(ctx, `
		INSERT INTO admins (email, password_hash, name) VALUES ($1,$2,$3)
		ON CONFLICT (email) DO UPDATE SET password_hash = EXCLUDED.password_hash
		RETURNING id, email, coalesce(name,'')`, email, passwordHash, nz(name)).
		Scan(&a.ID, &a.Email, &a.Name)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// GetAdminByEmail returns the admin and its password hash for login.
func (s *Store) GetAdminByEmail(ctx context.Context, email string) (*domain.Admin, string, error) {
	var a domain.Admin
	var hash string
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, coalesce(name,''), password_hash FROM admins WHERE email=$1`, email).
		Scan(&a.ID, &a.Email, &a.Name, &hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", ErrNotFound
		}
		return nil, "", err
	}
	return &a, hash, nil
}
