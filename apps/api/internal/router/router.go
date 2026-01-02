// Package router provides HTTP routing functionality for the API.
package router

import (
	"net/http"

	httputil "github.com/egeuysall/ryva/internal/shared/httputil"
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
		httputil.Success(w, req, map[string]any{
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

// getAuthMiddleware returns the configured auth middleware
func getAuthMiddleware(authConfig AuthMiddleware) func(http.Handler) http.Handler {
	return middleware.RequireAuth(middleware.AuthConfig{
		JWTSecret:   authConfig.JWTSecret,
		SupabaseURL: authConfig.SupabaseURL,
		RequireAuth: true,
	})
}

// registerAPIRoutes registers all versioned API routes
func registerAPIRoutes(r *chi.Mux, authConfig AuthMiddleware, handlers Handlers) {
	authMiddleware := getAuthMiddleware(authConfig)

	// API v1 routes
	r.Route("/v1", func(r chi.Router) {
		// Waitlist endpoints (public)
		r.Route("/waitlist", func(r chi.Router) {
			r.Post("/", handlers.Waitlist.Join)
		})

		// Auth endpoints (protected - requires JWT)
		if handlers.Auth != nil {
			r.Route("/auth", func(r chi.Router) {
				r.Use(authMiddleware)

				r.Get("/me", handlers.Auth.GetMe)
				r.Patch("/profile", handlers.Auth.UpdateProfile)
				r.Post("/onboarding/complete", handlers.Auth.CompleteOnboarding)
				r.Get("/preferences", handlers.Auth.GetPreferences)
				r.Put("/preferences", handlers.Auth.UpdatePreferences)
			})
		}

		// Organization endpoints (protected - requires JWT)
		if handlers.Organizations != nil {
			r.Route("/organizations", func(r chi.Router) {
				r.Use(authMiddleware)

				r.Post("/", handlers.Organizations.CreateOrganization)
				r.Get("/", handlers.Organizations.ListUserOrganizations)
				r.Get("/{id}", handlers.Organizations.GetOrganization)
				r.Patch("/{id}", handlers.Organizations.UpdateOrganization)
				r.Delete("/{id}", handlers.Organizations.DeleteOrganization)

				// Invitation endpoints
				r.Get("/{id}/invitations", handlers.Organizations.ListPendingInvitations)
				r.Post("/{id}/invitations", handlers.Organizations.InviteMember)
				r.Delete("/{id}/invitations/{invitationId}", handlers.Organizations.CancelInvitation)
				r.Post("/{id}/invitations/{invitationId}/resend", handlers.Organizations.ResendInvitation)
			})
		}

		// User invitations endpoints (protected - requires JWT)
		if handlers.Organizations != nil {
			r.Route("/invitations", func(r chi.Router) {
				r.Use(authMiddleware)

				r.Get("/", handlers.Organizations.ListUserInvitations)
				r.Post("/{id}/accept", handlers.Organizations.AcceptInvitation)
				r.Post("/{id}/decline", handlers.Organizations.DeclineInvitation)
			})
		}

		// Billing endpoints
		if handlers.Billing != nil {
			r.Route("/billing", func(r chi.Router) {
				// Protected billing endpoints (require JWT)
				r.Group(func(r chi.Router) {
					r.Use(authMiddleware)

					r.Post("/checkout", handlers.Billing.CreateCheckoutSession)
					r.Post("/portal", handlers.Billing.CreateBillingPortalSession)
					r.Get("/organizations/{id}/subscription", handlers.Billing.GetSubscriptionStatus)
					r.Post("/organizations/{id}/subscription/cancel", handlers.Billing.CancelSubscription)
					r.Get("/session/{session_id}", handlers.Billing.VerifyCheckoutSession)
				})

				// Public webhook endpoint (no auth - verified by Stripe signature)
				r.Post("/webhooks/stripe", handlers.Billing.HandleWebhook)
			})
		}
	})
}
