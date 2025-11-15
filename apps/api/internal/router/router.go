// Package router provides HTTP routing functionality for the API.
package router

import (
	"net/http"
	"time"

	httputil "github.com/egeuysall/ryva/internal/shared/http"
	"github.com/egeuysall/ryva/internal/shared/middleware"
	"github.com/go-chi/chi/v5"
)

// Handlers holds all HTTP handlers for the application
type Handlers struct {
	Waitlist WaitlistHandler
}

// WaitlistHandler defines the interface for waitlist HTTP operations
type WaitlistHandler interface {
	Join(w http.ResponseWriter, r *http.Request)
}

// New creates a new Chi router with middleware and registers all routes
func New(config middleware.Config, handlers Handlers) *chi.Mux {
	r := chi.NewRouter()

	// Apply all standard middleware
	middleware.Apply(r, config)

	// Health check endpoints (unversioned)
	r.Get("/", func(w http.ResponseWriter, req *http.Request) {
		httputil.Success(w, req, map[string]interface{}{
			"service": "Ryva API",
			"version": "1.0.0",
			"status":  "running",
		})
	})

	r.Get("/health", func(w http.ResponseWriter, req *http.Request) {
		httputil.Success(w, req, map[string]string{
			"status": "healthy",
		})
	})

	// Register API routes
	registerAPIRoutes(r, handlers)

	return r
}

// registerAPIRoutes registers all versioned API routes
func registerAPIRoutes(r *chi.Mux, handlers Handlers) {
	// Rate limiter: 10 requests per minute per IP
	rateLimiter := middleware.NewRateLimiter(10, time.Minute)

	// API v1 routes
	r.Route("/v1", func(r chi.Router) {
		// Waitlist endpoints (with rate limiting)
		r.Route("/waitlist", func(r chi.Router) {
			r.With(rateLimiter.Middleware).Post("/", handlers.Waitlist.Join)
		})
	})
}
