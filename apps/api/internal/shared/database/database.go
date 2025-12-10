// Package database provides database connection pool management and configuration
package database

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Config holds database configuration
type Config struct {
	URL             string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
	IsDevelopment   bool
}

// setDefaults applies default configuration values based on environment
func setDefaults(config *Config) {
	if config.IsDevelopment {
		// Development: aggressive recycling to prevent prepared statement conflicts
		if config.MaxConns == 0 {
			config.MaxConns = 3
		}
		if config.MinConns == 0 {
			config.MinConns = 1
		}
		if config.MaxConnLifetime == 0 {
			config.MaxConnLifetime = 5 * time.Minute
		}
		if config.MaxConnIdleTime == 0 {
			config.MaxConnIdleTime = 1 * time.Minute
		}
	} else {
		// Production: conservative values for managed databases with replicas
		if config.MaxConns == 0 {
			config.MaxConns = 10
		}
		if config.MinConns == 0 {
			config.MinConns = 2
		}
		if config.MaxConnLifetime == 0 {
			config.MaxConnLifetime = 1 * time.Hour
		}
		if config.MaxConnIdleTime == 0 {
			config.MaxConnIdleTime = 30 * time.Minute
		}
	}
}

// NewPool creates a new database connection pool
func NewPool(ctx context.Context, config Config) (*pgxpool.Pool, error) {
	if config.URL == "" {
		config.URL = os.Getenv("DATABASE_URL")
	}

	if config.URL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	setDefaults(&config)

	poolConfig, err := pgxpool.ParseConfig(config.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database URL: %w", err)
	}

	poolConfig.MaxConns = config.MaxConns
	poolConfig.MinConns = config.MinConns
	poolConfig.MaxConnLifetime = config.MaxConnLifetime
	poolConfig.MaxConnIdleTime = config.MaxConnIdleTime

	// Disable prepared statement cache in development to prevent conflicts during hot-reload
	// In production, prepared statements improve performance significantly
	if config.IsDevelopment {
		poolConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Test connection
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return pool, nil
}
