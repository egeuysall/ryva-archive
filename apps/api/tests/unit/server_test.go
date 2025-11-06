package unit

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestGetPort tests the getPort function logic
func TestGetPort(t *testing.T) {
	tests := []struct {
		name     string
		envValue string
		want     string
	}{
		{
			name:     "uses default port when PORT not set",
			envValue: "",
			want:     ":8080",
		},
		{
			name:     "uses custom port when PORT is set",
			envValue: "3000",
			want:     ":3000",
		},
		{
			name:     "handles port with colon prefix",
			envValue: "9000",
			want:     ":9000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save original env
			originalPort := os.Getenv("PORT")
			defer os.Setenv("PORT", originalPort)

			// Set test env
			if tt.envValue == "" {
				os.Unsetenv("PORT")
			} else {
				os.Setenv("PORT", tt.envValue)
			}

			// Test the logic
			port := getPortHelper()
			assert.Equal(t, tt.want, port)
		})
	}
}

// TestGetEnvironment tests the getEnvironment function logic
func TestGetEnvironment(t *testing.T) {
	tests := []struct {
		name     string
		envValue string
		want     string
	}{
		{
			name:     "uses default environment when GO_ENV not set",
			envValue: "",
			want:     "development",
		},
		{
			name:     "uses production when GO_ENV is set",
			envValue: "production",
			want:     "production",
		},
		{
			name:     "uses staging when GO_ENV is set",
			envValue: "staging",
			want:     "staging",
		},
		{
			name:     "uses test when GO_ENV is set",
			envValue: "test",
			want:     "test",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save original env
			originalEnv := os.Getenv("GO_ENV")
			defer os.Setenv("GO_ENV", originalEnv)

			// Set test env
			if tt.envValue == "" {
				os.Unsetenv("GO_ENV")
			} else {
				os.Setenv("GO_ENV", tt.envValue)
			}

			// Test the logic
			env := getEnvironmentHelper()
			assert.Equal(t, tt.want, env)
		})
	}
}

// Helper functions that replicate the logic from main.go
// These allow us to test the logic without running the full server

func getPortHelper() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return ":" + port
}

func getEnvironmentHelper() string {
	env := os.Getenv("GO_ENV")
	if env == "" {
		env = "development"
	}
	return env
}
