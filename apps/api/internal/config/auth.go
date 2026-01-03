// Package config provides centralized application configuration management.
package config

import "fmt"

// AuthConfig holds authentication configuration
type AuthConfig struct {
	JWTSecret   string
	SupabaseURL string
	SupabaseKey string
}

// loadAuthConfig loads authentication configuration from environment
func loadAuthConfig() AuthConfig {
	return AuthConfig{
		JWTSecret:   getEnv("JWT_SECRET", ""),
		SupabaseURL: getEnv("SUPABASE_URL", ""),
		SupabaseKey: getEnv("SUPABASE_KEY", ""),
	}
}

// Validate validates authentication configuration
func (c *AuthConfig) Validate() error {
	if c.JWTSecret == "" {
		return fmt.Errorf("JWT_SECRET is required")
	}

	if c.SupabaseURL == "" {
		return fmt.Errorf("SUPABASE_URL is required")
	}

	// Supabase key is optional for some use cases
	// but we'll warn if it's missing
	if c.SupabaseKey == "" {
		fmt.Println("Warning: SUPABASE_KEY is not set")
	}

	return nil
}
