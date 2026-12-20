package store

import (
	"context"

	"github.com/medicine-finder/backend/internal/domain"
)

func (s *Store) AddWishlist(ctx context.Context, userID, itemID string) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO wishlists (user_id, item_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`,
		userID, itemID)
	return err
}

func (s *Store) RemoveWishlist(ctx context.Context, userID, itemID string) error {
	_, err := s.pool.Exec(ctx,
		`DELETE FROM wishlists WHERE user_id=$1 AND item_id=$2`, userID, itemID)
	return err
}

// ListWishlist returns the customer's wishlisted items (visible ones), newest
// addition first, with photos and lite shop.
func (s *Store) ListWishlist(ctx context.Context, userID string) ([]domain.Item, error) {
	q := `SELECT ` + itemCols + `, ` + shopLiteCols + `
		FROM wishlists w
		JOIN items it ON it.id = w.item_id
		JOIN shops sh ON sh.id = it.shop_id
		WHERE w.user_id = $1 AND it.status <> 'hidden'
		ORDER BY w.created_at DESC`
	rows, err := s.pool.Query(ctx, q, userID)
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
		it.Wishlisted = true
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
