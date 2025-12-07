// Package router provides HTTP routing functionality for the API.
package router

import (
	"net/http"

	httputil "github.com/egeuysall/ryva/internal/shared/http"
	"github.com/egeuysall/ryva/internal/shared/middleware"
	"github.com/go-chi/chi/v5"
)

// New creates a new Chi router with middleware and registers all routes
func New(config middleware.Config, authConfig AuthMiddleware, handlers Handlers) *chi.Mux {
	r := chi.NewRouter()

	// Apply all standard middleware
	middleware.ApplyStandardMiddleware(r, config)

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
	registerAPIRoutes(r, authConfig, handlers)

	return r
}

// registerAPIRoutes registers all versioned API routes
func registerAPIRoutes(r *chi.Mux, authConfig AuthMiddleware, handlers Handlers) {
	// API v1 routes
	r.Route("/v1", func(r chi.Router) {
		// Waitlist endpoints (public)
		r.Route("/waitlist", func(r chi.Router) {
			r.Post("/", handlers.Waitlist.Join)
		})

		// Auth endpoints (protected - requires JWT)
		if handlers.Auth != nil {
			r.Route("/auth", func(r chi.Router) {
				// Apply auth middleware to all auth routes
				r.Use(middleware.RequireAuth(middleware.AuthConfig{
					JWTSecret:   authConfig.JWTSecret,
					SupabaseURL: authConfig.SupabaseURL,
					RequireAuth: true,
				}))

				r.Get("/me", handlers.Auth.GetMe)
				r.Patch("/profile", handlers.Auth.UpdateProfile)
				r.Post("/onboarding/complete", handlers.Auth.CompleteOnboarding)
				r.Get("/preferences", handlers.Auth.GetPreferences)
				r.Put("/preferences", handlers.Auth.UpdatePreferences)
			})
		}
	})
}
