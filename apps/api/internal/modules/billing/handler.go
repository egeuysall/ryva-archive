// Package billing provides HTTP handlers for billing and subscription management endpoints.
package billing

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	dbbilling "github.com/egeuysall/ryva/internal/db/billing"
	appcontext "github.com/egeuysall/ryva/internal/shared/appcontext"
	"github.com/egeuysall/ryva/internal/shared/apperrors"
	httputil "github.com/egeuysall/ryva/internal/shared/httputil"
	"github.com/egeuysall/ryva/internal/shared/logger"
	sharedstripe "github.com/egeuysall/ryva/internal/shared/stripe"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stripe/stripe-go/v84"
)

// Handler handles HTTP requests for billing operations.
type Handler struct {
	service       *Service
	webhookSecret string
}

// NewHandler creates a new billing handler.
func NewHandler(service *Service, webhookSecret string) *Handler {
	return &Handler{
		service:       service,
		webhookSecret: webhookSecret,
	}
}

// CreateCheckoutSession handles POST /api/v1/billing/checkout
func (h *Handler) CreateCheckoutSession(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := appcontext.GetUserID(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, err)
		return
	}

	var req CreateCheckoutSessionRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		logger.Warn(ctx, "Invalid request body", map[string]any{
			"error":   decodeErr.Error(),
			"user_id": userID.String(),
		})
		httputil.BadRequest(w, r, "Invalid request body")
		return
	}

	// Check for idempotency key
	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey != "" {
		logger.Info(ctx, "Processing checkout with idempotency key", map[string]any{
			"user_id":         userID.String(),
			"idempotency_key": idempotencyKey,
		})
		// Store idempotency key in context or implement caching mechanism
		// For now, we'll just log it
	}

	logger.Info(ctx, "Create checkout session request", map[string]any{
		"user_id":         userID.String(),
		"organization_id": req.OrganizationID,
		"price_id":        req.PriceID,
	})

	resp, err := h.service.CreateCheckoutSession(ctx, userID, req)
	if err != nil {
		logError(ctx, "Failed to create checkout session", err, map[string]any{
			"user_id":         userID.String(),
			"organization_id": req.OrganizationID,
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	logger.Info(ctx, "Successfully created checkout session", map[string]any{
		"user_id":    userID.String(),
		"session_id": resp.SessionID,
	})

	// Set idempotency key in response if provided
	if idempotencyKey != "" {
		w.Header().Set("Idempotency-Key", idempotencyKey)
	}

	httputil.Created(w, r, resp)
}

// CreateBillingPortalSession handles POST /api/v1/billing/portal
func (h *Handler) CreateBillingPortalSession(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := appcontext.GetUserID(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, err)
		return
	}

	var req CreateBillingPortalSessionRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		logger.Warn(ctx, "Invalid request body", map[string]any{
			"error":   decodeErr.Error(),
			"user_id": userID.String(),
		})
		httputil.BadRequest(w, r, "Invalid request body")
		return
	}

	logger.Info(ctx, "Create billing portal session request", map[string]any{
		"user_id":         userID.String(),
		"organization_id": req.OrganizationID,
	})

	resp, err := h.service.CreateBillingPortalSession(ctx, userID, req)
	if err != nil {
		logError(ctx, "Failed to create billing portal session", err, map[string]any{
			"user_id":         userID.String(),
			"organization_id": req.OrganizationID,
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	logger.Info(ctx, "Successfully created billing portal session", map[string]any{
		"user_id": userID.String(),
	})

	httputil.OK(w, r, resp)
}

// GetSubscriptionStatus handles GET /api/v1/billing/organizations/:id/subscription
func (h *Handler) GetSubscriptionStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := appcontext.GetUserID(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, err)
		return
	}

	orgIDStr := chi.URLParam(r, "id")
	orgID, err := uuid.Parse(orgIDStr)
	if err != nil {
		httputil.BadRequest(w, r, "Invalid organization ID")
		return
	}

	logger.Info(ctx, "Get subscription status request", map[string]any{
		"user_id":         userID.String(),
		"organization_id": orgID.String(),
	})

	resp, err := h.service.GetSubscription(ctx, userID, orgID)
	if err != nil {
		logError(ctx, "Failed to get subscription", err, map[string]any{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	logger.Info(ctx, "Successfully retrieved subscription", map[string]any{
		"user_id":         userID.String(),
		"organization_id": orgID.String(),
	})

	httputil.OK(w, r, resp)
}

// CancelSubscription handles POST /api/v1/billing/organizations/:id/subscription/cancel
func (h *Handler) CancelSubscription(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := appcontext.GetUserID(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, err)
		return
	}

	orgIDStr := chi.URLParam(r, "id")
	orgID, err := uuid.Parse(orgIDStr)
	if err != nil {
		httputil.BadRequest(w, r, "Invalid organization ID")
		return
	}

	var req CancelSubscriptionRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		logger.Warn(ctx, "Invalid request body", map[string]any{
			"error":           decodeErr.Error(),
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
		})
		httputil.BadRequest(w, r, "Invalid request body")
		return
	}

	logger.Info(ctx, "Cancel subscription request", map[string]any{
		"user_id":              userID.String(),
		"organization_id":      orgID.String(),
		"cancel_at_period_end": req.CancelAtPeriodEnd,
	})

	resp, err := h.service.CancelSubscription(ctx, userID, orgID, req)
	if err != nil {
		logError(ctx, "Failed to cancel subscription", err, map[string]any{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	logger.Info(ctx, "Successfully canceled subscription", map[string]any{
		"user_id":         userID.String(),
		"organization_id": orgID.String(),
	})

	httputil.OK(w, r, resp)
}

// VerifyCheckoutSession handles GET /api/v1/billing/session/:session_id
func (h *Handler) VerifyCheckoutSession(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := appcontext.GetUserID(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, err)
		return
	}

	sessionID := chi.URLParam(r, "session_id")
	if sessionID == "" {
		httputil.BadRequest(w, r, "Missing session_id parameter")
		return
	}

	logger.Info(ctx, "Verify checkout session request", map[string]any{
		"user_id":    userID.String(),
		"session_id": sessionID,
	})

	resp, err := h.service.VerifyCheckoutSession(ctx, userID, sessionID)
	if err != nil {
		logError(ctx, "Failed to verify checkout session", err, map[string]any{
			"user_id":    userID.String(),
			"session_id": sessionID,
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	logger.Info(ctx, "Successfully verified checkout session", map[string]any{
		"user_id":    userID.String(),
		"session_id": sessionID,
		"valid":      resp.Valid,
	})

	httputil.OK(w, r, resp)
}

// HandleWebhook handles POST /api/v1/webhooks/stripe
func (h *Handler) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Read raw body for signature verification
	body, err := io.ReadAll(r.Body)
	if err != nil {
		logger.Error(ctx, "Failed to read webhook body", err, nil)
		httputil.BadRequest(w, r, "Failed to read request body")
		return
	}

	// Verify webhook signature
	signature := r.Header.Get("Stripe-Signature")
	if signature == "" {
		logger.Warn(ctx, "Missing Stripe signature header", nil)
		httputil.BadRequest(w, r, "Missing Stripe signature")
		return
	}

	// Construct and verify event
	event, err := sharedstripe.VerifyWebhookSignature(body, signature, h.webhookSecret)
	if err != nil {
		logger.Error(ctx, "Failed to verify webhook signature", err, map[string]any{
			"signature": signature,
		})
		httputil.BadRequest(w, r, "Invalid webhook signature")
		return
	}

	// Check for event deduplication
	processed, err := h.service.repo.CheckStripeEventProcessed(ctx, event.ID)
	if err != nil {
		logger.Error(ctx, "Failed to check event deduplication", err, map[string]any{
			"event_id": event.ID,
		})
		// Continue processing - deduplication check failure shouldn't block webhooks
	} else if processed {
		logger.Info(ctx, "Webhook event already processed", map[string]any{
			"event_id":   event.ID,
			"event_type": event.Type,
		})
		httputil.OK(w, r, map[string]string{"status": "already_processed"})
		return
	}

	logger.Info(ctx, "Processing webhook event", map[string]any{
		"event_id":   event.ID,
		"event_type": event.Type,
	})

	// Process event based on type
	if processErr := h.processWebhookEvent(ctx, event); processErr != nil {
		logger.Error(ctx, "Failed to process webhook event", processErr, map[string]any{
			"event_id":   event.ID,
			"event_type": event.Type,
		})
		httputil.InternalServerError(w, r, "Failed to process webhook")
		return
	}

	// Record event as processed (best effort)
	_, recordErr := h.service.repo.CreateStripeEvent(ctx, &dbbilling.CreateStripeEventParams{
		StripeEventID: event.ID,
		EventType:     string(event.Type),
	})
	if recordErr != nil {
		logger.Warn(ctx, "Failed to record webhook event", map[string]any{
			"event_id":   event.ID,
			"event_type": event.Type,
			"error":      recordErr.Error(),
		})
		// Don't fail the webhook if we can't record it
	}

	logger.Info(ctx, "Successfully processed webhook event", map[string]any{
		"event_id":   event.ID,
		"event_type": event.Type,
	})

	httputil.OK(w, r, map[string]string{"status": "success"})
}

// processWebhookEvent processes different types of Stripe webhook events.
func (h *Handler) processWebhookEvent(ctx context.Context, event *stripe.Event) error {
	switch event.Type {
	case "checkout.session.completed":
		var session stripe.CheckoutSession
		if err := json.Unmarshal(event.Data.Raw, &session); err != nil {
			return apperrors.Internal("Failed to parse checkout session data")
		}
		return h.service.HandleCheckoutSessionCompleted(ctx, &session)

	case "customer.subscription.created":
		var subscription stripe.Subscription
		if err := json.Unmarshal(event.Data.Raw, &subscription); err != nil {
			return apperrors.Internal("Failed to parse subscription data")
		}
		return h.service.HandleSubscriptionCreated(ctx, &subscription)

	case "customer.subscription.updated":
		var subscription stripe.Subscription
		if err := json.Unmarshal(event.Data.Raw, &subscription); err != nil {
			return apperrors.Internal("Failed to parse subscription data")
		}
		return h.service.HandleSubscriptionUpdated(ctx, &subscription)

	case "customer.subscription.deleted":
		var subscription stripe.Subscription
		if err := json.Unmarshal(event.Data.Raw, &subscription); err != nil {
			return apperrors.Internal("Failed to parse subscription data")
		}
		return h.service.HandleSubscriptionDeleted(ctx, &subscription)

	case "invoice.payment_succeeded":
		logger.Info(ctx, "Received invoice payment succeeded", map[string]any{
			"event_type": event.Type,
		})
		return nil

	case "invoice.payment_failed":
		var invoice stripe.Invoice
		if err := json.Unmarshal(event.Data.Raw, &invoice); err != nil {
			return apperrors.Internal("Failed to parse invoice data")
		}
		return h.service.HandleInvoicePaymentFailed(ctx, &invoice)

	default:
		// Log unhandled event types but don't fail
		logger.Info(ctx, "Unhandled webhook event type", map[string]any{
			"event_type": event.Type,
		})
		return nil
	}
}

// Helper functions

func logError(ctx context.Context, message string, err error, fields map[string]any) {
	if appErr, ok := apperrors.AsAppError(err); ok {
		if appErr.StatusCode >= 500 {
			logger.Error(ctx, message, err, fields)
		} else {
			logger.Warn(ctx, message, fields)
		}
	} else {
		logger.Error(ctx, message, err, fields)
	}
}
