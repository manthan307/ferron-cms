package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewDBPool(ctx context.Context, dbStr string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dbStr)
	if err != nil {
		return nil, fmt.Errorf("Can't connect to db, please check connection string: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("Error connecting to database: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("Unable to ping database: %w", err)
	}

	return pool, nil
}
