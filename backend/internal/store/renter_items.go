package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/medicine-finder/backend/internal/domain"
)

// MaxItemPhotos caps how many photos an item may have.
const MaxItemPhotos = 8

// MaxItemEdits is how many times an item may be edited before the owner must
// delete it and post again.
const MaxItemEdits = 3

// ErrEditLimit is returned when an item has already been edited MaxItemEdits times.
var ErrEditLimit = errors.New("edit limit reached; delete and repost")

// ItemInput is the renter-supplied data for creating/updating an item.
type ItemInput struct {
	CategoryID  string
	Name        string
	NameAm      string
	Description string
	Occasion    string
	Color       string
	Fabric      string
	Condition   string
	Size        string
	Chest       float64
	Waist       float64
	Length      float64
	PricePerDay float64
	Deposit     float64
	Photos      []string
}

// ListShopItemsAll returns every item of a shop (including hidden/repair) for
// the renter's own management view.
func (s *Store) ListShopItemsAll(ctx context.Context, shopID string) ([]domain.Item, error) {
	q := `SELECT ` + itemCols + `, ` + shopLiteCols + `
		FROM items it JOIN shops sh ON sh.id = it.shop_id
		WHERE it.shop_id = $1 ORDER BY it.created_at DESC`
	rows, err := s.pool.Query(ctx, q, shopID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Item{}
	ids := []string{}
	for rows.Next() {
		it, err := scanItemRow(rows, true)
		if err != nil {
			return nil, err
		}
		out = append(out, *it)
		ids = append(ids, it.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.attachPhotos(ctx, out, ids); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateItem(ctx context.Context, shopID string, in ItemInput) (*domain.Item, error) {
	var catID any
	if in.CategoryID != "" {
		catID = in.CategoryID
	}
	meas := measurementsJSON(in.Chest, in.Waist, in.Length)
	var itemID string
	if err := s.pool.QueryRow(ctx, `
		INSERT INTO items (shop_id, category_id, name, name_am, description, occasion, color,
		                   fabric, condition, size, measurements, price_per_day, deposit, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,'available')
		RETURNING id`,
		shopID, catID, in.Name, nz(in.NameAm), nz(in.Description), nz(in.Occasion), nz(in.Color),
		nz(in.Fabric), nz(in.Condition), nz(in.Size), meas, nf(in.PricePerDay), nf(in.Deposit)).
		Scan(&itemID); err != nil {
		return nil, err
	}
	sort := 0
	for _, url := range in.Photos {
		if url == "" {
			continue
		}
		if sort >= MaxItemPhotos {
			break
		}
		if _, err := s.pool.Exec(ctx,
			`INSERT INTO item_photos (item_id, url, sort) VALUES ($1,$2,$3)`, itemID, url, sort); err != nil {
			return nil, err
		}
		sort++
	}
	return s.GetItem(ctx, itemID, "")
}

// UpdateItem edits an item's text/details only — photos are never changed here.
// It is allowed at most MaxItemEdits times; after that it returns ErrEditLimit
// and the owner must delete and repost.
func (s *Store) UpdateItem(ctx context.Context, shopID, itemID string, in ItemInput) (*domain.Item, error) {
	var editCount int
	err := s.pool.QueryRow(ctx,
		`SELECT edit_count FROM items WHERE id=$1 AND shop_id=$2`, itemID, shopID).Scan(&editCount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if editCount >= MaxItemEdits {
		return nil, ErrEditLimit
	}
	var catID any
	if in.CategoryID != "" {
		catID = in.CategoryID
	}
	meas := measurementsJSON(in.Chest, in.Waist, in.Length)
	ct, err := s.pool.Exec(ctx, `
		UPDATE items SET category_id=$3, name=$4, name_am=$5, description=$6, occasion=$7, color=$8,
		                 fabric=$9, condition=$10, size=$11, measurements=$12, price_per_day=$13,
		                 deposit=$14, edit_count=edit_count+1, updated_at=now()
		WHERE id=$1 AND shop_id=$2 AND edit_count < $15`,
		itemID, shopID, catID, in.Name, nz(in.NameAm), nz(in.Description), nz(in.Occasion), nz(in.Color),
		nz(in.Fabric), nz(in.Condition), nz(in.Size), meas, nf(in.PricePerDay), nf(in.Deposit), MaxItemEdits)
	if err != nil {
		return nil, err
	}
	if ct.RowsAffected() == 0 {
		// Row exists (checked above) but edit_count reached the cap meanwhile.
		return nil, ErrEditLimit
	}
	return s.GetItem(ctx, itemID, "")
}

var validItemStatus = map[string]bool{
	"available": true, "reserved": true, "rented": true,
	"cleaning": true, "repair": true, "hidden": true,
}

func (s *Store) UpdateItemStatus(ctx context.Context, shopID, itemID, status string) error {
	if !validItemStatus[status] {
		return ErrNotFound
	}
	ct, err := s.pool.Exec(ctx,
		`UPDATE items SET status=$3, updated_at=now() WHERE id=$1 AND shop_id=$2`,
		itemID, shopID, status)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteItem removes an item owned by the shop, unless it has active/upcoming
// bookings.
func (s *Store) DeleteItem(ctx context.Context, shopID, itemID string) error {
	var active int
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM bookings
		WHERE item_id=$1 AND status IN ('pending','confirmed','picked_up') AND end_date >= current_date`,
		itemID).Scan(&active); err != nil {
		return err
	}
	if active > 0 {
		return ErrHasBookings
	}
	ct, err := s.pool.Exec(ctx, `DELETE FROM items WHERE id=$1 AND shop_id=$2`, itemID, shopID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// nf returns nil for a zero float so it stores as NULL.
func nf(f float64) any {
	if f == 0 {
		return nil
	}
	return f
}
