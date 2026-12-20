package store

import (
	"context"

	"github.com/medicine-finder/backend/internal/domain"
	"github.com/medicine-finder/backend/internal/telegram"
)

// UpsertAppUser inserts or updates an end user from their Telegram profile and
// returns the stored record.
func (s *Store) UpsertAppUser(ctx context.Context, u *telegram.User) (*domain.AppUser, error) {
	const q = `
		INSERT INTO app_users (telegram_id, username, first_name, last_name, language_code, photo_url, last_seen_at)
		VALUES ($1, $2, $3, $4, $5, $6, now())
		ON CONFLICT (telegram_id) DO UPDATE SET
			username = EXCLUDED.username,
			first_name = EXCLUDED.first_name,
			last_name = EXCLUDED.last_name,
			language_code = EXCLUDED.language_code,
			photo_url = EXCLUDED.photo_url,
			last_seen_at = now()
		RETURNING id, telegram_id, coalesce(username,''), coalesce(first_name,''),
		          coalesce(last_name,''), coalesce(language_code,''), coalesce(photo_url,''), created_at`
	var out domain.AppUser
	err := s.pool.QueryRow(ctx, q,
		u.ID, nz(u.Username), nz(u.FirstName), nz(u.LastName), nz(u.LanguageCode), nz(u.PhotoURL),
	).Scan(&out.ID, &out.TelegramID, &out.Username, &out.FirstName, &out.LastName,
		&out.LanguageCode, &out.PhotoURL, &out.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// nz returns nil for empty strings so they store as NULL.
func nz(s string) any {
	if s == "" {
		return nil
	}
	return s
}
