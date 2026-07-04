// Package postgres implements the domain repository interfaces using PostgreSQL.
// It lives in the adapter (outer) ring — domain code never imports this package.
package postgres

import (
	"context"
	"fmt"

	// pgxpool manages a connection pool — a fixed set of reusable DB connections.
	// Why a pool: opening a new TCP connection to Postgres on every request is slow.
	// The pool keeps connections alive and hands them out as needed.
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool opens a pgx connection pool and verifies it with a ping.
// Called once at startup; the pool is shared across all repositories.
func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	// Ping confirms the DB is reachable before we start serving requests.
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return pool, nil
}
