package billing

import (
	"time"

	"github.com/google/uuid"
)

// Subscription represents a billing subscription entity.
type Subscription struct {
	ID                   uuid.UUID
	OrganizationID       uuid.UUID
	StripeSubscriptionID string
	StripeCustomerID     string
	Plan                 string
	Status               string
	CurrentPeriodStart   time.Time
	CurrentPeriodEnd     time.Time
	CancelAtPeriodEnd    bool
	CanceledAt           *time.Time
	TrialStart           *time.Time
	TrialEnd             *time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// PaymentMethod represents a stored payment method.
type PaymentMethod struct {
	ID                    uuid.UUID
	UserID                uuid.UUID
	StripePaymentMethodID string
	Type                  string
	Last4                 string
	Brand                 *string
	ExpMonth              *int
	ExpYear               *int
	IsDefault             bool
	CreatedAt             time.Time
}

// StripeEvent represents a processed Stripe webhook event for deduplication.
type StripeEvent struct {
	ID            uuid.UUID
	StripeEventID string
	EventType     string
	ProcessedAt   time.Time
	CreatedAt     time.Time
}
