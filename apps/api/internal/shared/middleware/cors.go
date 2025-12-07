// Package middleware provides HTTP middleware components and configuration.
package middleware

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// Config holds middleware configuration
type Config struct {
	AllowedOrigins []string
	IsDevelopment  bool
}

// ApplyStandardMiddleware configures and applies all standard middleware to the router
func ApplyStandardMiddleware(r *chi.Mux, config Config) {
	// Basic middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// CORS middleware
	corsOptions := cors.Options{
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Requested-With"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}

	// In development, allow all origins. In production, use specified origins.
	if config.IsDevelopment {
		corsOptions.AllowOriginFunc = func(_ *http.Request, _ string) bool {
			return true
		}
	} else {
		corsOptions.AllowedOrigins = config.AllowedOrigins
	}

	r.Use(cors.Handler(corsOptions))
}
