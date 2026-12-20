package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/medicine-finder/backend/internal/domain"
)

// itemCols is the item projection (alias "it"). Shop columns (alias "sh") are
// appended by the queries that join shops.
const itemCols = `
	it.id, it.shop_id, it.category_id, it.name, coalesce(it.name_am,''), coalesce(it.description,''),
	coalesce(it.occasion,''), coalesce(it.color,''), coalesce(it.fabric,''), coalesce(it.condition,''),
	coalesce(it.size,''), it.measurements, it.price_per_day, it.deposit, it.currency, it.status,
	it.rating, it.rating_count, it.featured, it.created_at, it.edit_count`

func scanItemRow(row pgx.Row, withShop bool) (*domain.Item, error) {
	var (
		it   domain.Item
		cat  *string
		meas []byte
		sh   domain.Shop
		slat *float64
		slng *float64
	)
	dst := []any{
		&it.ID, &it.ShopID, &cat, &it.Name, &it.NameAm, &it.Description,
		&it.Occasion, &it.Color, &it.Fabric, &it.Condition,
		&it.Size, &meas, &it.PricePerDay, &it.Deposit, &it.Currency, &it.Status,
		&it.Rating, &it.RatingCount, &it.Featured, &it.CreatedAt, &it.EditCount,
	}
	if withShop {
		dst = append(dst, &sh.ID, &sh.Name, &sh.OwnerTelegramID, &slat, &slng,
			&sh.Address, &sh.LogoURL, &sh.Phone, &sh.Rating, &sh.Verified)
	}
	if err := row.Scan(dst...); err != nil {
		return nil, err
	}
	it.CategoryID = cat
	if len(meas) > 0 {
		var m domain.Measurements
		if json.Unmarshal(meas, &m) == nil {
			it.Measurements = &m
		}
	}
	if withShop {
		sh.Lat, sh.Lng = slat, slng
		it.Shop = &sh
	}
	return &it, nil
}

const shopLiteCols = `
	sh.id, sh.name, sh.owner_telegram_id, ST_Y(sh.location::geometry), ST_X(sh.location::geometry),
	coalesce(sh.address,''), coalesce(sh.logo_url,''), coalesce(sh.phone,''), sh.rating, sh.verified`

// ItemListParams controls the catalog query.
type ItemListParams struct {
	Query      string
	CategoryID string
	Occasion   string
	Size       string
	Color      string
	ShopID     string
	MinPrice   *float64
	MaxPrice   *float64
	Featured   bool
	Sort       string // popular | newest | price_asc | price_desc | nearest
	Lat, Lng   *float64
	Limit      int
	Offset     int
	UserID     string // for wishlisted flag
}

