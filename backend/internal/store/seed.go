package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

// PharmacyLoginByEmail looks up a pharmacy's email/password login (used by
// seeded/test accounts) and returns its owner Telegram id and password hash.
func (s *Store) PharmacyLoginByEmail(ctx context.Context, email string) (ownerTelegramID int64, passwordHash string, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT owner_telegram_id, coalesce(login_password_hash,'')
		FROM pharmacies
		WHERE login_email IS NOT NULL AND lower(login_email) = lower($1)
		LIMIT 1`, email).Scan(&ownerTelegramID, &passwordHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, "", ErrNotFound
		}
		return 0, "", err
	}
	if passwordHash == "" {
		return 0, "", ErrNotFound
	}
	return ownerTelegramID, passwordHash, nil
}

// SeededPharmacy is a short record of a pharmacy created by SeedSampleData,
// returned so the caller can log the test credentials.
type SeededPharmacy struct {
	Name  string
	Email string
}

type seedSpec struct {
	name    string
	owner   string
	phone   string
	address string
	lat     float64
	lng     float64
	tgID    int64
}

// seedHours is a reasonable weekly schedule applied to every sample pharmacy.
const seedHours = `{
	"mon":{"open":"08:00","close":"21:00"},
	"tue":{"open":"08:00","close":"21:00"},
	"wed":{"open":"08:00","close":"21:00"},
	"thu":{"open":"08:00","close":"21:00"},
	"fri":{"open":"08:00","close":"21:00"},
	"sat":{"open":"08:00","close":"18:00"},
	"sun":{"open":"09:00","close":"13:00"}
}`

// SeedSampleData creates a set of approved, listed sample pharmacies around
// Addis Ababa, each with an email/password login and several in-stock products
// drawn from the medicine catalog. It is idempotent: if sample pharmacies
// already exist it does nothing. Intended for testing only.
func (s *Store) SeedSampleData(ctx context.Context, password string, trialDays int) ([]SeededPharmacy, error) {
	var existing int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM pharmacies WHERE login_email LIKE '%@seed.local'`).Scan(&existing); err != nil {
		return nil, err
	}
	if existing > 0 {
		return nil, nil
	}

	hashBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	hash := string(hashBytes)

	// Medicines to attach as products (seeded by migration 0002).
	medRows, err := s.pool.Query(ctx, `SELECT id FROM medicines ORDER BY created_at LIMIT 30`)
	if err != nil {
		return nil, err
	}
	var medIDs []string
	for medRows.Next() {
		var id string
		if err := medRows.Scan(&id); err != nil {
			medRows.Close()
			return nil, err
		}
		medIDs = append(medIDs, id)
	}
	medRows.Close()
	if err := medRows.Err(); err != nil {
		return nil, err
	}

	specs := []seedSpec{
		{"Bole Dembel Pharmacy", "Abel Tesfaye", "+251911000001", "Bole Road, Addis Ababa", 9.00460, 38.76330, 900001},
		{"Kazanchis Pharmacy", "Marta Alemu", "+251911000002", "Kazanchis, Addis Ababa", 9.01680, 38.76110, 900002},
		{"Piassa Family Pharmacy", "Samuel Girma", "+251911000003", "Piassa, Addis Ababa", 9.03440, 38.75170, 900003},
		{"Mexico Care Pharmacy", "Hanna Bekele", "+251911000004", "Mexico Square, Addis Ababa", 9.00990, 38.74010, 900004},
		{"Megenagna Pharmacy", "Yonas Kebede", "+251911000005", "Megenagna, Addis Ababa", 9.02050, 38.80170, 900005},
		{"Sarbet Health Pharmacy", "Liya Haile", "+251911000006", "Sarbet, Addis Ababa", 8.99530, 38.74640, 900006},
	}

	prices := []float64{35, 60, 85, 120, 45, 150, 70, 95, 110, 25}

	var out []SeededPharmacy
	for i, sp := range specs {
		email := fmt.Sprintf("pharmacy%d@seed.local", i+1)

		var phID string
		err := s.pool.QueryRow(ctx, `
			INSERT INTO pharmacies
				(owner_telegram_id, name, owner_name, phone, location, address, opening_hours,
				 status, approved_at, login_email, login_password_hash)
			VALUES ($1,$2,$3,$4,
				ST_SetSRID(ST_MakePoint($6,$5),4326)::geography,
				$7, $8::jsonb, 'approved', now(), $9, $10)
			RETURNING id`,
			sp.tgID, sp.name, sp.owner, sp.phone, sp.lat, sp.lng, sp.address,
			seedHours, email, hash,
		).Scan(&phID)
		if err != nil {
			return nil, fmt.Errorf("seed pharmacy %q: %w", sp.name, err)
		}

		if _, err := s.pool.Exec(ctx, `
			INSERT INTO subscriptions (pharmacy_id, status, trial_ends_at)
			VALUES ($1, 'trial', now() + make_interval(days => $2))`, phID, trialDays); err != nil {
			return nil, fmt.Errorf("seed subscription for %q: %w", sp.name, err)
		}

		for j := 0; j < 8 && len(medIDs) > 0; j++ {
			mid := medIDs[(i+j)%len(medIDs)]
			price := prices[(i+j)%len(prices)]
			if _, err := s.pool.Exec(ctx, `
				INSERT INTO products (pharmacy_id, medicine_id, price, currency, is_active)
				VALUES ($1,$2,$3,'ETB',true)
				ON CONFLICT (pharmacy_id, medicine_id) WHERE medicine_id IS NOT NULL DO NOTHING`,
				phID, mid, price); err != nil {
				return nil, fmt.Errorf("seed product for %q: %w", sp.name, err)
			}
		}

		if err := s.RecomputeListing(ctx, phID); err != nil {
			return nil, fmt.Errorf("list %q: %w", sp.name, err)
		}
		out = append(out, SeededPharmacy{Name: sp.name, Email: email})
	}
	return out, nil
}
