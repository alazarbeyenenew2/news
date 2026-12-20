package store

import "github.com/jackc/pgx/v5/pgxpool"

// Store is the data-access layer over the Postgres pool. Methods are grouped
// by aggregate across the files in this package.
type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

// Pool exposes the underlying pool for the rare caller that needs a tx.
func (s *Store) Pool() *pgxpool.Pool { return s.pool }
