// Package stripe provides Stripe webhook handling for processing payment events.
package stripe

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	dbbilling "github.com/egeuysall/ryva/internal/db/billing"
	"github.com/egeuysall/ryva/internal/shared/logger"
	sharedstripe "github.com/egeuysall/ryva/internal/shared/stripe"
	"github.com/stripe/stripe-go/v84"
)

const (
	// MaxWebhookBodySize limits webhook body size to 64KB
	MaxWebhookBodySize = 65536
)

// EventProcessor defines the interface for processing webhook events.
type EventProcessor interface {
	ProcessCheckoutSessionCompleted(ctx context.Context, session *stripe.CheckoutSession) error
	ProcessSubscriptionCreated(ctx context.Context, subscription *stripe.Subscription) error
	ProcessSubscriptionUpdated(ctx context.Context, subscription *stripe.Subscription) error
	ProcessSubscriptionDeleted(ctx context.Context, subscription *stripe.Subscription) error
	ProcessInvoicePaymentSucceeded(ctx context.Context, invoice *stripe.Invoice) error
	ProcessInvoicePaymentFailed(ctx context.Context, invoice *stripe.Invoice) error
	ProcessEmailDeliveryFailed(ctx context.Context, emailID, recipient, errorMsg string) error
}

// Repository defines the interface for webhook event storage.
type Repository interface {
	CreateStripeEvent(ctx context.Context, params *dbbilling.CreateStripeEventParams) (*dbbilling.StripeEvent, error)
	CheckStripeEventProcessed(ctx context.Context, stripeEventID string) (bool, error)
}

// WebhookHandler handles incoming Stripe webhook requests.
type WebhookHandler struct {
	webhookSecret string
	processor     EventProcessor
	repository    Repository
}

// NewWebhookHandler creates a new webhook handler.
func NewWebhookHandler(webhookSecret string, processor EventProcessor, repository Repository) *WebhookHandler {
	return &WebhookHandler{
		webhookSecret: webhookSecret,
		processor:     processor,
		repository:    repository,
	}
}

