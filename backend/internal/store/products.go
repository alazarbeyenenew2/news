package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/medicine-finder/backend/internal/domain"
)

const productCols = `
	p.id, p.pharmacy_id, p.medicine_id, coalesce(p.custom_name,''), p.price, p.currency,
	coalesce(p.photo_url,''), p.is_active, p.auto_hidden, p.updated_at`

// productColsRet is the same projection without a table alias, for use in
// INSERT/UPDATE ... RETURNING (where no alias is in scope).
const productColsRet = `
	id, pharmacy_id, medicine_id, coalesce(custom_name,''), price, currency,
	coalesce(photo_url,''), is_active, auto_hidden, updated_at`

func scanProduct(row pgx.Row) (*domain.Product, error) {
	var p domain.Product
	var medID *string
	var price *float64
	if err := row.Scan(&p.ID, &p.PharmacyID, &medID, &p.CustomName, &price, &p.Currency,
		&p.PhotoURL, &p.IsActive, &p.AutoHidden, &p.UpdatedAt); err != nil {
		return nil, err
	}
	p.MedicineID = medID
	p.Price = price
	return &p, nil
}

type ProductInput struct {
	MedicineID *string
	CustomName string
	Price      *float64
	Currency   string
	PhotoURL   string
}

func (s *Store) ListProductsByPharmacy(ctx context.Context, pharmacyID string) ([]domain.Product, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+productCols+`,
		       m.id, m.generic_name, coalesce(m.generic_name_am,''), coalesce(m.brand_name,''),
		       coalesce(m.brand_name_am,''), coalesce(m.form,''), coalesce(m.strength,'')
		FROM products p
		LEFT JOIN medicines m ON m.id = p.medicine_id
		WHERE p.pharmacy_id = $1
		ORDER BY p.updated_at DESC`, pharmacyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Product{}
	for rows.Next() {
		var p domain.Product
		var medID *string
		var price *float64
		var m domain.Medicine
		var mid *string
		if err := rows.Scan(&p.ID, &p.PharmacyID, &medID, &p.CustomName, &price, &p.Currency,
			&p.PhotoURL, &p.IsActive, &p.AutoHidden, &p.UpdatedAt,
			&mid, &m.GenericName, &m.GenericNameAm, &m.BrandName, &m.BrandNameAm, &m.Form, &m.Strength); err != nil {
			return nil, err
		}
		p.MedicineID = medID
		p.Price = price
		if mid != nil {
			m.ID = *mid
			p.Medicine = &m
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetProduct(ctx context.Context, id string) (*domain.Product, error) {
	p, err := scanProduct(s.pool.QueryRow(ctx, `SELECT `+productCols+` FROM products p WHERE p.id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return p, nil
}

func (s *Store) CreateProduct(ctx context.Context, pharmacyID string, in ProductInput) (*domain.Product, error) {
	p, err := scanProduct(s.pool.QueryRow(ctx, `
		INSERT INTO products (pharmacy_id, medicine_id, custom_name, price, currency, photo_url)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING `+productColsRet, pharmacyID, in.MedicineID, nz(in.CustomName), in.Price,
		orDefault(in.Currency, "ETB"), nz(in.PhotoURL)))
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Store) UpdateProduct(ctx context.Context, id string, in ProductInput) (*domain.Product, error) {
	p, err := scanProduct(s.pool.QueryRow(ctx, `
		UPDATE products SET medicine_id=$2, custom_name=$3, price=$4, currency=$5,
		       photo_url=$6, updated_at=now()
		WHERE id=$1
		RETURNING `+productColsRet, id, in.MedicineID, nz(in.CustomName), in.Price,
		orDefault(in.Currency, "ETB"), nz(in.PhotoURL)))
	if err != nil {
		return nil, err
	}
	return p, nil
}

// SetProductActive flips the manual stock toggle. Reactivating also clears the
// auto-hidden flag and resolves any open verification round.
func (s *Store) SetProductActive(ctx context.Context, id string, active bool) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `
		UPDATE products SET is_active=$2,
		       auto_hidden = CASE WHEN $2 THEN false ELSE auto_hidden END,
		       updated_at=now() WHERE id=$1`, id, active); err != nil {
		return err
	}
	if active {
		if _, err := tx.Exec(ctx, `
			UPDATE verifications SET status='confirmed', resolved_at=now()
			WHERE product_id=$1 AND status='open'`, id); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) DeleteProduct(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM products WHERE id=$1`, id)
	return err
}

// OwnsProduct reports whether the product belongs to the given owner's pharmacy.
func (s *Store) OwnsProduct(ctx context.Context, productID string, ownerTelegramID int64) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM products p JOIN pharmacies ph ON ph.id = p.pharmacy_id
			WHERE p.id = $1 AND ph.owner_telegram_id = $2)`, productID, ownerTelegramID).Scan(&ok)
	return ok, err
}

// SearchParams controls a nearby-availability search.
type SearchParams struct {
	Query       string
	MedicineID  *string
	Lat         float64
	Lng         float64
	RadiusM     float64
	SortByPrice bool
	Limit       int
}

// SearchNearby returns visible products matching the medicine within radius of
// the user, each with its pharmacy and straight-line distance in metres.
func (s *Store) SearchNearby(ctx context.Context, sp SearchParams) ([]domain.SearchResult, error) {
	if sp.RadiusM <= 0 {
		sp.RadiusM = 5000
	}
	if sp.Limit <= 0 || sp.Limit > 100 {
		sp.Limit = 50
	}
	order := `distance_m ASC`
	if sp.SortByPrice {
		order = `p.price ASC NULLS LAST, distance_m ASC`
	}

	q := `
		SELECT ` + productCols + `,
		       ST_Distance(ph.location, ST_SetSRID(ST_MakePoint($2,$1),4326)::geography) AS distance_m,
		       ph.id, ph.name, coalesce(ph.phone,''), coalesce(ph.address,''),
		       coalesce(ph.storefront_photo_url,''), ph.opening_hours,
		       ST_Y(ph.location::geometry), ST_X(ph.location::geometry),
		       m.id, m.generic_name, coalesce(m.generic_name_am,''), coalesce(m.brand_name,''),
		       coalesce(m.brand_name_am,''), coalesce(m.form,''), coalesce(m.strength,'')
		FROM products p
		JOIN pharmacies ph ON ph.id = p.pharmacy_id
		LEFT JOIN medicines m ON m.id = p.medicine_id
		WHERE p.is_active AND NOT p.auto_hidden AND ph.is_listed
		  AND ph.location IS NOT NULL
		  AND ST_DWithin(ph.location, ST_SetSRID(ST_MakePoint($2,$1),4326)::geography, $3)
		  AND (
		        ($4::uuid IS NOT NULL AND p.medicine_id = $4::uuid)
		     OR ($5 <> '' AND (coalesce(p.custom_name,'') ILIKE '%' || $5 || '%'
		                       OR m.search_text ILIKE '%' || lower($5) || '%'))
		  )
		ORDER BY ` + order + `
		LIMIT $6`

	rows, err := s.pool.Query(ctx, q, sp.Lat, sp.Lng, sp.RadiusM, sp.MedicineID, sp.Query, sp.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.SearchResult{}
	for rows.Next() {
		var (
			p     domain.Product
			medID *string
			price *float64
			dist  float64
			ph    domain.Pharmacy
			oh    []byte
			plat  *float64
			plng  *float64
			m     domain.Medicine
			mid   *string
		)
		if err := rows.Scan(
			&p.ID, &p.PharmacyID, &medID, &p.CustomName, &price, &p.Currency,
			&p.PhotoURL, &p.IsActive, &p.AutoHidden, &p.UpdatedAt,
			&dist, &ph.ID, &ph.Name, &ph.Phone, &ph.Address, &ph.StorefrontPhotoURL, &oh,
			&plat, &plng,
			&mid, &m.GenericName, &m.GenericNameAm, &m.BrandName, &m.BrandNameAm, &m.Form, &m.Strength,
		); err != nil {
			return nil, err
		}
		p.MedicineID = medID
		p.Price = price
		if mid != nil {
			m.ID = *mid
			p.Medicine = &m
		}
		ph.Lat, ph.Lng = plat, plng
		if len(oh) > 0 {
			_ = unmarshalHours(oh, &ph.OpeningHours)
		}
		out = append(out, domain.SearchResult{
			Product:   p,
			Pharmacy:  ph,
			DistanceM: dist,
			IsOpen:    IsOpenNow(ph.OpeningHours),
		})
	}
	return out, rows.Err()
}

// MaxEthiopiaRadiusM caps the auto-expanding search to roughly Ethiopia's
// extent, so it never reaches beyond the country from any point inside it.
const MaxEthiopiaRadiusM = 1_700_000 // ~1700 km

// searchRadiusSteps are the radii (metres) the expanding search tries in order,
// growing from neighbourhood scale out to country-wide.
var searchRadiusSteps = []float64{
	3000, 7000, 15000, 30000, 75000, 150000, 400000, 800000, MaxEthiopiaRadiusM,
}

// SearchNearbyExpanding starts at the user's location and widens the radius
// step by step until it finds at least minResults matches, stopping at
// MaxEthiopiaRadiusM. It returns the matches found at the radius where the
// threshold was met (or the widest radius tried) together with that radius in
// metres. Honours the SortByPrice flag: at the chosen radius, results are
// ordered by the requested sort.
func (s *Store) SearchNearbyExpanding(ctx context.Context, sp SearchParams, minResults int) ([]domain.SearchResult, float64, error) {
	if minResults <= 0 {
		minResults = 5
	}
	if sp.Limit <= 0 {
		sp.Limit = 50
	}
	var (
		last  []domain.SearchResult
		lastR float64
	)
	for _, r := range searchRadiusSteps {
		sp.RadiusM = r
		res, err := s.SearchNearby(ctx, sp)
		if err != nil {
			return nil, 0, err
		}
		last, lastR = res, r
		if len(res) >= minResults {
			break
		}
	}
	return last, lastR, nil
}
