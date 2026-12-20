package store

import (
	"context"

	"github.com/medicine-finder/backend/internal/domain"
)

// ListItemReviews returns an item's reviews, newest first.
func (s *Store) ListItemReviews(ctx context.Context, itemID string, limit int) ([]domain.Review, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, coalesce(author_name,''), rating, coalesce(comment,''), created_at
		FROM reviews WHERE item_id=$1 ORDER BY created_at DESC LIMIT $2`, itemID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Review{}
	for rows.Next() {
		var r domain.Review
		if err := rows.Scan(&r.ID, &r.AuthorName, &r.Rating, &r.Comment, &r.CreatedAt); err != nil {
			return nil, err
		}
		r.ItemID = itemID
		out = append(out, r)
	}
	return out, rows.Err()
}
