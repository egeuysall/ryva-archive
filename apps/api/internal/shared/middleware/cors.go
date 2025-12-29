// Package middleware provides HTTP middleware components and configuration.
package middleware

import (
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Config holds middleware configuration
type Config struct {
	IsDevelopment bool
}

// ApplyStandardMiddleware configures and applies all standard middleware to the router
func ApplyStandardMiddleware(r *chi.Mux, _ Config) {
	// Basic middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// Note: CORS is handled by Caddy at the edge level
	// This prevents duplicate CORS headers and centralizes configuration
}
