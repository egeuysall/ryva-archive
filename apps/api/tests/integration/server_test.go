package integration

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/getsentry/sentry-go"
	sentryhttp "github.com/getsentry/sentry-go/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	// Initialize Sentry for tests (optional)
	os.Setenv("GO_ENV", "test")
	os.Exit(m.Run())
}

// TestRootEndpoint tests the root "/" endpoint
func TestRootEndpoint(t *testing.T) {
	// Setup
	handler := createRootHandler()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	w := httptest.NewRecorder()

	// Execute
	handler.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"status":"ok","message":"API server is running"}`, w.Body.String())
}

// TestRootEndpointWithDifferentMethods tests that root endpoint handles different HTTP methods
func TestRootEndpointWithDifferentMethods(t *testing.T) {
	tests := []struct {
		name   string
		method string
	}{
		{"GET request", http.MethodGet},
		{"POST request", http.MethodPost},
		{"PUT request", http.MethodPut},
		{"DELETE request", http.MethodDelete},
		{"PATCH request", http.MethodPatch},
	}

	handler := createRootHandler()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/", http.NoBody)
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code)
			assert.JSONEq(t, `{"status":"ok","message":"API server is running"}`, w.Body.String())
		})
	}
}

// TestHealthEndpoint tests the health check endpoint
func TestHealthEndpoint(t *testing.T) {
	// Setup
	handler := createHealthHandler()
	req := httptest.NewRequest(http.MethodGet, "/health", http.NoBody)
	w := httptest.NewRecorder()

	// Execute
	handler.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"status":"healthy"}`, w.Body.String())
}

// TestHealthEndpointMultipleCalls ensures health endpoint is consistent
func TestHealthEndpointMultipleCalls(t *testing.T) {
	handler := createHealthHandler()

	for i := 0; i < 5; i++ {
		t.Run(fmt.Sprintf("call_%d", i+1), func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/health", http.NoBody)
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code)
			assert.JSONEq(t, `{"status":"healthy"}`, w.Body.String())
		})
	}
}

// TestSentryIntegration tests that Sentry middleware doesn't break the handlers
func TestSentryIntegration(t *testing.T) {
	// Initialize Sentry with a dummy DSN for testing
	err := sentry.Init(sentry.ClientOptions{
		Dsn:              "",
		Environment:      "test",
		TracesSampleRate: 0,
	})
	require.NoError(t, err)
	defer sentry.Flush(0)

	// Test root endpoint with Sentry
	t.Run("root endpoint with sentry", func(t *testing.T) {
		handler := createRootHandler()
		req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		w := httptest.NewRecorder()

		handler.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	// Test health endpoint with Sentry
	t.Run("health endpoint with sentry", func(t *testing.T) {
		handler := createHealthHandler()
		req := httptest.NewRequest(http.MethodGet, "/health", http.NoBody)
		w := httptest.NewRecorder()

		handler.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})
}

// TestResponseHeaders verifies that response headers are set correctly
func TestResponseHeaders(t *testing.T) {
	tests := []struct {
		handler     http.Handler
		wantHeaders map[string]string
		name        string
		endpoint    string
	}{
		{
			name:     "root endpoint headers",
			handler:  createRootHandler(),
			endpoint: "/",
			wantHeaders: map[string]string{
				"Content-Type": "application/json",
			},
		},
		{
			name:     "health endpoint headers",
			handler:  createHealthHandler(),
			endpoint: "/health",
			wantHeaders: map[string]string{
				"Content-Type": "application/json",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.endpoint, http.NoBody)
			w := httptest.NewRecorder()

			tt.handler.ServeHTTP(w, req)

			for key, want := range tt.wantHeaders {
				got := w.Header().Get(key)
				assert.Equal(t, want, got, "header %s mismatch", key)
			}
		})
	}
}

// Helper functions to create handlers (mimicking main.go logic)

func createRootHandler() http.Handler {
	sentryHandler := sentryhttp.New(sentryhttp.Options{
		Repanic: true,
	})

	return sentryHandler.Handle(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"ok","message":"API server is running"}`)
	}))
}

func createHealthHandler() http.Handler {
	sentryHandler := sentryhttp.New(sentryhttp.Options{
		Repanic: true,
	})

	return sentryHandler.Handle(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"healthy"}`)
	}))
}
