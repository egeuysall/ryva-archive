package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/egeuysall/ryva/internal/router"
	"github.com/egeuysall/ryva/internal/shared/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockWaitlistHandler is a mock implementation of the waitlist handler
type mockWaitlistHandler struct{}

func (m *mockWaitlistHandler) Join(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Successfully joined waitlist",
	})
}

// TestRateLimiter_WaitlistEndpoint tests rate limiting on the actual waitlist endpoint
func TestRateLimiter_WaitlistEndpoint(t *testing.T) {
	// Create router with real middleware and mock handler
	r := router.New(
		middleware.Config{
			AllowedOrigins: []string{"http://localhost:3000"},
			IsDevelopment:  true,
		},
		router.Handlers{
			Waitlist: &mockWaitlistHandler{},
		},
	)

	// The waitlist endpoint is rate limited to 10 requests per minute
	// Make 10 requests - all should succeed
	for i := 0; i < 10; i++ {
		reqBody := map[string]string{
			"email": "test@example.com",
		}
		body, _ := json.Marshal(reqBody)

		req := httptest.NewRequest(http.MethodPost, "/v1/waitlist/", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "192.168.1.100:12345"
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code, "Request %d should succeed", i+1)
	}

	// 11th request should be rate limited
	reqBody := map[string]string{
		"email": "test@example.com",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/v1/waitlist/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "192.168.1.100:12345"
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusTooManyRequests, w.Code, "11th request should be rate limited")

	var response struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
		Meta struct {
			Timestamp string `json:"timestamp"`
		} `json:"meta"`
	}
	err := json.NewDecoder(w.Body).Decode(&response)
	require.NoError(t, err)
	assert.Equal(t, "TOO_MANY_REQUESTS", response.Error.Code)
	assert.Contains(t, response.Error.Message, "Rate limit exceeded")
}

// TestRateLimiter_WaitlistEndpoint_DifferentIPs tests that different IPs have separate quotas
func TestRateLimiter_WaitlistEndpoint_DifferentIPs(t *testing.T) {
	r := router.New(
		middleware.Config{
			AllowedOrigins: []string{"http://localhost:3000"},
			IsDevelopment:  true,
		},
		router.Handlers{
			Waitlist: &mockWaitlistHandler{},
		},
	)

	// IP 1: Use up quota (10 requests)
	for i := 0; i < 10; i++ {
		reqBody := map[string]string{"email": "test1@example.com"}
		body, _ := json.Marshal(reqBody)

		req := httptest.NewRequest(http.MethodPost, "/v1/waitlist/", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "192.168.1.1:12345"
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	}

	// IP 1: Should be rate limited
	reqBody := map[string]string{"email": "test1@example.com"}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/v1/waitlist/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "192.168.1.1:12345"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusTooManyRequests, w.Code)

	// IP 2: Should still have quota available
	reqBody = map[string]string{"email": "test2@example.com"}
	body, _ = json.Marshal(reqBody)
	req = httptest.NewRequest(http.MethodPost, "/v1/waitlist/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "192.168.1.2:12345"
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code, "Different IP should have separate quota")
}

// TestRateLimiter_WaitlistEndpoint_XForwardedFor tests X-Forwarded-For header handling
func TestRateLimiter_WaitlistEndpoint_XForwardedFor(t *testing.T) {
	r := router.New(
		middleware.Config{
			AllowedOrigins: []string{"http://localhost:3000"},
			IsDevelopment:  true,
		},
		router.Handlers{
			Waitlist: &mockWaitlistHandler{},
		},
	)

	// Make 10 requests with X-Forwarded-For header
	for i := 0; i < 10; i++ {
		reqBody := map[string]string{"email": "test@example.com"}
		body, _ := json.Marshal(reqBody)

		req := httptest.NewRequest(http.MethodPost, "/v1/waitlist/", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", "10.0.0.50, 10.0.0.51, 10.0.0.52")
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	}

	// 11th request should be rate limited (same client IP)
	reqBody := map[string]string{"email": "test@example.com"}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/v1/waitlist/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", "10.0.0.50, 10.0.0.99")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusTooManyRequests, w.Code)

	// Different client IP should work
	reqBody = map[string]string{"email": "test@example.com"}
	body, _ = json.Marshal(reqBody)
	req = httptest.NewRequest(http.MethodPost, "/v1/waitlist/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", "10.0.0.99, 10.0.0.50")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code, "Different client IP should have separate quota")
}

