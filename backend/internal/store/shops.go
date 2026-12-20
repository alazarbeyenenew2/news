package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/medicine-finder/backend/internal/domain"
)

var (
	ErrNotFound    = errors.New("not found")
	ErrHasBookings = errors.New("item has active or upcoming bookings")
)

// MaxEthiopiaRadiusM caps nearby search to roughly Ethiopia's extent.
const MaxEthiopiaRadiusM = 1_700_000 // ~1700 km

// MaxShopPhotos caps a shop's gallery.
const MaxShopPhotos = 8

// loadShopPhotos returns a shop's gallery photo URLs in order.
func (s *Store) loadShopPhotos(ctx context.Context, shopID string) ([]string, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT url FROM shop_photos WHERE shop_id=$1 ORDER BY sort, id`, shopID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// ReplaceShopPhotos replaces a shop's gallery with the given URLs (capped).
func (s *Store) ReplaceShopPhotos(ctx context.Context, shopID string, urls []string) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM shop_photos WHERE shop_id=$1`, shopID); err != nil {
		return err
	}
	n := 0
	for _, u := range urls {
		if u == "" {
			continue
		}
		if n >= MaxShopPhotos {
			break
		}
		if _, err := s.pool.Exec(ctx,
			`INSERT INTO shop_photos (shop_id, url, sort) VALUES ($1,$2,$3)`, shopID, u, n); err != nil {
			return err
		}
		n++
	}
	return nil
}

const shopCols = `
	id, owner_telegram_id, name, coalesce(owner_name,''), coalesce(phone,''),
	ST_Y(location::geometry), ST_X(location::geometry), coalesce(address,''),
	coalesce(logo_url,''), coalesce(banner_url,''), rating, rating_count, status, verified, created_at`

func scanShop(row pgx.Row) (*domain.Shop, error) {
	var sh domain.Shop
	var lat, lng *float64
	if err := row.Scan(&sh.ID, &sh.OwnerTelegramID, &sh.Name, &sh.OwnerName, &sh.Phone,
		&lat, &lng, &sh.Address, &sh.LogoURL, &sh.BannerURL,
		&sh.Rating, &sh.RatingCount, &sh.Status, &sh.Verified, &sh.CreatedAt); err != nil {
		return nil, err
	}
	sh.Lat, sh.Lng = lat, lng
	return &sh, nil
}

