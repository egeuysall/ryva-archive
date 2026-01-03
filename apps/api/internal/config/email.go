// Package config provides centralized application configuration management.
package config

import "fmt"

// EmailConfig holds email service configuration (Resend)
type EmailConfig struct {
	APIKey     string
	AudienceID string
	FromEmail  string
	FromName   string
	BaseURL    string
}

// loadEmailConfig loads email configuration from environment
func loadEmailConfig() EmailConfig {
	return EmailConfig{
		APIKey:     getEnv("RESEND_API_KEY", ""),
		AudienceID: getEnv("RESEND_AUDIENCE_ID", ""),
		FromEmail:  getEnv("EMAIL_FROM_ADDRESS", "noreply@ryva.dev"),
		FromName:   getEnv("EMAIL_FROM_NAME", "Ryva"),
		BaseURL:    getEnv("BASE_URL", "https://ryva.dev"),
	}
}

// Validate validates email configuration
func (c *EmailConfig) Validate() error {
	// Email is optional in development, but required in production
	// We'll just warn for now
	if c.APIKey == "" {
		fmt.Println("Warning: RESEND_API_KEY is not set - email functionality will be disabled")
	}

	return nil
}
