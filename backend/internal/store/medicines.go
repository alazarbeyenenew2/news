package store

import (
	"context"

	"github.com/medicine-finder/backend/internal/domain"
)

// SearchMedicines returns catalog entries matching the query across English
// and Amharic brand/generic names, using trigram similarity (typo-tolerant).
func (s *Store) SearchMedicines(ctx context.Context, query string, limit int) ([]domain.Medicine, error) {
	if limit <= 0 || limit > 50 {
		limit = 15
	}
	const q = `
		SELECT id, generic_name, coalesce(generic_name_am,''), coalesce(brand_name,''),
		       coalesce(brand_name_am,''), coalesce(form,''), coalesce(strength,'')
		FROM medicines
		WHERE search_text ILIKE '%' || lower($1) || '%'
		   OR search_text % lower($1)
		ORDER BY similarity(search_text, lower($1)) DESC, generic_name
		LIMIT $2`
	rows, err := s.pool.Query(ctx, q, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanMedicines(rows)
}

func (s *Store) GetMedicine(ctx context.Context, id string) (*domain.Medicine, error) {
	const q = `
		SELECT id, generic_name, coalesce(generic_name_am,''), coalesce(brand_name,''),
		       coalesce(brand_name_am,''), coalesce(form,''), coalesce(strength,'')
		FROM medicines WHERE id = $1`
	var m domain.Medicine
	err := s.pool.QueryRow(ctx, q, id).Scan(&m.ID, &m.GenericName, &m.GenericNameAm,
		&m.BrandName, &m.BrandNameAm, &m.Form, &m.Strength)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *Store) ListMedicines(ctx context.Context, limit, offset int) ([]domain.Medicine, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	const q = `
		SELECT id, generic_name, coalesce(generic_name_am,''), coalesce(brand_name,''),
		       coalesce(brand_name_am,''), coalesce(form,''), coalesce(strength,'')
		FROM medicines ORDER BY generic_name LIMIT $1 OFFSET $2`
	rows, err := s.pool.Query(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanMedicines(rows)
}

func (s *Store) CreateMedicine(ctx context.Context, m *domain.Medicine) (*domain.Medicine, error) {
	const q = `
		INSERT INTO medicines (generic_name, generic_name_am, brand_name, brand_name_am, form, strength)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, generic_name, coalesce(generic_name_am,''), coalesce(brand_name,''),
		          coalesce(brand_name_am,''), coalesce(form,''), coalesce(strength,'')`
	var out domain.Medicine
	err := s.pool.QueryRow(ctx, q, m.GenericName, nz(m.GenericNameAm), nz(m.BrandName),
		nz(m.BrandNameAm), nz(m.Form), nz(m.Strength)).
		Scan(&out.ID, &out.GenericName, &out.GenericNameAm, &out.BrandName,
			&out.BrandNameAm, &out.Form, &out.Strength)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

type rowScanner interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}

func scanMedicines(rows rowScanner) ([]domain.Medicine, error) {
	out := []domain.Medicine{}
	for rows.Next() {
		var m domain.Medicine
		if err := rows.Scan(&m.ID, &m.GenericName, &m.GenericNameAm, &m.BrandName,
			&m.BrandNameAm, &m.Form, &m.Strength); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
