// Package stripe provides a wrapper around the Stripe API client
// for managing subscriptions, payment methods, and webhook handling.
package stripe

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/stripe/stripe-go/v84"
	"github.com/stripe/stripe-go/v84/webhook"
)

// WebhookHandler handles Stripe webhook events
type WebhookHandler struct {
	client        *Client
	webhookSecret string
}

// NewWebhookHandler creates a new webhook handler
func NewWebhookHandler(client *Client) *WebhookHandler {
	return &WebhookHandler{
		client:        client,
		webhookSecret: client.config.WebhookSecret,
	}
}

// VerifyWebhook verifies and parses a Stripe webhook event
func (h *WebhookHandler) VerifyWebhook(body []byte, signature string) (*stripe.Event, error) {
	// Use ConstructEventWithOptions to ignore API version mismatch
	event, err := webhook.ConstructEventWithOptions(
		body,
		signature,
		h.webhookSecret,
		webhook.ConstructEventOptions{
			IgnoreAPIVersionMismatch: true,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to verify webhook signature: %w", err)
	}
	return &event, nil
}

// VerifyWebhookSignature is a standalone helper to verify webhook signatures
func VerifyWebhookSignature(body []byte, signature, webhookSecret string) (*stripe.Event, error) {
	// Use ConstructEventWithOptions to ignore API version mismatch
	// This is safe because we handle the event data generically
	event, err := webhook.ConstructEventWithOptions(
		body,
		signature,
		webhookSecret,
		webhook.ConstructEventOptions{
			IgnoreAPIVersionMismatch: true,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to verify webhook signature: %w", err)
	}
	return &event, nil
}

// HandleWebhook processes incoming webhook requests
func (h *WebhookHandler) HandleWebhook(w http.ResponseWriter, r *http.Request, handler EventHandler) error {
	// Read body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return fmt.Errorf("failed to read request body: %w", err)
	}

	// Verify signature
	event, err := h.VerifyWebhook(body, r.Header.Get("Stripe-Signature"))
	if err != nil {
		return err
	}

	// Process event
	ctx := r.Context()
	if err := handler.HandleEvent(ctx, event); err != nil {
		return fmt.Errorf("failed to handle event: %w", err)
	}

	// Return success
	w.WriteHeader(http.StatusOK)
	return nil
}

// EventHandler defines the interface for handling Stripe events
type EventHandler interface {
	HandleEvent(ctx context.Context, event *stripe.Event) error
}

// DefaultEventHandler provides a basic event handler with common event types
type DefaultEventHandler struct {
	OnSubscriptionCreated func(ctx context.Context, subscription *stripe.Subscription) error
	OnSubscriptionUpdated func(ctx context.Context, subscription *stripe.Subscription) error
	OnSubscriptionDeleted func(ctx context.Context, subscription *stripe.Subscription) error
	OnInvoicePaid         func(ctx context.Context, invoice *stripe.Invoice) error
	OnInvoiceFailed       func(ctx context.Context, invoice *stripe.Invoice) error
	OnPaymentMethodAdded  func(ctx context.Context, paymentMethod *stripe.PaymentMethod) error
	OnCustomerCreated     func(ctx context.Context, customer *stripe.Customer) error
	OnCustomerUpdated     func(ctx context.Context, customer *stripe.Customer) error
	OnCustomerDeleted     func(ctx context.Context, customer *stripe.Customer) error
}

// HandleEvent processes different Stripe event types
func (h *DefaultEventHandler) HandleEvent(ctx context.Context, event *stripe.Event) error {
	switch event.Type {
	case "customer.subscription.created":
		return h.handleSubscriptionCreated(ctx, event)
	case "customer.subscription.updated":
		return h.handleSubscriptionUpdated(ctx, event)
	case "customer.subscription.deleted":
		return h.handleSubscriptionDeleted(ctx, event)
	case "invoice.payment_succeeded":
		return h.handleInvoicePaid(ctx, event)
	case "invoice.payment_failed":
		return h.handleInvoiceFailed(ctx, event)
	case "payment_method.attached":
		return h.handlePaymentMethodAdded(ctx, event)
	case "customer.created":
		return h.handleCustomerCreated(ctx, event)
	case "customer.updated":
		return h.handleCustomerUpdated(ctx, event)
	case "customer.deleted":
		return h.handleCustomerDeleted(ctx, event)
	}
	return nil
}

func (h *DefaultEventHandler) handleSubscriptionCreated(ctx context.Context, event *stripe.Event) error {
	if h.OnSubscriptionCreated == nil {
		return nil
	}
	var subscription stripe.Subscription
	if err := json.Unmarshal(event.Data.Raw, &subscription); err != nil {
		return fmt.Errorf("failed to unmarshal subscription: %w", err)
	}
	return h.OnSubscriptionCreated(ctx, &subscription)
}

func (h *DefaultEventHandler) handleSubscriptionUpdated(ctx context.Context, event *stripe.Event) error {
	if h.OnSubscriptionUpdated == nil {
		return nil
	}
	var subscription stripe.Subscription
	if err := json.Unmarshal(event.Data.Raw, &subscription); err != nil {
		return fmt.Errorf("failed to unmarshal subscription: %w", err)
	}
	return h.OnSubscriptionUpdated(ctx, &subscription)
}

func (h *DefaultEventHandler) handleSubscriptionDeleted(ctx context.Context, event *stripe.Event) error {
	if h.OnSubscriptionDeleted == nil {
		return nil
	}
	var subscription stripe.Subscription
	if err := json.Unmarshal(event.Data.Raw, &subscription); err != nil {
		return fmt.Errorf("failed to unmarshal subscription: %w", err)
	}
	return h.OnSubscriptionDeleted(ctx, &subscription)
}

func (h *DefaultEventHandler) handleInvoicePaid(ctx context.Context, event *stripe.Event) error {
	if h.OnInvoicePaid == nil {
		return nil
	}
	var invoice stripe.Invoice
	if err := json.Unmarshal(event.Data.Raw, &invoice); err != nil {
		return fmt.Errorf("failed to unmarshal invoice: %w", err)
	}
	return h.OnInvoicePaid(ctx, &invoice)
}

func (h *DefaultEventHandler) handleInvoiceFailed(ctx context.Context, event *stripe.Event) error {
	if h.OnInvoiceFailed == nil {
		return nil
	}
	var invoice stripe.Invoice
	if err := json.Unmarshal(event.Data.Raw, &invoice); err != nil {
		return fmt.Errorf("failed to unmarshal invoice: %w", err)
	}
	return h.OnInvoiceFailed(ctx, &invoice)
}

func (h *DefaultEventHandler) handlePaymentMethodAdded(ctx context.Context, event *stripe.Event) error {
	if h.OnPaymentMethodAdded == nil {
		return nil
	}
	var paymentMethod stripe.PaymentMethod
	if err := json.Unmarshal(event.Data.Raw, &paymentMethod); err != nil {
		return fmt.Errorf("failed to unmarshal payment method: %w", err)
	}
	return h.OnPaymentMethodAdded(ctx, &paymentMethod)
}

func (h *DefaultEventHandler) handleCustomerCreated(ctx context.Context, event *stripe.Event) error {
	if h.OnCustomerCreated == nil {
		return nil
	}
	var customer stripe.Customer
	if err := json.Unmarshal(event.Data.Raw, &customer); err != nil {
		return fmt.Errorf("failed to unmarshal customer: %w", err)
	}
	return h.OnCustomerCreated(ctx, &customer)
}

func (h *DefaultEventHandler) handleCustomerUpdated(ctx context.Context, event *stripe.Event) error {
	if h.OnCustomerUpdated == nil {
		return nil
	}
	var customer stripe.Customer
	if err := json.Unmarshal(event.Data.Raw, &customer); err != nil {
		return fmt.Errorf("failed to unmarshal customer: %w", err)
	}
	return h.OnCustomerUpdated(ctx, &customer)
}

func (h *DefaultEventHandler) handleCustomerDeleted(ctx context.Context, event *stripe.Event) error {
	if h.OnCustomerDeleted == nil {
		return nil
	}
	var customer stripe.Customer
	if err := json.Unmarshal(event.Data.Raw, &customer); err != nil {
		return fmt.Errorf("failed to unmarshal customer: %w", err)
	}
	return h.OnCustomerDeleted(ctx, &customer)
}
