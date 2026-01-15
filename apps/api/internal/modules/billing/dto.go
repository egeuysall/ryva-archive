package billing

// DTOs (Data Transfer Objects)

// CreateCheckoutSessionRequest represents the request to create a checkout session.
type CreateCheckoutSessionRequest struct {
	OrganizationID string `json:"organization_id" validate:"required,uuid"`
	PriceID        string `json:"price_id" validate:"required"`
	SuccessURL     string `json:"success_url" validate:"required,url"`
	CancelURL      string `json:"cancel_url" validate:"required,url"`
}

// CreateCheckoutSessionResponse represents the response after creating a checkout session.
type CreateCheckoutSessionResponse struct {
	SessionID     string `json:"session_id"`
	SessionURL    string `json:"session_url"`
	ClientSecret  string `json:"client_secret"`
	InstantUpdate bool   `json:"instant_update"` // True if the subscription was updated immediately without checkout
}

// CreateBillingPortalSessionRequest represents the request to create a billing portal session.
type CreateBillingPortalSessionRequest struct {
	OrganizationID string `json:"organization_id" validate:"required,uuid"`
	ReturnURL      string `json:"return_url" validate:"required,url"`
}

// CreateBillingPortalSessionResponse represents the response after creating a billing portal session.
type CreateBillingPortalSessionResponse struct {
	SessionURL string `json:"session_url"`
}

// GetSubscriptionResponse represents the response when retrieving subscription details.
type GetSubscriptionResponse struct {
	ID                 string  `json:"id"`
	OrganizationID     string  `json:"organization_id"`
	Plan               string  `json:"plan"`
	Status             string  `json:"status"`
	CurrentPeriodStart string  `json:"current_period_start"`
	CurrentPeriodEnd   string  `json:"current_period_end"`
	CancelAtPeriodEnd  bool    `json:"cancel_at_period_end"`
	CanceledAt         *string `json:"canceled_at,omitempty"`
	TrialStart         *string `json:"trial_start,omitempty"`
	TrialEnd           *string `json:"trial_end,omitempty"`
	CreatedAt          string  `json:"created_at"`
	UpdatedAt          string  `json:"updated_at"`
}

// AddPaymentMethodRequest represents the request to add a payment method.
type AddPaymentMethodRequest struct {
	PaymentMethodID string `json:"payment_method_id" validate:"required"`
	IsDefault       bool   `json:"is_default"`
}

// AddPaymentMethodResponse represents the response after adding a payment method.
type AddPaymentMethodResponse struct {
	ID        string  `json:"id"`
	Type      string  `json:"type"`
	Last4     string  `json:"last4"`
	Brand     *string `json:"brand,omitempty"`
	ExpMonth  *int    `json:"exp_month,omitempty"`
	ExpYear   *int    `json:"exp_year,omitempty"`
	IsDefault bool    `json:"is_default"`
	CreatedAt string  `json:"created_at"`
}

// ListPaymentMethodsResponse represents the response containing a list of payment methods.
type ListPaymentMethodsResponse struct {
	PaymentMethods []PaymentMethodDTO `json:"payment_methods"`
	Total          int                `json:"total"`
}

// PaymentMethodDTO represents a payment method for data transfer.
type PaymentMethodDTO struct {
	ID        string  `json:"id"`
	Type      string  `json:"type"`
	Last4     string  `json:"last4"`
	Brand     *string `json:"brand,omitempty"`
	ExpMonth  *int    `json:"exp_month,omitempty"`
	ExpYear   *int    `json:"exp_year,omitempty"`
	IsDefault bool    `json:"is_default"`
	CreatedAt string  `json:"created_at"`
}

// CancelSubscriptionRequest represents the request to cancel a subscription.
type CancelSubscriptionRequest struct {
	CancelAtPeriodEnd bool `json:"cancel_at_period_end"`
}

// CancelSubscriptionResponse represents the response after canceling a subscription.
type CancelSubscriptionResponse struct {
	ID                string `json:"id"`
	Status            string `json:"status"`
	CancelAtPeriodEnd bool   `json:"cancel_at_period_end"`
	CurrentPeriodEnd  string `json:"current_period_end"`
}

// WebhookEvent represents a Stripe webhook event payload.
type WebhookEvent struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Data any    `json:"data"`
}

// VerifyCheckoutSessionResponse represents the response when verifying a checkout session.
type VerifyCheckoutSessionResponse struct {
	Valid          bool   `json:"valid"`
	SessionID      string `json:"session_id"`
	OrganizationID string `json:"organization_id"`
	Plan           string `json:"plan"`
	PaymentStatus  string `json:"payment_status"`
	SubscriptionID string `json:"subscription_id,omitempty"`
	CustomerEmail  string `json:"customer_email,omitempty"`
	AmountTotal    int64  `json:"amount_total"`
	Currency       string `json:"currency"`
}
