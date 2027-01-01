// Package database opens PostgreSQL and runs transactions.
package database

import (
	"context"
	"errors"
	"fmt"

	"service-request/gen/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	*db.Queries
	pool *pgxpool.Pool
}

func Open(ctx context.Context, url string) (*DB, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return &DB{Queries: db.New(pool), pool: pool}, nil
}

func (d *DB) Close() { d.pool.Close() }

func (d *DB) Ping(ctx context.Context) error { return d.pool.Ping(ctx) }

func (d *DB) WithTx(ctx context.Context, fn func(q *db.Queries) error) error {
	return pgx.BeginFunc(ctx, d.pool, func(tx pgx.Tx) error { return fn(d.Queries.WithTx(tx)) })
}

func IsNotFound(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

func IsDuplicate(err error) bool { return hasCode(err, "23505") }

// IsBadText reports text PostgreSQL cannot store, such as a NUL character.
func IsBadText(err error) bool { return hasCode(err, "22021") || hasCode(err, "22P05") }

func hasCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}