// ListItems returns customer-visible items (shop approved, not hidden/repair)
// matching the filters, with photos and a lite shop attached.
func (s *Store) ListItems(ctx context.Context, p ItemListParams) ([]domain.Item, error) {
	if p.Limit <= 0 || p.Limit > 100 {
		p.Limit = 40
	}
	args := []any{}
	add := func(v any) string { args = append(args, v); return fmt.Sprintf("$%d", len(args)) }

	where := []string{"sh.status = 'approved'", "it.status NOT IN ('repair','hidden')"}
	if p.CategoryID != "" {
		where = append(where, "it.category_id = "+add(p.CategoryID)+"::uuid")
	}
	if p.ShopID != "" {
		where = append(where, "it.shop_id = "+add(p.ShopID)+"::uuid")
	}
	if p.Occasion != "" {
		where = append(where, "lower(it.occasion) = lower("+add(p.Occasion)+")")
	}
	if p.Size != "" {
		where = append(where, "lower(it.size) = lower("+add(p.Size)+")")
	}
	if p.Color != "" {
		where = append(where, "lower(it.color) = lower("+add(p.Color)+")")
	}
	if p.MinPrice != nil {
		where = append(where, "it.price_per_day >= "+add(*p.MinPrice))
	}
	if p.MaxPrice != nil {
		where = append(where, "it.price_per_day <= "+add(*p.MaxPrice))
	}
	if p.Featured {
		where = append(where, "it.featured = true")
	}
	if p.Query != "" {
		where = append(where, "it.search_text ILIKE '%' || lower("+add(p.Query)+") || '%'")
	}

	order := "it.created_at DESC"
	switch p.Sort {
	case "popular":
		order = "it.rent_count DESC, it.rating DESC, it.created_at DESC"
	case "price_asc":
		order = "it.price_per_day ASC NULLS LAST"
	case "price_desc":
		order = "it.price_per_day DESC NULLS LAST"
	case "nearest":
		if p.Lat != nil && p.Lng != nil {
			pt := "ST_SetSRID(ST_MakePoint(" + add(*p.Lng) + "," + add(*p.Lat) + "),4326)::geography"
			order = "ST_Distance(sh.location, " + pt + ") ASC NULLS LAST"
		}
	}

	q := `SELECT ` + itemCols + `, ` + shopLiteCols + `
		FROM items it JOIN shops sh ON sh.id = it.shop_id
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY ` + order + `
		LIMIT ` + add(p.Limit) + ` OFFSET ` + add(p.Offset)

	rows, err := s.pool.Query(ctx, q, args...)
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
	if p.UserID != "" {
		if err := s.attachWishlist(ctx, out, p.UserID); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// GetItem returns a single item with photos, shop, category and wishlist flag.
func (s *Store) GetItem(ctx context.Context, id, userID string) (*domain.Item, error) {
	q := `SELECT ` + itemCols + `, ` + shopLiteCols + `
		FROM items it JOIN shops sh ON sh.id = it.shop_id WHERE it.id = $1`
	it, err := scanItemRow(s.pool.QueryRow(ctx, q, id), true)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	list := []domain.Item{*it}
	if err := s.attachPhotos(ctx, list, []string{it.ID}); err != nil {
		return nil, err
	}
	if userID != "" {
		_ = s.attachWishlist(ctx, list, userID)
	}
	*it = list[0]

	if it.CategoryID != nil {
		var c domain.Category
		if err := s.pool.QueryRow(ctx, `
			SELECT id, name, coalesce(name_am,''), slug, coalesce(icon,''), sort
			FROM categories WHERE id=$1`, *it.CategoryID).
			Scan(&c.ID, &c.Name, &c.NameAm, &c.Slug, &c.Icon, &c.Sort); err == nil {
			it.Category = &c
		}
	}
	return it, nil
}

// SimilarItems returns other visible items in the same category.
func (s *Store) SimilarItems(ctx context.Context, itemID, categoryID string, limit int) ([]domain.Item, error) {
	if limit <= 0 {
		limit = 8
	}
	if categoryID == "" {
		return []domain.Item{}, nil
	}
	q := `SELECT ` + itemCols + `, ` + shopLiteCols + `
		FROM items it JOIN shops sh ON sh.id = it.shop_id
		WHERE sh.status='approved' AND it.status NOT IN ('repair','hidden')
		  AND it.category_id = $1::uuid AND it.id <> $2::uuid
		ORDER BY it.rating DESC, it.created_at DESC LIMIT $3`
	rows, err := s.pool.Query(ctx, q, categoryID, itemID, limit)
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

// attachPhotos loads photos for the given items (by position).
func (s *Store) attachPhotos(ctx context.Context, items []domain.Item, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	rows, err := s.pool.Query(ctx,
		`SELECT item_id, url FROM item_photos WHERE item_id = ANY($1) ORDER BY sort, id`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	byItem := map[string][]string{}
	for rows.Next() {
		var itemID, url string
		if err := rows.Scan(&itemID, &url); err != nil {
			return err
		}
		byItem[itemID] = append(byItem[itemID], url)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range items {
		items[i].Photos = byItem[items[i].ID]
	}
	return nil
}

func (s *Store) attachWishlist(ctx context.Context, items []domain.Item, userID string) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]string, len(items))
	for i, it := range items {
		ids[i] = it.ID
	}
	rows, err := s.pool.Query(ctx,
		`SELECT item_id FROM wishlists WHERE user_id=$1 AND item_id = ANY($2)`, userID, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	wished := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return err
		}
		wished[id] = true
	}
	for i := range items {
		items[i].Wishlisted = wished[items[i].ID]
	}
	return rows.Err()
}
