// Package config provides centralized application configuration management.
package config

// SentryConfig holds Sentry error tracking configuration
type SentryConfig struct {
	DSN              string
	Environment      string
	TracesSampleRate float64
}

// loadSentryConfig loads Sentry configuration from environment
func loadSentryConfig() SentryConfig {
	return SentryConfig{
		DSN:              getEnv("SENTRY_DSN", ""),
		Environment:      getEnv("GO_ENV", "development"),
		TracesSampleRate: 1.0, // 100% sampling for now
	}
}

// IsEnabled returns true if Sentry is configured
func (c *SentryConfig) IsEnabled() bool {
	return c.DSN != ""
}
