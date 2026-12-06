// Package database initiates and provides an application side connection pool
// with postgres db, it defines the DB struct type which hold a field a pointer
// towards *pgxpool.Pool
package database

//time package is gonna be used to set time measurements
//context is to set deadline for the ping request
//we're gonna use pgxpool package for the pool connection
//fmt is for formatting errors in this package

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

//defining the DB struct which for now will hold the pointer
//to the pgxpool.Pool.

// DB struct type is exported but it's fields are not and the underlying
//structure is hidden , instead we're gonna define methods on the DB type.

type DB struct {
	pool *pgxpool.Pool
}

<<<<<<< HEAD
// function New , initializes the connection with the postgres database by taking connection string
// and a context.Context type and returns a pointer to the DB struct type(*DB)

func New(pgString string, ctx context.Context) (*DB, error) {
=======
//func New initiates and configures the DB pool connection, this by taking
//2 parameters(connection string, ctx context.Context) and returns
// DB type or an error.

// New takes a dsn parameter stands for "data source name" which is the connection string.
func New(dsn string, ctx context.Context) (*DB, error) {
>>>>>>> 7e1e214 (modified the database/db.go file a bit)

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
<<<<<<< HEAD
		return nil, fmt.Errorf("ping database : %w", err)
=======

		return nil, fmt.Errorf("failed to ping using pgxpool: %w", err)
>>>>>>> 7e1e214 (modified the database/db.go file a bit)
	}

	return &DB{pool: pool}, nil

}

//here we defined the method Pool on DB struct type as a pointer reciever
//and it is exported to hide implemntation

func (d *DB) Pool() *pgxpool.Pool {

	return d.pool
}

//here Close is exported method to close all the pool connections as nuke
//all button

func (d *DB) Close() {

	d.pool.Close()
}
