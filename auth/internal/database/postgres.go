package database

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"auth-svc/config"
	"auth-svc/gen/db/oauthqr"
	"auth-svc/pkg/log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	HealthCheckPeriod = 1 * time.Minute
)

type Auth struct {
	config  *config.Config
	logger  log.Logger
	pool    *pgxpool.Pool
	querier *oauthqr.Queries
}

func NewAuth(ctx context.Context, l log.Logger, c *config.Config) (*Auth, error) {
	pg := &Auth{
		logger: l,
		config: c,
	}

	poolCfg, err := pgxpool.ParseConfig(pg.dns())
	if err != nil {
		return nil, fmt.Errorf("failed to parse auth_svc database config: %w", err)
	}

	poolCfg.MaxConns = int32(c.Database.Auth.MaxOpenConns)
	poolCfg.MinConns = int32(c.Database.Auth.MaxIdleConns)
	poolCfg.MaxConnLifetime = time.Duration(c.Database.Auth.MaxConnLifetime) * time.Second
	poolCfg.MaxConnIdleTime = time.Duration(c.Database.Auth.MaxIdleTime) * time.Second
	poolCfg.HealthCheckPeriod = HealthCheckPeriod

	pgPool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create auth_svc database pool: %w", err)
	}

	pg.querier = oauthqr.New(pgPool)
	pg.pool = pgPool

	return pg, nil
}

func (p *Auth) dns() string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(p.config.Database.Auth.Username, p.config.Database.Auth.Password),
		Host:   fmt.Sprintf("%s:%s", p.config.Database.Auth.Host, p.config.Database.Auth.Port),
		Path:   p.config.Database.Auth.Database,
	}

	q := u.Query()
	q.Set("sslmode", "disable")
	u.RawQuery = q.Encode()

	return u.String()
}

func (p *Auth) Querier() *oauthqr.Queries {
	return p.querier
}

func (p *Auth) WithTx(ctx context.Context, fn func(q *oauthqr.Queries) error) error {
	tx, err := p.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(p.querier.WithTx(tx)); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

func (p *Auth) Pool() *pgxpool.Pool {
	return p.pool
}

func (p *Auth) Ping(ctx context.Context) error {
	if p.pool == nil {
		return nil
	}
	if err := p.pool.Ping(ctx); err != nil {
		return fmt.Errorf("failed to ping auth_svc database: %w", err)
	}
	return nil
}

func (p *Auth) Close(_ context.Context) error {
	if p.pool != nil {
		p.pool.Close()
	}
	return nil
}