// HandleResendWebhook processes incoming Resend webhook requests for email delivery events.
func (h *WebhookHandler) HandleResendWebhook(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Read request body
	limitedReader := io.LimitReader(r.Body, MaxWebhookBodySize)
	body, readErr := io.ReadAll(limitedReader)
	if readErr != nil {
		logger.Error(ctx, "Failed to read Resend webhook body", readErr, nil)
		h.respondError(w, http.StatusBadRequest, "failed to read request body")
		return
	}

	// Parse Resend webhook payload
	var payload struct {
		Type      string `json:"type"`
		CreatedAt string `json:"created_at"`
		Data      struct {
			EmailID string `json:"email_id"`
			To      string `json:"to"`
			Subject string `json:"subject"`
			// For bounced/complained events
			Reason string `json:"reason,omitempty"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &payload); err != nil {
		logger.Error(ctx, "Failed to parse Resend webhook payload", err, nil)
		h.respondError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	logger.Info(ctx, "Processing Resend webhook event", map[string]any{
		"event_type": payload.Type,
		"email_id":   payload.Data.EmailID,
		"recipient":  payload.Data.To,
	})

	// Handle email delivery failures
	switch payload.Type {
	case "email.bounced", "email.complained", "email.delivery_delayed":
		errorMsg := payload.Data.Reason
		if errorMsg == "" {
			errorMsg = fmt.Sprintf("Email %s", payload.Type)
		}

		if err := h.processor.ProcessEmailDeliveryFailed(ctx, payload.Data.EmailID, payload.Data.To, errorMsg); err != nil {
			logger.Error(ctx, "Failed to process email delivery failure", err, map[string]any{
				"event_type": payload.Type,
				"email_id":   payload.Data.EmailID,
				"recipient":  payload.Data.To,
			})
		}

	case "email.delivered", "email.sent", "email.opened", "email.clicked":
		// Success events - just log
		logger.Info(ctx, "Email delivery event", map[string]any{
			"event_type": payload.Type,
			"email_id":   payload.Data.EmailID,
			"recipient":  payload.Data.To,
		})

	default:
		logger.Info(ctx, "Unhandled Resend event type", map[string]any{
			"event_type": payload.Type,
		})
	}

	h.respondSuccess(w)
}

// HandleWebhook processes incoming Stripe webhook requests.
// It follows Stripe best practices:
// - Verifies webhook signature
// - Checks for duplicate events
// - Routes to appropriate handler
// - Returns 200 OK quickly (processing is synchronous but fast)
func (h *WebhookHandler) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Read request body with size limit
	limitedReader := io.LimitReader(r.Body, MaxWebhookBodySize)
	body, readErr := io.ReadAll(limitedReader)
	if readErr != nil {
		logger.Error(ctx, "Failed to read webhook body", readErr, nil)
		h.respondError(w, http.StatusBadRequest, "failed to read request body")
		return
	}

	// Verify Stripe signature
	signature := r.Header.Get("Stripe-Signature")
	if signature == "" {
		logger.Warn(ctx, "Missing Stripe signature header", nil)
		h.respondError(w, http.StatusBadRequest, "missing stripe signature")
		return
	}

	event, err := sharedstripe.VerifyWebhookSignature(body, signature, h.webhookSecret)
	if err != nil {
		logger.Error(ctx, "Invalid webhook signature", err, map[string]any{
			"error": err.Error(),
		})
		h.respondError(w, http.StatusBadRequest, "invalid signature")
		return
	}

	// Check for duplicate events
	processed, err := h.repository.CheckStripeEventProcessed(ctx, event.ID)
	if err != nil {
		logger.Error(ctx, "Failed to check event deduplication", err, map[string]any{
			"event_id":   event.ID,
			"event_type": event.Type,
		})
		// Continue processing - deduplication check failure shouldn't block webhooks
	} else if processed {
		logger.Info(ctx, "Webhook event already processed", map[string]any{
			"event_id":   event.ID,
			"event_type": event.Type,
		})
		h.respondSuccess(w)
		return
	}

	logger.Info(ctx, "Processing webhook event", map[string]any{
		"event_id":   event.ID,
		"event_type": event.Type,
	})

	// Route to appropriate event handler
	if routeErr := h.routeEvent(ctx, event); routeErr != nil {
		logger.Error(ctx, "Failed to process webhook event", routeErr, map[string]any{
			"event_id":   event.ID,
			"event_type": event.Type,
		})
		// Return 200 anyway to prevent Stripe from retrying
		// The error is logged for investigation
		h.respondSuccess(w)
		return
	}

	// Record event as processed (best effort)
	_, err = h.repository.CreateStripeEvent(ctx, &dbbilling.CreateStripeEventParams{
		StripeEventID: event.ID,
		EventType:     string(event.Type),
	})
	if err != nil {
		logger.Warn(ctx, "Failed to record webhook event", map[string]any{
			"event_id":   event.ID,
			"event_type": event.Type,
			"error":      err.Error(),
		})
		// Don't fail the webhook if we can't record it
	}

	logger.Info(ctx, "Successfully processed webhook event", map[string]any{
		"event_id":   event.ID,
		"event_type": event.Type,
	})

	h.respondSuccess(w)
}

// routeEvent routes the webhook event to the appropriate handler.
func (h *WebhookHandler) routeEvent(ctx context.Context, event *stripe.Event) error {
	switch event.Type {
	case "checkout.session.completed":
		return h.handleCheckoutSessionCompleted(ctx, event)
	case "customer.subscription.created":
		return h.handleSubscriptionCreated(ctx, event)
	case "customer.subscription.updated":
		return h.handleSubscriptionUpdated(ctx, event)
	case "customer.subscription.deleted":
		return h.handleSubscriptionDeleted(ctx, event)
	case "invoice.payment_succeeded":
		return h.handleInvoicePaymentSucceeded(ctx, event)
	case "invoice.payment_failed":
		return h.handleInvoicePaymentFailed(ctx, event)
	default:
		// Log unhandled event types but don't return error
		logger.Info(ctx, "Unhandled webhook event type", map[string]any{
			"event_type": event.Type,
			"event_id":   event.ID,
		})
		return nil
	}
}

// handleCheckoutSessionCompleted processes checkout.session.completed events.
func (h *WebhookHandler) handleCheckoutSessionCompleted(ctx context.Context, event *stripe.Event) error {
	var session stripe.CheckoutSession
	if err := json.Unmarshal(event.Data.Raw, &session); err != nil {
		return fmt.Errorf("failed to unmarshal checkout session: %w", err)
	}

	logger.Info(ctx, "Processing checkout session completed", map[string]any{
		"session_id": session.ID,
		"mode":       session.Mode,
	})

	return h.processor.ProcessCheckoutSessionCompleted(ctx, &session)
}

// handleSubscriptionCreated processes customer.subscription.created events.
func (h *WebhookHandler) handleSubscriptionCreated(ctx context.Context, event *stripe.Event) error {
	var subscription stripe.Subscription
	if err := json.Unmarshal(event.Data.Raw, &subscription); err != nil {
		return fmt.Errorf("failed to unmarshal subscription: %w", err)
	}

	logger.Info(ctx, "Processing subscription created", map[string]any{
		"subscription_id": subscription.ID,
		"customer_id":     subscription.Customer.ID,
		"status":          subscription.Status,
	})

	return h.processor.ProcessSubscriptionCreated(ctx, &subscription)
}

// handleSubscriptionUpdated processes customer.subscription.updated events.
func (h *WebhookHandler) handleSubscriptionUpdated(ctx context.Context, event *stripe.Event) error {
	var subscription stripe.Subscription
	if err := json.Unmarshal(event.Data.Raw, &subscription); err != nil {
		return fmt.Errorf("failed to unmarshal subscription: %w", err)
	}

	logger.Info(ctx, "Processing subscription updated", map[string]any{
		"subscription_id": subscription.ID,
		"customer_id":     subscription.Customer.ID,
		"status":          subscription.Status,
	})

	return h.processor.ProcessSubscriptionUpdated(ctx, &subscription)
}

// handleSubscriptionDeleted processes customer.subscription.deleted events.
func (h *WebhookHandler) handleSubscriptionDeleted(ctx context.Context, event *stripe.Event) error {
	var subscription stripe.Subscription
	if err := json.Unmarshal(event.Data.Raw, &subscription); err != nil {
		return fmt.Errorf("failed to unmarshal subscription: %w", err)
	}

	logger.Info(ctx, "Processing subscription deleted", map[string]any{
		"subscription_id": subscription.ID,
		"customer_id":     subscription.Customer.ID,
	})

	return h.processor.ProcessSubscriptionDeleted(ctx, &subscription)
}

// handleInvoicePaymentSucceeded processes invoice.payment_succeeded events.
func (h *WebhookHandler) handleInvoicePaymentSucceeded(ctx context.Context, event *stripe.Event) error {
	var invoice stripe.Invoice
	if err := json.Unmarshal(event.Data.Raw, &invoice); err != nil {
		return fmt.Errorf("failed to unmarshal invoice: %w", err)
	}

	logger.Info(ctx, "Processing invoice payment succeeded", map[string]any{
		"invoice_id":  invoice.ID,
		"customer_id": invoice.Customer.ID,
		"amount":      invoice.AmountPaid,
	})

	return h.processor.ProcessInvoicePaymentSucceeded(ctx, &invoice)
}

// handleInvoicePaymentFailed processes invoice.payment_failed events.
func (h *WebhookHandler) handleInvoicePaymentFailed(ctx context.Context, event *stripe.Event) error {
	var invoice stripe.Invoice
	if err := json.Unmarshal(event.Data.Raw, &invoice); err != nil {
		return fmt.Errorf("failed to unmarshal invoice: %w", err)
	}

	logger.Error(ctx, "Processing invoice payment failed", nil, map[string]any{
		"invoice_id":  invoice.ID,
		"customer_id": invoice.Customer.ID,
		"amount_due":  invoice.AmountDue,
	})

	return h.processor.ProcessInvoicePaymentFailed(ctx, &invoice)
}

// respondSuccess sends a 200 OK response.
func (h *WebhookHandler) respondSuccess(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(`{"status":"success"}`)); err != nil {
		// Log error but can't do much at this point
		return
	}
}

// respondError sends an error response.
//
//nolint:unparam // statusCode parameter kept for future flexibility
func (h *WebhookHandler) respondError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	response := fmt.Sprintf(`{"error":%q}`, message)
	if _, err := w.Write([]byte(response)); err != nil {
		// Log error but can't do much at this point
		return
	}
}
