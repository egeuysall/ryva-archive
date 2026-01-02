// Package config provides centralized application configuration management.
package config

import (
	"fmt"
	"time"
)

// DatabaseConfig holds database connection configuration
type DatabaseConfig struct {
	URL             string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

// loadDatabaseConfig loads database configuration from environment
func loadDatabaseConfig() DatabaseConfig {
	return DatabaseConfig{
		URL:             getEnv("DATABASE_URL", ""),
		MaxConns:        getInt32Env("DB_MAX_CONNS", 25),
		MinConns:        getInt32Env("DB_MIN_CONNS", 5),
		MaxConnLifetime: getDurationEnv("DB_MAX_CONN_LIFETIME", 1*time.Hour),
		MaxConnIdleTime: getDurationEnv("DB_MAX_CONN_IDLE_TIME", 30*time.Minute),
	}
}

// Validate validates database configuration
func (c *DatabaseConfig) Validate() error {
	if c.URL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}

	if c.MaxConns <= 0 {
		return fmt.Errorf("max connections must be positive")
	}

	if c.MinConns < 0 {
		return fmt.Errorf("min connections must be non-negative")
	}

	if c.MinConns > c.MaxConns {
		return fmt.Errorf("min connections (%d) cannot be greater than max connections (%d)", c.MinConns, c.MaxConns)
	}

	return nil
}