// TestRateLimiter_HealthEndpointNotRateLimited tests that health endpoints are not rate limited
func TestRateLimiter_HealthEndpointNotRateLimited(t *testing.T) {
	r := router.New(
		middleware.Config{
			AllowedOrigins: []string{"http://localhost:3000"},
			IsDevelopment:  true,
		},
		router.Handlers{
			Waitlist: &mockWaitlistHandler{},
		},
	)

	// Make 20 requests to health endpoint - all should succeed
	for i := 0; i < 20; i++ {
		req := httptest.NewRequest(http.MethodGet, "/health", http.NoBody)
		req.RemoteAddr = "192.168.1.1:12345"
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code, "Health check should never be rate limited")
	}
}

// TestRateLimiter_RootEndpointNotRateLimited tests that root endpoint is not rate limited
func TestRateLimiter_RootEndpointNotRateLimited(t *testing.T) {
	r := router.New(
		middleware.Config{
			AllowedOrigins: []string{"http://localhost:3000"},
			IsDevelopment:  true,
		},
		router.Handlers{
			Waitlist: &mockWaitlistHandler{},
		},
	)

	// Make 20 requests to root endpoint - all should succeed
	for i := 0; i < 20; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		req.RemoteAddr = "192.168.1.1:12345"
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code, "Root endpoint should never be rate limited")
	}
}

// TestRateLimiter_ConcurrentRequests tests concurrent requests to the same endpoint
func TestRateLimiter_ConcurrentRequests(t *testing.T) {
	r := router.New(
		middleware.Config{
			AllowedOrigins: []string{"http://localhost:3000"},
			IsDevelopment:  true,
		},
		router.Handlers{
			Waitlist: &mockWaitlistHandler{},
		},
	)

	// Make 20 concurrent requests from the same IP
	results := make(chan int, 20)
	for i := 0; i < 20; i++ {
		go func() {
			reqBody := map[string]string{"email": "test@example.com"}
			body, _ := json.Marshal(reqBody)

			req := httptest.NewRequest(http.MethodPost, "/v1/waitlist/", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.RemoteAddr = "192.168.1.1:12345"
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)
			results <- w.Code
		}()
	}

	// Collect results
	successCount := 0
	rateLimitedCount := 0
	for i := 0; i < 20; i++ {
		code := <-results
		switch code {
		case http.StatusOK:
			successCount++
		case http.StatusTooManyRequests:
			rateLimitedCount++
		}
	}

	// Should have exactly 10 successes (the rate limit) and 10 rate limited
	assert.Equal(t, 10, successCount, "Should have 10 successful requests")
	assert.Equal(t, 10, rateLimitedCount, "Should have 10 rate limited requests")
}

// TestRateLimiter_ResponseFormat tests the response format when rate limited
func TestRateLimiter_ResponseFormat(t *testing.T) {
	r := router.New(
		middleware.Config{
			AllowedOrigins: []string{"http://localhost:3000"},
			IsDevelopment:  true,
		},
		router.Handlers{
			Waitlist: &mockWaitlistHandler{},
		},
	)

	// Use up quota
	for i := 0; i < 10; i++ {
		reqBody := map[string]string{"email": "test@example.com"}
		body, _ := json.Marshal(reqBody)

		req := httptest.NewRequest(http.MethodPost, "/v1/waitlist/", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "192.168.1.1:12345"
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)
	}

	// Get rate limited response
	reqBody := map[string]string{"email": "test@example.com"}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/v1/waitlist/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "192.168.1.1:12345"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Check response format
	assert.Equal(t, http.StatusTooManyRequests, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var response struct {
		Success bool `json:"success"`
		Error   struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
		Meta struct {
			RequestID string `json:"request_id"`
			Timestamp string `json:"timestamp"`
		} `json:"meta"`
	}
	err := json.NewDecoder(w.Body).Decode(&response)
	require.NoError(t, err)

	assert.False(t, response.Success, "Response success should be false")
	assert.Equal(t, "TOO_MANY_REQUESTS", response.Error.Code, "Error code should be TOO_MANY_REQUESTS")
	assert.Contains(t, response.Error.Message, "Rate limit exceeded", "Error message should mention rate limit")
	assert.NotEmpty(t, response.Meta.Timestamp, "Response should have timestamp field")
	assert.NotEmpty(t, response.Meta.RequestID, "Response should have request ID field")
}

// BenchmarkRateLimiter benchmarks the rate limiter performance
func BenchmarkRateLimiter(b *testing.B) {
	r := router.New(
		middleware.Config{
			AllowedOrigins: []string{"http://localhost:3000"},
			IsDevelopment:  true,
		},
		router.Handlers{
			Waitlist: &mockWaitlistHandler{},
		},
	)

	reqBody := map[string]string{"email": "test@example.com"}
	bodyBytes, _ := json.Marshal(reqBody)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/v1/waitlist/", bytes.NewReader(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "192.168.1.1:12345"
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)
	}
}
