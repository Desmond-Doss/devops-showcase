package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const uniqueViolation = "23505"

// The advisory lock serialises replicas that start at the same time.
const schema = `
SELECT pg_advisory_xact_lock(727001);
CREATE TABLE IF NOT EXISTS links (
	code       text        PRIMARY KEY,
	url        text        NOT NULL,
	hits       bigint      NOT NULL DEFAULT 0,
	created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS links_created_at_idx ON links (created_at DESC);`

// Postgres is the production Store.
type Postgres struct{ pool *pgxpool.Pool }

// NewPostgres opens a connection pool. It does not require the database to be up.
func NewPostgres(ctx context.Context, dsn string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("open pool: %w", err)
	}
	return &Postgres{pool: pool}, nil
}

// Migrate creates the schema if needed.
func (p *Postgres) Migrate(ctx context.Context) error {
	_, err := p.pool.Exec(ctx, schema)
	return err
}

// Close releases all connections.
func (p *Postgres) Close() { p.pool.Close() }

// Create implements Store.
func (p *Postgres) Create(ctx context.Context, code, url string) (Link, error) {
	l, err := p.one(ctx, `INSERT INTO links (code, url) VALUES ($1, $2)
		RETURNING code, url, hits, created_at`, code, url)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return Link{}, ErrConflict
	}
	return l, err
}

// Visit implements Store.
func (p *Postgres) Visit(ctx context.Context, code string) (Link, error) {
	return p.one(ctx, `UPDATE links SET hits = hits + 1 WHERE code = $1
		RETURNING code, url, hits, created_at`, code)
}

// Recent implements Store.
func (p *Postgres) Recent(ctx context.Context, limit int) ([]Link, error) {
	rows, err := p.pool.Query(ctx, `SELECT code, url, hits, created_at
		FROM links ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Link])
}

// Ping implements Store.
func (p *Postgres) Ping(ctx context.Context) error { return p.pool.Ping(ctx) }

func (p *Postgres) one(ctx context.Context, sql string, args ...any) (Link, error) {
	rows, err := p.pool.Query(ctx, sql, args...)
	if err != nil {
		return Link{}, err
	}
	l, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Link])
	if errors.Is(err, pgx.ErrNoRows) {
		return Link{}, ErrNotFound
	}
	return l, err
}
