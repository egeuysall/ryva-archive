// Package stripe provides a wrapper around the Stripe API client
// for managing subscriptions, payment methods, and webhook handling.
package stripe

import (
	"context"

	"github.com/stripe/stripe-go/v84"
)

// Client wraps the Stripe API client
type Client struct {
	client *stripe.Client
	config Config
}

// Config holds Stripe configuration
type Config struct {
	SecretKey       string
	WebhookSecret   string
	PersonalPriceID string
	TeamPriceID     string
	SuccessURL      string
	CancelURL       string
}

// NewClient creates a new Stripe client using v84 best practices
func NewClient(config *Config) *Client {
	stripeClient := stripe.NewClient(config.SecretKey)

	return &Client{
		client: stripeClient,
		config: *config,
	}
}

// Client returns the underlying Stripe client for direct API access
func (c *Client) Client() *stripe.Client {
	return c.client
}

// Config returns the client configuration
func (c *Client) Config() Config {
	return c.config
}

// CreateCheckoutSession creates a Stripe Checkout session for subscription
func (c *Client) CreateCheckoutSession(ctx context.Context, params *stripe.CheckoutSessionCreateParams) (*stripe.CheckoutSession, error) {
	return c.client.V1CheckoutSessions.Create(ctx, params)
}

// GetCheckoutSession retrieves a Stripe Checkout session by ID
func (c *Client) GetCheckoutSession(ctx context.Context, sessionID string) (*stripe.CheckoutSession, error) {
	return c.client.V1CheckoutSessions.Retrieve(ctx, sessionID, nil)
}

// CreateCustomer creates a new Stripe customer
func (c *Client) CreateCustomer(ctx context.Context, params *stripe.CustomerCreateParams) (*stripe.Customer, error) {
	return c.client.V1Customers.Create(ctx, params)
}

// GetCustomer retrieves a Stripe customer by ID
func (c *Client) GetCustomer(ctx context.Context, customerID string, params *stripe.CustomerRetrieveParams) (*stripe.Customer, error) {
	return c.client.V1Customers.Retrieve(ctx, customerID, params)
}

// CreateSubscription creates a new subscription
func (c *Client) CreateSubscription(ctx context.Context, params *stripe.SubscriptionCreateParams) (*stripe.Subscription, error) {
	return c.client.V1Subscriptions.Create(ctx, params)
}

// GetSubscription retrieves a subscription by ID
func (c *Client) GetSubscription(ctx context.Context, subscriptionID string, params *stripe.SubscriptionRetrieveParams) (*stripe.Subscription, error) {
	return c.client.V1Subscriptions.Retrieve(ctx, subscriptionID, params)
}

// UpdateSubscription updates an existing subscription
func (c *Client) UpdateSubscription(ctx context.Context, subscriptionID string, params *stripe.SubscriptionUpdateParams) (*stripe.Subscription, error) {
	return c.client.V1Subscriptions.Update(ctx, subscriptionID, params)
}

// CancelSubscription cancels a subscription
func (c *Client) CancelSubscription(ctx context.Context, subscriptionID string, params *stripe.SubscriptionCancelParams) (*stripe.Subscription, error) {
	return c.client.V1Subscriptions.Cancel(ctx, subscriptionID, params)
}

// CreateBillingPortalSession creates a customer portal session
func (c *Client) CreateBillingPortalSession(ctx context.Context, params *stripe.BillingPortalSessionCreateParams) (*stripe.BillingPortalSession, error) {
	return c.client.V1BillingPortalSessions.Create(ctx, params)
}

// AttachPaymentMethod attaches a payment method to a customer
func (c *Client) AttachPaymentMethod(ctx context.Context, paymentMethodID string, params *stripe.PaymentMethodAttachParams) (*stripe.PaymentMethod, error) {
	return c.client.V1PaymentMethods.Attach(ctx, paymentMethodID, params)
}

// DetachPaymentMethod detaches a payment method from a customer
func (c *Client) DetachPaymentMethod(ctx context.Context, paymentMethodID string, params *stripe.PaymentMethodDetachParams) (*stripe.PaymentMethod, error) {
	return c.client.V1PaymentMethods.Detach(ctx, paymentMethodID, params)
}

// GetPaymentMethod retrieves a payment method by ID
func (c *Client) GetPaymentMethod(ctx context.Context, paymentMethodID string, params *stripe.PaymentMethodRetrieveParams) (*stripe.PaymentMethod, error) {
	return c.client.V1PaymentMethods.Retrieve(ctx, paymentMethodID, params)
}

// ListPaymentMethods lists payment methods for a customer using v84 range-based iteration
// Returns an iterator that can be used with range: for pm, err := range client.ListPaymentMethods(ctx, params) { ... }
func (c *Client) ListPaymentMethods(ctx context.Context, params *stripe.PaymentMethodListParams) stripe.Seq2[*stripe.PaymentMethod, error] {
	return c.client.V1PaymentMethods.List(ctx, params)
}

// GetPrice retrieves a Stripe price by ID
func (c *Client) GetPrice(ctx context.Context, priceID string, params *stripe.PriceRetrieveParams) (*stripe.Price, error) {
	return c.client.V1Prices.Retrieve(ctx, priceID, params)
}

// CreateSubscriptionSchedule creates a subscription schedule
func (c *Client) CreateSubscriptionSchedule(ctx context.Context, params *stripe.SubscriptionScheduleCreateParams) (*stripe.SubscriptionSchedule, error) {
	return c.client.V1SubscriptionSchedules.Create(ctx, params)
}

// UpdateSubscriptionSchedule updates a subscription schedule
func (c *Client) UpdateSubscriptionSchedule(ctx context.Context, scheduleID string, params *stripe.SubscriptionScheduleUpdateParams) (*stripe.SubscriptionSchedule, error) {
	return c.client.V1SubscriptionSchedules.Update(ctx, scheduleID, params)
}
