package store

import (
	"context"

	"github.com/medicine-finder/backend/internal/domain"
)

func (s *Store) ListCategories(ctx context.Context) ([]domain.Category, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, coalesce(name_am,''), slug, coalesce(icon,''), sort
		FROM categories ORDER BY sort, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Category{}
	for rows.Next() {
		var c domain.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.NameAm, &c.Slug, &c.Icon, &c.Sort); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) CreateCategory(ctx context.Context, name, nameAm, slug, icon string, sort int) (*domain.Category, error) {
	var c domain.Category
	err := s.pool.QueryRow(ctx, `
		INSERT INTO categories (name, name_am, slug, icon, sort)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id, name, coalesce(name_am,''), slug, coalesce(icon,''), sort`,
		name, nz(nameAm), slug, nz(icon), sort).
		Scan(&c.ID, &c.Name, &c.NameAm, &c.Slug, &c.Icon, &c.Sort)
	if err != nil {
		return nil, err
	}
	return &c, nil
}
