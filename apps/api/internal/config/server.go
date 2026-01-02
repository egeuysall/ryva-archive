// Package config provides centralized application configuration management.
package config

import (
	"fmt"
)

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Port        string
	Environment string
	Host        string
}

// loadServerConfig loads server configuration from environment
func loadServerConfig() ServerConfig {
	return ServerConfig{
		Port:        getEnv("PORT", "8080"),
		Environment: getEnv("GO_ENV", "development"),
		Host:        getEnv("HOST", "0.0.0.0"),
	}
}

// Validate validates server configuration
func (c *ServerConfig) Validate() error {
	if c.Port == "" {
		return fmt.Errorf("port is required")
	}

	validEnvs := map[string]bool{
		"development": true,
		"staging":     true,
		"production":  true,
		"test":        true,
	}
	if !validEnvs[c.Environment] {
		return fmt.Errorf("invalid environment: %s (must be development, staging, production, or test)", c.Environment)
	}

	return nil
}

// GetAddress returns the server address with port
func (c *ServerConfig) GetAddress() string {
	return c.Host + ":" + c.Port
}

// GetPort returns the server port with colon prefix (for compatibility)
func (c *ServerConfig) GetPort() string {
	return ":" + c.Port
}

// IsDevelopment returns true if running in development environment
func (c *ServerConfig) IsDevelopment() bool {
	return c.Environment == "development"
}

// IsProduction returns true if running in production environment
func (c *ServerConfig) IsProduction() bool {
	return c.Environment == "production"
}
