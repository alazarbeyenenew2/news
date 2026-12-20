package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/medicine-finder/backend/internal/domain"
)

var ErrNotFound = errors.New("not found")

// pharmacyCols is the common projection used when scanning a pharmacy.
const pharmacyCols = `
	id, owner_telegram_id, name, coalesce(owner_name,''), coalesce(phone,''),
	coalesce(license_number,''), coalesce(license_photo_url,''), coalesce(storefront_photo_url,''),
	ST_Y(location::geometry), ST_X(location::geometry), coalesce(address,''),
	opening_hours, status, coalesce(rejection_reason,''), is_listed, flagged, created_at`

func scanPharmacy(row pgx.Row) (*domain.Pharmacy, error) {
	var p domain.Pharmacy
	var lat, lng *float64
	var oh []byte
	err := row.Scan(&p.ID, &p.OwnerTelegramID, &p.Name, &p.OwnerName, &p.Phone,
		&p.LicenseNumber, &p.LicensePhotoURL, &p.StorefrontPhotoURL,
		&lat, &lng, &p.Address, &oh, &p.Status, &p.RejectionReason,
		&p.IsListed, &p.Flagged, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	p.Lat, p.Lng = lat, lng
	if len(oh) > 0 {
		_ = json.Unmarshal(oh, &p.OpeningHours)
	}
	return &p, nil
}

// PharmacyInput carries the mutable fields of a pharmacy.
type PharmacyInput struct {
	Name               string
	OwnerName          string
	Phone              string
	LicenseNumber      string
	LicensePhotoURL    string
	StorefrontPhotoURL string
	Lat                *float64
	Lng                *float64
	Address            string
	OpeningHours       domain.OpeningHours
}

// CreatePharmacy registers a new (pending) pharmacy owned by a Telegram account
// and opens its trial subscription in the same transaction.
func (s *Store) CreatePharmacy(ctx context.Context, ownerTelegramID int64, in PharmacyInput, trialDays int) (*domain.Pharmacy, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	ohJSON, _ := json.Marshal(in.OpeningHours)
	const q = `
		INSERT INTO pharmacies
			(owner_telegram_id, name, owner_name, phone, license_number, license_photo_url,
			 storefront_photo_url, location, address, opening_hours, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,
			CASE WHEN $8::float8 IS NULL OR $9::float8 IS NULL THEN NULL
			     ELSE ST_SetSRID(ST_MakePoint($9,$8),4326)::geography END,
			$10, $11, 'pending')
		RETURNING ` + pharmacyCols
	p, err := scanPharmacy(tx.QueryRow(ctx, q,
		ownerTelegramID, in.Name, nz(in.OwnerName), nz(in.Phone), nz(in.LicenseNumber),
		nz(in.LicensePhotoURL), nz(in.StorefrontPhotoURL), in.Lat, in.Lng, nz(in.Address), ohJSON))
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO subscriptions (pharmacy_id, status, trial_ends_at)
		VALUES ($1, 'trial', now() + make_interval(days => $2))`,
		p.ID, trialDays); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetPharmacy(ctx, p.ID)
}

func (s *Store) GetPharmacy(ctx context.Context, id string) (*domain.Pharmacy, error) {
	p, err := scanPharmacy(s.pool.QueryRow(ctx, `SELECT `+pharmacyCols+` FROM pharmacies WHERE id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	sub, _ := s.GetSubscription(ctx, p.ID)
	p.Subscription = sub
	return p, nil
}

// GetPharmacyByOwner returns the pharmacy owned by a Telegram account, if any.
func (s *Store) GetPharmacyByOwner(ctx context.Context, ownerTelegramID int64) (*domain.Pharmacy, error) {
	p, err := scanPharmacy(s.pool.QueryRow(ctx,
		`SELECT `+pharmacyCols+` FROM pharmacies WHERE owner_telegram_id = $1 ORDER BY created_at LIMIT 1`,
		ownerTelegramID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	sub, _ := s.GetSubscription(ctx, p.ID)
	p.Subscription = sub
	return p, nil
}

func (s *Store) UpdatePharmacy(ctx context.Context, id string, in PharmacyInput) (*domain.Pharmacy, error) {
	ohJSON, _ := json.Marshal(in.OpeningHours)
	const q = `
		UPDATE pharmacies SET
			name = $2, owner_name = $3, phone = $4, license_number = $5,
			license_photo_url = $6, storefront_photo_url = $7,
			location = CASE WHEN $8::float8 IS NULL OR $9::float8 IS NULL THEN location
			                ELSE ST_SetSRID(ST_MakePoint($9,$8),4326)::geography END,
			address = $10, opening_hours = $11, updated_at = now()
		WHERE id = $1
		RETURNING ` + pharmacyCols
	p, err := scanPharmacy(s.pool.QueryRow(ctx, q,
		id, in.Name, nz(in.OwnerName), nz(in.Phone), nz(in.LicenseNumber),
		nz(in.LicensePhotoURL), nz(in.StorefrontPhotoURL), in.Lat, in.Lng, nz(in.Address), ohJSON))
	if err != nil {
		return nil, err
	}
	return p, nil
}

// ListPharmacies returns pharmacies for the admin panel, optionally filtered by
// status.
func (s *Store) ListPharmacies(ctx context.Context, status string, limit, offset int) ([]domain.Pharmacy, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	q := `SELECT ` + pharmacyCols + ` FROM pharmacies`
	args := []any{}
	if status != "" {
		q += ` WHERE status = $1`
		args = append(args, status)
	}
	q += ` ORDER BY created_at DESC LIMIT $` +
		itoa(len(args)+1) + ` OFFSET $` + itoa(len(args)+2)
	args = append(args, limit, offset)

	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Pharmacy{}
	for rows.Next() {
		p, err := scanPharmacy(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

// SetApproval approves or rejects a pharmacy. On approval, listing is
// (re)computed from subscription state by RecomputeListing.
func (s *Store) SetApproval(ctx context.Context, id, adminID string, approved bool, reason string) error {
	status := "approved"
	if !approved {
		status = "rejected"
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE pharmacies
		SET status = $2, rejection_reason = $3,
		    approved_at = CASE WHEN $4 THEN now() ELSE approved_at END,
		    approved_by = CASE WHEN $4 THEN $5::uuid ELSE approved_by END,
		    updated_at = now()
		WHERE id = $1`, id, status, nz(reason), approved, adminID)
	if err != nil {
		return err
	}
	return s.RecomputeListing(ctx, id)
}

func (s *Store) SetFlagged(ctx context.Context, id string, flagged bool) error {
	_, err := s.pool.Exec(ctx, `UPDATE pharmacies SET flagged=$2, updated_at=now() WHERE id=$1`, id, flagged)
	return err
}

// ListPharmaciesNearby returns listed pharmacies within radiusM of a point,
// nearest first, each with distance, open state and visible-product count. Used
// to show all pharmacies around the user on the map (Uber-style), regardless of
// any specific medicine.
func (s *Store) ListPharmaciesNearby(ctx context.Context, lat, lng, radiusM float64, limit int) ([]domain.NearbyPharmacy, error) {
	if radiusM <= 0 {
		radiusM = 5000
	}
	if radiusM > MaxEthiopiaRadiusM {
		radiusM = MaxEthiopiaRadiusM
	}
	if limit <= 0 || limit > 200 {
		limit = 60
	}
	q := `
		SELECT ` + pharmacyCols + `,
		       ST_Distance(ph.location, ST_SetSRID(ST_MakePoint($2,$1),4326)::geography) AS distance_m,
		       (SELECT count(*) FROM products p
		        WHERE p.pharmacy_id = ph.id AND p.is_active AND NOT p.auto_hidden) AS product_count
		FROM pharmacies ph
		WHERE ph.is_listed AND ph.location IS NOT NULL
		  AND ST_DWithin(ph.location, ST_SetSRID(ST_MakePoint($2,$1),4326)::geography, $3)
		ORDER BY distance_m ASC
		LIMIT $4`
	rows, err := s.pool.Query(ctx, q, lat, lng, radiusM, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.NearbyPharmacy{}
	for rows.Next() {
		var p domain.Pharmacy
		var plat, plng *float64
		var oh []byte
		var dist float64
		var pcount int
		if err := rows.Scan(&p.ID, &p.OwnerTelegramID, &p.Name, &p.OwnerName, &p.Phone,
			&p.LicenseNumber, &p.LicensePhotoURL, &p.StorefrontPhotoURL,
			&plat, &plng, &p.Address, &oh, &p.Status, &p.RejectionReason,
			&p.IsListed, &p.Flagged, &p.CreatedAt, &dist, &pcount); err != nil {
			return nil, err
		}
		p.Lat, p.Lng = plat, plng
		if len(oh) > 0 {
			_ = json.Unmarshal(oh, &p.OpeningHours)
		}
		out = append(out, domain.NearbyPharmacy{
			Pharmacy:     p,
			DistanceM:    dist,
			IsOpen:       IsOpenNow(p.OpeningHours),
			ProductCount: pcount,
		})
	}
	return out, rows.Err()
}
