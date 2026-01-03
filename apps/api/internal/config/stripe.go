// Package config provides centralized application configuration management.
package config

import (
	"fmt"
)

// StripeConfig holds Stripe payment configuration
type StripeConfig struct {
	SecretKey       string
	WebhookSecret   string
	PersonalPriceID string
	TeamPriceID     string
	SuccessURL      string
	CancelURL       string
}

// loadStripeConfig loads Stripe configuration from environment
func loadStripeConfig() StripeConfig {
	return StripeConfig{
		SecretKey:       getEnv("STRIPE_SECRET_KEY", ""),
		WebhookSecret:   getEnv("STRIPE_WEBHOOK_SECRET", ""),
		PersonalPriceID: getEnv("STRIPE_PERSONAL_PRICE_ID", ""),
		TeamPriceID:     getEnv("STRIPE_TEAM_PRICE_ID", ""),
		SuccessURL:      getEnv("STRIPE_SUCCESS_URL", ""),
		CancelURL:       getEnv("STRIPE_CANCEL_URL", ""),
	}
}

// Validate validates Stripe configuration
func (c *StripeConfig) Validate(environment string) error {
	if c.SecretKey == "" {
		return fmt.Errorf("STRIPE_SECRET_KEY is required")
	}

	if c.WebhookSecret == "" {
		return fmt.Errorf("STRIPE_WEBHOOK_SECRET is required")
	}

	// Warn about missing price IDs in production
	if environment == EnvironmentProduction {
		if c.PersonalPriceID == "" {
			fmt.Println("Warning: STRIPE_PERSONAL_PRICE_ID is not set")
		}
		if c.TeamPriceID == "" {
			fmt.Println("Warning: STRIPE_TEAM_PRICE_ID is not set")
		}
	}

	return nil
}
