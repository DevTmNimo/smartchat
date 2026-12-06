// Package database provides a connection pool of a postgres database
package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// type DB struct provides a pointer of type *pgxpool.Pool and may also over time contain
// other objects such as a Nosql database or a redis in memory database or an object
// aka Object storage database such as S3

type DB struct {
	pool *pgxpool.Pool
}

// function New , initializes the connection with the postgres database by taking connection string
// and a context.Context type and returns a pointer to the DB struct type(*DB)

func New(pgString string, ctx context.Context) (*DB, error) {

	cfg, err := pgxpool.ParseConfig(pgString)

	if err != nil {

		return nil, err
	}

	cfg.MaxConns = 5
	cfg.MaxConnIdleTime = 30 * time.Minute
	cfg.MaxConnLifetime = time.Hour
	cfg.MinConns = 3

	pool, err := pgxpool.NewWithConfig(ctx, cfg)

	if err != nil {

		return nil, fmt.Errorf("failed to return a pool : %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {

		pool.Close()
		return nil, fmt.Errorf("ping database : %w", err)
	}

	return &DB{pool: pool}, nil

}

// Close method closes the pool connection with the database(all pool connections)
func (d *DB) Close() {
	d.pool.Close()
}

// Pool returns the underlying pgx pool
func (d *DB) Pool() *pgxpool.Pool {

	return d.pool
}
