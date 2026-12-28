package database

import (
	"context"
	"errors"
	"net"
	"net/url"

	"crm-system/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

const maxConnections = 10

// NewPostgresPool creates and initializes a PostgreSQL connection pool.
func NewPostgresPool(
	ctx context.Context,
	cfg config.Config,
) (*pgxpool.Pool, error) {
	databaseURL := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.DBUser, cfg.DBPassword),
		Host:   net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		Path:   cfg.DBName,
	}

	query := databaseURL.Query()
	query.Set("sslmode", "disable")
	databaseURL.RawQuery = query.Encode()

	poolConfig, err := pgxpool.ParseConfig(databaseURL.String())
	if err != nil {
		return nil, errors.Join(errors.New("parse database config"), err)
	}

	poolConfig.MaxConns = maxConnections

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, errors.Join(errors.New("create database pool"), err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, errors.Join(errors.New("ping database"), err)
	}

	return pool, nil
}