func (s *Store) GetShop(ctx context.Context, id string) (*domain.Shop, error) {
	sh, err := scanShop(s.pool.QueryRow(ctx, `SELECT `+shopCols+` FROM shops WHERE id=$1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	sh.Photos, _ = s.loadShopPhotos(ctx, sh.ID)
	return sh, nil
}

func (s *Store) GetShopByOwner(ctx context.Context, ownerTelegramID int64) (*domain.Shop, error) {
	sh, err := scanShop(s.pool.QueryRow(ctx,
		`SELECT `+shopCols+` FROM shops WHERE owner_telegram_id=$1 ORDER BY created_at LIMIT 1`, ownerTelegramID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	sh.Photos, _ = s.loadShopPhotos(ctx, sh.ID)
	return sh, nil
}

// ShopLoginByEmail returns a shop's owner Telegram id and password hash for the
// email/password login (seeded/test shops).
func (s *Store) ShopLoginByEmail(ctx context.Context, email string) (ownerTelegramID int64, passwordHash string, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT owner_telegram_id, coalesce(login_password_hash,'')
		FROM shops WHERE login_email IS NOT NULL AND lower(login_email)=lower($1) LIMIT 1`, email).
		Scan(&ownerTelegramID, &passwordHash)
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

type ShopInput struct {
	Name      string
	OwnerName string
	Phone     string
	Lat       *float64
	Lng       *float64
	Address   string
	LogoURL   string
	BannerURL string
	Photos    []string // gallery
	Approved  bool     // create already-approved (super owners)
}

func (s *Store) CreateShop(ctx context.Context, ownerTelegramID int64, in ShopInput) (*domain.Shop, error) {
	status := "pending"
	if in.Approved {
		status = "approved"
	}
	const q = `
		INSERT INTO shops (owner_telegram_id, name, owner_name, phone, location, address, logo_url, banner_url, status, verified)
		VALUES ($1,$2,$3,$4,
			CASE WHEN $5::float8 IS NULL OR $6::float8 IS NULL THEN NULL
			     ELSE ST_SetSRID(ST_MakePoint($6,$5),4326)::geography END,
			$7,$8,$9,$10,$11)
		RETURNING ` + shopCols
	sh, err := scanShop(s.pool.QueryRow(ctx, q,
		ownerTelegramID, in.Name, nz(in.OwnerName), nz(in.Phone), in.Lat, in.Lng,
		nz(in.Address), nz(in.LogoURL), nz(in.BannerURL), status, in.Approved))
	if err != nil {
		return nil, err
	}
	if len(in.Photos) > 0 {
		if err := s.ReplaceShopPhotos(ctx, sh.ID, in.Photos); err != nil {
			return nil, err
		}
		sh.Photos, _ = s.loadShopPhotos(ctx, sh.ID)
	}
	return sh, nil
}

// ApproveShopByOwner approves any pending shop belonging to an owner (used for
// auto-approved super owners). No-op if the owner has no pending shop.
func (s *Store) ApproveShopByOwner(ctx context.Context, ownerTelegramID int64) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE shops SET status='approved', verified=true, updated_at=now()
		 WHERE owner_telegram_id=$1 AND status <> 'approved'`, ownerTelegramID)
	return err
}

func (s *Store) ListShops(ctx context.Context, status string, limit, offset int) ([]domain.Shop, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	q := `SELECT ` + shopCols + ` FROM shops`
	args := []any{}
	if status != "" {
		q += ` WHERE status=$1`
		args = append(args, status)
	}
	q += ` ORDER BY created_at DESC LIMIT $` + itoa(len(args)+1) + ` OFFSET $` + itoa(len(args)+2)
	args = append(args, limit, offset)
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Shop{}
	for rows.Next() {
		sh, err := scanShop(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *sh)
	}
	return out, rows.Err()
}

func (s *Store) SetShopApproval(ctx context.Context, id string, approved bool) error {
	status := "approved"
	if !approved {
		status = "rejected"
	}
	_, err := s.pool.Exec(ctx, `UPDATE shops SET status=$2, updated_at=now() WHERE id=$1`, id, status)
	return err
}

// ListShopsNearby returns approved shops within radiusM of a point, nearest
// first, each with distance and item count — for the map view.
func (s *Store) ListShopsNearby(ctx context.Context, lat, lng, radiusM float64, limit int) ([]domain.NearbyShop, error) {
	if radiusM <= 0 {
		radiusM = 8000
	}
	if radiusM > MaxEthiopiaRadiusM {
		radiusM = MaxEthiopiaRadiusM
	}
	if limit <= 0 || limit > 200 {
		limit = 60
	}
	q := `
		SELECT ` + shopCols + `,
		       ST_Distance(sh.location, ST_SetSRID(ST_MakePoint($2,$1),4326)::geography) AS distance_m,
		       (SELECT count(*) FROM items it WHERE it.shop_id = sh.id AND it.status <> 'hidden') AS item_count
		FROM shops sh
		WHERE sh.status='approved' AND sh.location IS NOT NULL
		  AND ST_DWithin(sh.location, ST_SetSRID(ST_MakePoint($2,$1),4326)::geography, $3)
		ORDER BY distance_m ASC
		LIMIT $4`
	rows, err := s.pool.Query(ctx, q, lat, lng, radiusM, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.NearbyShop{}
	for rows.Next() {
		var sh domain.Shop
		var slat, slng *float64
		var dist float64
		var itemCount int
		if err := rows.Scan(&sh.ID, &sh.OwnerTelegramID, &sh.Name, &sh.OwnerName, &sh.Phone,
			&slat, &slng, &sh.Address, &sh.LogoURL, &sh.BannerURL,
			&sh.Rating, &sh.RatingCount, &sh.Status, &sh.Verified, &sh.CreatedAt,
			&dist, &itemCount); err != nil {
			return nil, err
		}
		sh.Lat, sh.Lng = slat, slng
		out = append(out, domain.NearbyShop{Shop: sh, DistanceM: dist, ItemCount: itemCount})
	}
	return out, rows.Err()
}
