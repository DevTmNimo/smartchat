// Package database provides the connection pool to the postgres database

package database

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DB type is an isolated database struct that holds the connection pool pointer and may also contain other databases connections in the future

type DB struct {
	pool *pgxpool.Pool
}

// function init takes database_url_string and parent global context , and returns either an error or a pointer of pgxpool.Pool type(*pgxpool.Pool)
// this function configures the database connection pool via the cfg object

func Init(dbString string, ctx context.Context) (*pgxpool.Pool, error) {

	cfg, err := pgxpool.ParseConfig(dbString)

	if err != nil {
		return nil, err
	}

	cfg.MaxConns = 5

}
