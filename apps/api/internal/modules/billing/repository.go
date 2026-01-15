// Package billing provides repository layer for billing operations,
// wrapping SQLC-generated database queries for subscriptions, payment methods, and events.
package billing

import (
	"context"

	dbbilling "github.com/egeuysall/ryva/internal/db/billing"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// Repository defines the interface for billing data access.
type Repository interface {
	// Subscription operations
	CreateSubscription(ctx context.Context, params *dbbilling.CreateSubscriptionParams) (*dbbilling.Subscription, error)
	GetSubscriptionByID(ctx context.Context, id uuid.UUID) (*dbbilling.Subscription, error)
	GetSubscriptionByOrganizationID(ctx context.Context, orgID uuid.UUID) (*dbbilling.Subscription, error)
	GetSubscriptionByStripeID(ctx context.Context, stripeID string) (*dbbilling.Subscription, error)
	UpdateSubscriptionStatus(ctx context.Context, params dbbilling.UpdateSubscriptionStatusParams) (*dbbilling.Subscription, error)
	UpdateSubscriptionPeriod(ctx context.Context, params *dbbilling.UpdateSubscriptionPeriodParams) (*dbbilling.Subscription, error)
	UpdateSubscriptionPlan(ctx context.Context, params *dbbilling.UpdateSubscriptionPlanParams) (*dbbilling.Subscription, error)
	CancelSubscription(ctx context.Context, stripeSubscriptionID string) (*dbbilling.Subscription, error)
	ListActiveSubscriptions(ctx context.Context) ([]dbbilling.Subscription, error)

	// Payment method operations
	CreatePaymentMethod(ctx context.Context, params *dbbilling.CreatePaymentMethodParams) (*dbbilling.PaymentMethod, error)
	GetPaymentMethodByID(ctx context.Context, id uuid.UUID) (*dbbilling.PaymentMethod, error)
	GetUserPaymentMethods(ctx context.Context, userID uuid.UUID) ([]dbbilling.PaymentMethod, error)
	GetDefaultPaymentMethod(ctx context.Context, userID uuid.UUID) (*dbbilling.PaymentMethod, error)
	SetDefaultPaymentMethod(ctx context.Context, id uuid.UUID) (*dbbilling.PaymentMethod, error)
	DeletePaymentMethod(ctx context.Context, id uuid.UUID) error

	// Stripe event deduplication
	CreateStripeEvent(ctx context.Context, params *dbbilling.CreateStripeEventParams) (*dbbilling.StripeEvent, error)
	CheckStripeEventProcessed(ctx context.Context, stripeEventID string) (bool, error)
}

// PgRepository implements Repository using PostgreSQL.
type PgRepository struct {
	queries *dbbilling.Queries
}

// NewRepository creates a new billing repository.
func NewRepository(queries *dbbilling.Queries) Repository {
	return &PgRepository{
		queries: queries,
	}
}

// Subscription operations

// CreateSubscription creates a new subscription in the database.
func (r *PgRepository) CreateSubscription(ctx context.Context, params *dbbilling.CreateSubscriptionParams) (*dbbilling.Subscription, error) {
	sub, err := r.queries.CreateSubscription(ctx, *params)
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

// GetSubscriptionByID retrieves a subscription by its ID.
func (r *PgRepository) GetSubscriptionByID(ctx context.Context, id uuid.UUID) (*dbbilling.Subscription, error) {
	sub, err := r.queries.GetSubscriptionByID(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

// GetSubscriptionByOrganizationID retrieves the subscription for an organization.
func (r *PgRepository) GetSubscriptionByOrganizationID(ctx context.Context, orgID uuid.UUID) (*dbbilling.Subscription, error) {
	sub, err := r.queries.GetSubscriptionByOrganizationID(ctx, pgtype.UUID{Bytes: orgID, Valid: true})
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

// GetSubscriptionByStripeID retrieves a subscription by its Stripe ID.
func (r *PgRepository) GetSubscriptionByStripeID(ctx context.Context, stripeID string) (*dbbilling.Subscription, error) {
	sub, err := r.queries.GetSubscriptionByStripeID(ctx, stripeID)
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

// UpdateSubscriptionStatus updates the status of a subscription.
func (r *PgRepository) UpdateSubscriptionStatus(ctx context.Context, params dbbilling.UpdateSubscriptionStatusParams) (*dbbilling.Subscription, error) {
	sub, err := r.queries.UpdateSubscriptionStatus(ctx, params)
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

// UpdateSubscriptionPeriod updates the billing period of a subscription.
func (r *PgRepository) UpdateSubscriptionPeriod(ctx context.Context, params *dbbilling.UpdateSubscriptionPeriodParams) (*dbbilling.Subscription, error) {
	sub, err := r.queries.UpdateSubscriptionPeriod(ctx, *params)
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

// UpdateSubscriptionPlan updates the plan of a subscription.
func (r *PgRepository) UpdateSubscriptionPlan(ctx context.Context, params *dbbilling.UpdateSubscriptionPlanParams) (*dbbilling.Subscription, error) {
	sub, err := r.queries.UpdateSubscriptionPlan(ctx, *params)
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

// CancelSubscription marks a subscription for cancellation at period end.
func (r *PgRepository) CancelSubscription(ctx context.Context, stripeSubscriptionID string) (*dbbilling.Subscription, error) {
	sub, err := r.queries.CancelSubscription(ctx, stripeSubscriptionID)
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

// ListActiveSubscriptions retrieves all active or trialing subscriptions.
func (r *PgRepository) ListActiveSubscriptions(ctx context.Context) ([]dbbilling.Subscription, error) {
	return r.queries.ListActiveSubscriptions(ctx)
}

// Payment method operations

// CreatePaymentMethod creates a new payment method in the database.
func (r *PgRepository) CreatePaymentMethod(ctx context.Context, params *dbbilling.CreatePaymentMethodParams) (*dbbilling.PaymentMethod, error) {
	pm, err := r.queries.CreatePaymentMethod(ctx, *params)
	if err != nil {
		return nil, err
	}
	return &pm, nil
}

// GetPaymentMethodByID retrieves a payment method by its ID.
func (r *PgRepository) GetPaymentMethodByID(ctx context.Context, id uuid.UUID) (*dbbilling.PaymentMethod, error) {
	pm, err := r.queries.GetPaymentMethodByID(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		return nil, err
	}
	return &pm, nil
}

// GetUserPaymentMethods retrieves all payment methods for a user.
func (r *PgRepository) GetUserPaymentMethods(ctx context.Context, userID uuid.UUID) ([]dbbilling.PaymentMethod, error) {
	return r.queries.GetUserPaymentMethods(ctx, pgtype.UUID{Bytes: userID, Valid: true})
}

// GetDefaultPaymentMethod retrieves the default payment method for a user.
func (r *PgRepository) GetDefaultPaymentMethod(ctx context.Context, userID uuid.UUID) (*dbbilling.PaymentMethod, error) {
	pm, err := r.queries.GetDefaultPaymentMethod(ctx, pgtype.UUID{Bytes: userID, Valid: true})
	if err != nil {
		return nil, err
	}
	return &pm, nil
}

// SetDefaultPaymentMethod sets a payment method as the default for a user.
func (r *PgRepository) SetDefaultPaymentMethod(ctx context.Context, id uuid.UUID) (*dbbilling.PaymentMethod, error) {
	pm, err := r.queries.SetDefaultPaymentMethod(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		return nil, err
	}
	return &pm, nil
}

// DeletePaymentMethod removes a payment method from the database.
func (r *PgRepository) DeletePaymentMethod(ctx context.Context, id uuid.UUID) error {
	return r.queries.DeletePaymentMethod(ctx, pgtype.UUID{Bytes: id, Valid: true})
}

// Stripe event deduplication

// CreateStripeEvent records a Stripe webhook event for deduplication.
func (r *PgRepository) CreateStripeEvent(ctx context.Context, params *dbbilling.CreateStripeEventParams) (*dbbilling.StripeEvent, error) {
	event, err := r.queries.CreateStripeEvent(ctx, *params)
	if err != nil {
		return nil, err
	}
	return &event, nil
}

// CheckStripeEventProcessed checks if a Stripe event has already been processed.
func (r *PgRepository) CheckStripeEventProcessed(ctx context.Context, stripeEventID string) (bool, error) {
	return r.queries.CheckStripeEventProcessed(ctx, stripeEventID)
}
