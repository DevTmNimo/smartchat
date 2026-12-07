// Package database initiates and provides an application side connection pool
// with postgres db, it defines the DB struct type which hold a field a pointer
// towards *pgxpool.Pool
package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DB struct type is exported but its fields are not, and the underlying
// structure is hidden; instead we define methods on the DB type.
type DB struct {
	pool *pgxpool.Pool
}

// New initiates and configures the DB pool connection. It takes a context
// and a dsn ("data source name", the connection string) and returns a *DB
// or an error.
func New(ctx context.Context, dsn string) (*DB, error) {

	cfg, err := pgxpool.ParseConfig(dsn)

	if err != nil {

		return nil, err
	}

	cfg.MaxConns = 15
	cfg.MaxConnIdleTime = 30 * time.Minute
	cfg.MaxConnLifetime = time.Hour
	cfg.MinConns = 5

	pool, err := pgxpool.NewWithConfig(ctx, cfg)

	if err != nil {

		return nil, fmt.Errorf("failed to return the pool : %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {

		pool.Close()

		return nil, fmt.Errorf("failed to ping using pgxpool: %w", err)
	}

	return &DB{pool: pool}, nil

}

// Pool returns the underlying pool. It is exported to hide the implementation
// (the field itself stays unexported).
func (d *DB) Pool() *pgxpool.Pool {

	return d.pool
}

// Close closes all the pool connections, the "nuke all" button.
func (d *DB) Close() {

	d.pool.Close()
}
