// Package router provides HTTP routing functionality for the API.
package router

import "net/http"

// Handlers holds all HTTP handlers for the application
type Handlers struct {
	Waitlist      WaitlistHandler
	Auth          AuthHandler
	Organizations OrganizationHandler
	Billing       BillingHandler
}

// AuthMiddleware holds the auth middleware configuration
type AuthMiddleware struct {
	JWTSecret   string
	SupabaseURL string
}

// WaitlistHandler defines the interface for waitlist HTTP operations
type WaitlistHandler interface {
	Join(w http.ResponseWriter, r *http.Request)
}

// AuthHandler defines the interface for auth HTTP operations
type AuthHandler interface {
	GetMe(w http.ResponseWriter, r *http.Request)
	UpdateProfile(w http.ResponseWriter, r *http.Request)
	CompleteOnboarding(w http.ResponseWriter, r *http.Request)
	GetPreferences(w http.ResponseWriter, r *http.Request)
	UpdatePreferences(w http.ResponseWriter, r *http.Request)
}

// OrganizationHandler defines the interface for organization HTTP operations
type OrganizationHandler interface {
	CreateOrganization(w http.ResponseWriter, r *http.Request)
	GetOrganization(w http.ResponseWriter, r *http.Request)
	UpdateOrganization(w http.ResponseWriter, r *http.Request)
	DeleteOrganization(w http.ResponseWriter, r *http.Request)
	ListUserOrganizations(w http.ResponseWriter, r *http.Request)
	InviteMember(w http.ResponseWriter, r *http.Request)
	ListPendingInvitations(w http.ResponseWriter, r *http.Request)
	CancelInvitation(w http.ResponseWriter, r *http.Request)
	ResendInvitation(w http.ResponseWriter, r *http.Request)
	ListUserInvitations(w http.ResponseWriter, r *http.Request)
	AcceptInvitation(w http.ResponseWriter, r *http.Request)
	DeclineInvitation(w http.ResponseWriter, r *http.Request)
}

// BillingHandler defines the interface for billing HTTP operations
type BillingHandler interface {
	CreateCheckoutSession(w http.ResponseWriter, r *http.Request)
	CreateBillingPortalSession(w http.ResponseWriter, r *http.Request)
	GetSubscriptionStatus(w http.ResponseWriter, r *http.Request)
	CancelSubscription(w http.ResponseWriter, r *http.Request)
	VerifyCheckoutSession(w http.ResponseWriter, r *http.Request)
	HandleWebhook(w http.ResponseWriter, r *http.Request)
}
