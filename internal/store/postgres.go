package store

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

// Postgres implements Store against a PostgreSQL database.
type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

// compile-time interface check
var _ Store = (*Postgres)(nil)
