// Package stripe provides event processing for Stripe webhook events.
package stripe

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	dbauth "github.com/egeuysall/ryva/internal/db/auth"
	dbbilling "github.com/egeuysall/ryva/internal/db/billing"
	dborgs "github.com/egeuysall/ryva/internal/db/organizations"
	"github.com/egeuysall/ryva/internal/shared/email"
	"github.com/egeuysall/ryva/internal/shared/logger"
	"github.com/egeuysall/ryva/internal/shared/stringutil"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stripe/stripe-go/v84"
)

// BillingRepository defines billing-specific database operations.
type BillingRepository interface {
	CreateSubscription(ctx context.Context, params *dbbilling.CreateSubscriptionParams) (*dbbilling.Subscription, error)
	GetSubscriptionByStripeID(ctx context.Context, stripeID string) (*dbbilling.Subscription, error)
	UpdateSubscriptionStatus(ctx context.Context, params dbbilling.UpdateSubscriptionStatusParams) (*dbbilling.Subscription, error)
	UpdateSubscriptionPeriod(ctx context.Context, params *dbbilling.UpdateSubscriptionPeriodParams) (*dbbilling.Subscription, error)
	CancelSubscription(ctx context.Context, stripeSubscriptionID string) (*dbbilling.Subscription, error)
}

// OrganizationRepository defines organization-specific database operations.
type OrganizationRepository interface {
	GetOrganizationByID(ctx context.Context, id uuid.UUID) (*dborgs.Organization, error)
	UpdateOrganizationPlan(ctx context.Context, params dborgs.UpdateOrganizationPlanParams) (*dborgs.Organization, error)
	IsSubdomainReserved(ctx context.Context, slug string) (bool, error)
	IsSubdomainAvailable(ctx context.Context, slug string) (bool, error)
}

// EventProcessorImpl implements EventProcessor for handling Stripe webhook events.
type EventProcessorImpl struct {
	pool            *pgxpool.Pool
	billingDB       *dbbilling.Queries
	orgsDB          *dborgs.Queries
	authDB          *dbauth.Queries
	billingRepo     BillingRepository
	orgsRepo        OrganizationRepository
	notificationSvc *email.NotificationService
}

// NewEventProcessor creates a new event processor.
func NewEventProcessor(
	pool *pgxpool.Pool,
	billingRepo BillingRepository,
	orgsRepo OrganizationRepository,
	notificationSvc *email.NotificationService,
) *EventProcessorImpl {
	return &EventProcessorImpl{
		pool:            pool,
		billingDB:       dbbilling.New(pool),
		orgsDB:          dborgs.New(pool),
		authDB:          dbauth.New(pool),
		billingRepo:     billingRepo,
		orgsRepo:        orgsRepo,
		notificationSvc: notificationSvc,
	}
}

// ProcessCheckoutSessionCompleted handles checkout.session.completed events.
// It creates the subscription record and updates the organization plan.
//
//nolint:gocyclo // Complex webhook processing with multiple validation steps
func (p *EventProcessorImpl) ProcessCheckoutSessionCompleted(ctx context.Context, session *stripe.CheckoutSession) error {
	// Extract organization ID from metadata
	orgIDStr, ok := session.Metadata["organization_id"]
	if !ok {
		return fmt.Errorf("organization_id not found in checkout session metadata")
	}

	orgID, err := uuid.Parse(orgIDStr)
	if err != nil {
		return fmt.Errorf("invalid organization_id in metadata: %w", err)
	}

	// Only process subscription mode checkouts
	if session.Mode != stripe.CheckoutSessionModeSubscription {
		logger.Info(ctx, "Skipping non-subscription checkout session", map[string]any{
			"session_id":      session.ID,
			"mode":            session.Mode,
			"organization_id": orgID.String(),
		})
		return nil
	}

	// Get subscription ID from session
	if session.Subscription == nil {
		return fmt.Errorf("subscription not found in completed checkout session")
	}

	subscriptionID := session.Subscription.ID
	customerID := session.Customer.ID

	logger.Info(ctx, "Processing checkout session completed", map[string]any{
		"session_id":      session.ID,
		"organization_id": orgID.String(),
		"subscription_id": subscriptionID,
		"customer_id":     customerID,
	})

	// Verify organization exists and has required fields for paid plans
	org, err := p.orgsRepo.GetOrganizationByID(ctx, orgID)
	if err != nil {
		logger.Error(ctx, "Failed to get organization", err, map[string]any{
			"organization_id": orgID.String(),
		})
		return fmt.Errorf("failed to get organization: %w", err)
	}

	// Auto-generate slug if missing (upgrading from free to paid)
	needsSlug := !org.Slug.Valid || org.Slug.String == ""
	var generatedSlug string

	if needsSlug {
		logger.Info(ctx, "Generating slug for organization upgrade", map[string]any{
			"organization_id":   orgID.String(),
			"organization_name": org.Name,
		})

		// Generate slug from organization name
		generatedSlug = stringutil.GenerateSlug(org.Name)
		if generatedSlug == "" {
			logger.Error(ctx, "Failed to generate valid slug from organization name", nil, map[string]any{
				"organization_id":   orgID.String(),
				"organization_name": org.Name,
			})
			return fmt.Errorf("could not generate a valid subdomain from organization name")
		}

		// Check if reserved
		reserved, reservedErr := p.orgsRepo.IsSubdomainReserved(ctx, generatedSlug)
		if reservedErr != nil {
			logger.Error(ctx, "Failed to check if subdomain is reserved", reservedErr, map[string]any{
				"slug": generatedSlug,
			})
			return fmt.Errorf("failed to validate subdomain: %w", reservedErr)
		}
		if reserved {
			return fmt.Errorf("generated subdomain %s is reserved", generatedSlug)
		}

		// Check if available, try with numeric suffix if needed
		available, availErr := p.orgsRepo.IsSubdomainAvailable(ctx, generatedSlug)
		if availErr != nil {
			logger.Error(ctx, "Failed to check if subdomain is available", availErr, map[string]any{
				"slug": generatedSlug,
			})
			return fmt.Errorf("failed to validate subdomain: %w", availErr)
		}

		if !available {
			// Try adding numeric suffix
			baseSlug := generatedSlug
			found := false
			for i := 2; i <= 10; i++ {
				candidateSlug := fmt.Sprintf("%s-%d", baseSlug, i)
				if len(candidateSlug) > 63 {
					break
				}
				available, availableErr := p.orgsRepo.IsSubdomainAvailable(ctx, candidateSlug)
				if availableErr != nil {
					continue
				}
				if available {
					generatedSlug = candidateSlug
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("subdomain %s and all numeric variants are taken", baseSlug)
			}
		}

		logger.Info(ctx, "Generated slug for organization", map[string]any{
			"organization_id": orgID.String(),
			"slug":            generatedSlug,
		})
	}

	// Start transaction for atomicity
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			logger.Error(ctx, "Failed to rollback transaction", rbErr, nil)
		}
	}()

	// Create transaction-bound queries
	billingTx := dbbilling.New(tx)
	orgsTx := dborgs.New(tx)

	// Determine plan from subscription metadata
	plan := dbbilling.OrganizationPlanTeam // Default fallback
	if planStr, ok := session.Metadata["plan"]; ok {
		switch planStr {
		case "personal":
			plan = dbbilling.OrganizationPlanPersonal
		case "team":
			plan = dbbilling.OrganizationPlanTeam
		case "enterprise":
			plan = dbbilling.OrganizationPlanEnterprise
		default:
			logger.Warn(ctx, "Unknown plan in metadata, defaulting to team", map[string]any{
				"plan": planStr,
			})
		}
	} else {
		logger.Warn(ctx, "No plan in session metadata, defaulting to team", map[string]any{
			"session_id": session.ID,
		})
	}

	// Create subscription record
	now := time.Now()
	subParams := &dbbilling.CreateSubscriptionParams{
		OrganizationID:       pgtype.UUID{Bytes: orgID, Valid: true},
		StripeSubscriptionID: subscriptionID,
		StripeCustomerID:     customerID,
		Plan:                 plan,
		Status:               dbbilling.SubscriptionStatusActive,
		CurrentPeriodStart:   pgtype.Timestamptz{Time: now, Valid: true},
		CurrentPeriodEnd:     pgtype.Timestamptz{Time: now.AddDate(0, 1, 0), Valid: true},
		CancelAtPeriodEnd:    false,
	}

	subscription, err := billingTx.CreateSubscription(ctx, *subParams)
	if err != nil {
		return fmt.Errorf("failed to create subscription: %w", err)
	}

	logger.Info(ctx, "Created subscription record", map[string]any{
		"subscription_id": subscription.ID,
		"organization_id": orgID.String(),
		"stripe_sub_id":   subscriptionID,
		"plan":            string(plan),
	})

	// Update organization plan and slug if needed
	if needsSlug {
		// Update both plan and slug
		_, err = orgsTx.UpdateOrganization(ctx, dborgs.UpdateOrganizationParams{
			ID: pgtype.UUID{Bytes: orgID, Valid: true},
			Plan: dborgs.NullOrganizationPlan{
				OrganizationPlan: dborgs.OrganizationPlan(plan),
				Valid:            true,
			},
			Slug: pgtype.Text{String: generatedSlug, Valid: true},
		})
		if err != nil {
			return fmt.Errorf("failed to update organization plan and slug: %w", err)
		}

		logger.Info(ctx, "Updated organization plan and slug", map[string]any{
			"organization_id": orgID.String(),
			"plan":            string(plan),
			"slug":            generatedSlug,
		})
	} else {
		// Update plan only
		_, err = orgsTx.UpdateOrganizationPlan(ctx, dborgs.UpdateOrganizationPlanParams{
			ID:   pgtype.UUID{Bytes: orgID, Valid: true},
			Plan: dborgs.OrganizationPlan(plan),
		})
		if err != nil {
			return fmt.Errorf("failed to update organization plan: %w", err)
		}

		logger.Info(ctx, "Updated organization plan", map[string]any{
			"organization_id": orgID.String(),
			"plan":            string(plan),
		})
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	logger.Info(ctx, "Successfully processed checkout session", map[string]any{
		"session_id":      session.ID,
		"organization_id": orgID.String(),
		"subscription_id": subscriptionID,
	})

	return nil
}

// ProcessSubscriptionCreated handles customer.subscription.created events.
func (p *EventProcessorImpl) ProcessSubscriptionCreated(ctx context.Context, subscription *stripe.Subscription) error {
	// Extract organization ID from metadata
	orgIDStr, ok := subscription.Metadata["organization_id"]
	if !ok {
		logData := map[string]any{
			"subscription_id": subscription.ID,
		}
		if subscription.Customer != nil {
			logData["customer_id"] = subscription.Customer.ID
		}
		logger.Warn(ctx, "organization_id not found in subscription metadata, skipping", logData)
		return nil
	}

	orgID, err := uuid.Parse(orgIDStr)
	if err != nil {
		return fmt.Errorf("invalid organization_id in metadata: %w", err)
	}

	logger.Info(ctx, "Processing subscription created", map[string]any{
		"subscription_id": subscription.ID,
		"organization_id": orgID.String(),
		"status":          subscription.Status,
	})

	// Check if subscription already exists (could be created by checkout.session.completed)
	existing, err := p.billingRepo.GetSubscriptionByStripeID(ctx, subscription.ID)
	if err == nil && existing != nil {
		return p.syncExistingSubscriptionStatus(ctx, subscription, existing)
	}

	// Create new subscription
	return p.createNewSubscription(ctx, subscription, orgID)
}

// syncExistingSubscriptionStatus syncs the status of an existing subscription.
func (p *EventProcessorImpl) syncExistingSubscriptionStatus(ctx context.Context, subscription *stripe.Subscription, existing *dbbilling.Subscription) error {
	logger.Info(ctx, "Subscription already exists, syncing status", map[string]any{
		"subscription_id": subscription.ID,
		"existing_status": existing.Status,
		"new_status":      subscription.Status,
	})

	// Sync status if different
	if string(existing.Status) != string(subscription.Status) {
		_, err := p.billingRepo.UpdateSubscriptionStatus(ctx, dbbilling.UpdateSubscriptionStatusParams{
			StripeSubscriptionID: subscription.ID,
			Status:               dbbilling.SubscriptionStatus(subscription.Status),
		})
		if err != nil {
			return fmt.Errorf("failed to sync subscription status: %w", err)
		}
	}
	return nil
}

// createNewSubscription creates a new subscription and updates organization plan.
func (p *EventProcessorImpl) createNewSubscription(ctx context.Context, subscription *stripe.Subscription, orgID uuid.UUID) error {
	// Verify organization exists and has required fields for paid plans
	org, err := p.orgsRepo.GetOrganizationByID(ctx, orgID)
	if err != nil {
		logger.Error(ctx, "Failed to get organization", err, map[string]any{
			"organization_id": orgID.String(),
		})
		return fmt.Errorf("failed to get organization: %w", err)
	}

	// Check if organization has a slug (required for paid plans)
	if !org.Slug.Valid || org.Slug.String == "" {
		logger.Error(ctx, "Organization missing slug required for paid plan", nil, map[string]any{
			"organization_id":   orgID.String(),
			"organization_name": org.Name,
		})
		return fmt.Errorf("organization must have a slug to upgrade to a paid plan")
	}

	// Start transaction
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			logger.Error(ctx, "Failed to rollback transaction", rbErr, nil)
		}
	}()

	billingTx := dbbilling.New(tx)
	orgsTx := dborgs.New(tx)

	// Determine plan from metadata or default to team
	plan := dbbilling.OrganizationPlanTeam
	if planStr, ok := subscription.Metadata["plan"]; ok {
		plan = dbbilling.OrganizationPlan(planStr)
	}

	// Create subscription
	billingCycleTime := time.Unix(subscription.BillingCycleAnchor, 0)
	subParams := &dbbilling.CreateSubscriptionParams{
		OrganizationID:       pgtype.UUID{Bytes: orgID, Valid: true},
		StripeSubscriptionID: subscription.ID,
		StripeCustomerID:     subscription.Customer.ID,
		Plan:                 plan,
		Status:               dbbilling.SubscriptionStatus(subscription.Status),
		CurrentPeriodStart:   pgtype.Timestamptz{Time: billingCycleTime, Valid: true},
		CurrentPeriodEnd:     pgtype.Timestamptz{Time: billingCycleTime.AddDate(0, 1, 0), Valid: true},
		CancelAtPeriodEnd:    subscription.CancelAtPeriodEnd,
	}

	// Add trial information if present
	if subscription.TrialStart != 0 {
		subParams.TrialStart = pgtype.Timestamptz{Time: time.Unix(subscription.TrialStart, 0), Valid: true}
	}
	if subscription.TrialEnd != 0 {
		subParams.TrialEnd = pgtype.Timestamptz{Time: time.Unix(subscription.TrialEnd, 0), Valid: true}
	}

	createdSub, err := billingTx.CreateSubscription(ctx, *subParams)
	if err != nil {
		return fmt.Errorf("failed to create subscription: %w", err)
	}

	logger.Info(ctx, "Created subscription from webhook", map[string]any{
		"subscription_id": createdSub.ID,
		"stripe_sub_id":   subscription.ID,
		"plan":            string(plan),
		"status":          string(subscription.Status),
	})

	// Update organization plan
	_, err = orgsTx.UpdateOrganizationPlan(ctx, dborgs.UpdateOrganizationPlanParams{
		ID:   pgtype.UUID{Bytes: orgID, Valid: true},
		Plan: dborgs.OrganizationPlan(plan),
	})
	if err != nil {
		return fmt.Errorf("failed to update organization plan: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	logger.Info(ctx, "Successfully processed subscription created", map[string]any{
		"subscription_id": subscription.ID,
		"organization_id": orgID.String(),
	})

	return nil
}

// ProcessSubscriptionUpdated handles customer.subscription.updated events.
func (p *EventProcessorImpl) ProcessSubscriptionUpdated(ctx context.Context, subscription *stripe.Subscription) error {
	logger.Info(ctx, "Processing subscription updated", map[string]any{
		"subscription_id":      subscription.ID,
		"status":               subscription.Status,
		"cancel_at_period_end": subscription.CancelAtPeriodEnd,
	})

	// Get existing subscription
	existing, err := p.billingRepo.GetSubscriptionByStripeID(ctx, subscription.ID)
	if err != nil {
		logger.Error(ctx, "Subscription not found, cannot update", err, map[string]any{
			"subscription_id": subscription.ID,
		})
		return fmt.Errorf("subscription not found: %w", err)
	}

	orgID := uuid.UUID(existing.OrganizationID.Bytes)

	// Start transaction
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			logger.Error(ctx, "Failed to rollback transaction", rbErr, nil)
		}
	}()

	billingTx := dbbilling.New(tx)
	orgsTx := dborgs.New(tx)

	// Update subscription status
	_, err = billingTx.UpdateSubscriptionStatus(ctx, dbbilling.UpdateSubscriptionStatusParams{
		StripeSubscriptionID: subscription.ID,
		Status:               dbbilling.SubscriptionStatus(subscription.Status),
	})
	if err != nil {
		return fmt.Errorf("failed to update subscription status: %w", err)
	}

	logger.Info(ctx, "Updated subscription status", map[string]any{
		"subscription_id": subscription.ID,
		"old_status":      existing.Status,
		"new_status":      subscription.Status,
	})

	// Update billing period
	billingCycleTime := time.Unix(subscription.BillingCycleAnchor, 0)
	_, err = billingTx.UpdateSubscriptionPeriod(ctx, dbbilling.UpdateSubscriptionPeriodParams{
		StripeSubscriptionID: subscription.ID,
		CurrentPeriodStart:   pgtype.Timestamptz{Time: billingCycleTime, Valid: true},
		CurrentPeriodEnd:     pgtype.Timestamptz{Time: billingCycleTime.AddDate(0, 1, 0), Valid: true},
	})
	if err != nil {
		return fmt.Errorf("failed to update subscription period: %w", err)
	}

	// Check if plan changed
	currentPlan := determinePlanFromSubscription(subscription)
	if string(existing.Plan) != string(currentPlan) {
		logger.Info(ctx, "Plan changed, updating organization", map[string]any{
			"subscription_id": subscription.ID,
			"old_plan":        existing.Plan,
			"new_plan":        currentPlan,
		})

		_, err = orgsTx.UpdateOrganizationPlan(ctx, dborgs.UpdateOrganizationPlanParams{
			ID:   pgtype.UUID{Bytes: orgID, Valid: true},
			Plan: dborgs.OrganizationPlan(currentPlan),
		})
		if err != nil {
			return fmt.Errorf("failed to update organization plan: %w", err)
		}

		// Send plan update email to organization owner
		p.sendPlanUpdateEmail(ctx, orgID, string(existing.Plan), string(currentPlan))
	}

	// Handle cancellation scheduling
	if subscription.CancelAtPeriodEnd && !existing.CancelAtPeriodEnd {
		billingCycleTime := time.Unix(subscription.BillingCycleAnchor, 0)
		logger.Info(ctx, "Subscription scheduled for cancellation", map[string]any{
			"subscription_id":    subscription.ID,
			"current_period_end": billingCycleTime.AddDate(0, 1, 0).Format(time.RFC3339),
		})
	} else if !subscription.CancelAtPeriodEnd && existing.CancelAtPeriodEnd {
		logger.Info(ctx, "Subscription cancellation removed", map[string]any{
			"subscription_id": subscription.ID,
		})
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	logger.Info(ctx, "Successfully processed subscription updated", map[string]any{
		"subscription_id": subscription.ID,
		"organization_id": orgID.String(),
	})

	return nil
}

// ProcessSubscriptionDeleted handles customer.subscription.deleted events.
func (p *EventProcessorImpl) ProcessSubscriptionDeleted(ctx context.Context, subscription *stripe.Subscription) error {
	logger.Info(ctx, "Processing subscription deleted", map[string]any{
		"subscription_id": subscription.ID,
		"customer_id":     subscription.Customer.ID,
	})

	// Get existing subscription to find organization ID
	existing, err := p.billingRepo.GetSubscriptionByStripeID(ctx, subscription.ID)
	if err != nil {
		logger.Error(ctx, "Subscription not found for deletion", err, map[string]any{
			"subscription_id": subscription.ID,
		})
		return fmt.Errorf("subscription not found: %w", err)
	}

	orgID := uuid.UUID(existing.OrganizationID.Bytes)

	logger.Info(ctx, "Found subscription to delete", map[string]any{
		"subscription_id": subscription.ID,
		"organization_id": orgID.String(),
		"current_plan":    existing.Plan,
	})

	// Start transaction
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			logger.Error(ctx, "Failed to rollback transaction", rbErr, nil)
		}
	}()

	billingTx := dbbilling.New(tx)
	orgsTx := dborgs.New(tx)

	// Mark subscription as canceled (preserves history)
	_, err = billingTx.CancelSubscription(ctx, subscription.ID)
	if err != nil {
		return fmt.Errorf("failed to cancel subscription: %w", err)
	}

	logger.Info(ctx, "Marked subscription as canceled", map[string]any{
		"subscription_id": subscription.ID,
	})

	// Downgrade organization to free plan
	_, err = orgsTx.UpdateOrganizationPlan(ctx, dborgs.UpdateOrganizationPlanParams{
		ID:   pgtype.UUID{Bytes: orgID, Valid: true},
		Plan: dborgs.OrganizationPlanFree,
	})
	if err != nil {
		return fmt.Errorf("failed to downgrade organization to free plan: %w", err)
	}

	logger.Info(ctx, "Downgraded organization to free plan", map[string]any{
		"organization_id": orgID.String(),
		"old_plan":        existing.Plan,
		"new_plan":        "free",
	})

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	logger.Info(ctx, "Successfully processed subscription deleted", map[string]any{
		"subscription_id": subscription.ID,
		"organization_id": orgID.String(),
	})

	return nil
}

// ProcessInvoicePaymentSucceeded handles invoice.payment_succeeded events.
func (p *EventProcessorImpl) ProcessInvoicePaymentSucceeded(ctx context.Context, invoice *stripe.Invoice) error {
	logger.Info(ctx, "Processing invoice payment succeeded", map[string]any{
		"invoice_id":  invoice.ID,
		"customer_id": invoice.Customer.ID,
		"amount_paid": invoice.AmountPaid,
		"currency":    invoice.Currency,
	})

	// Extract subscription ID from invoice lines
	if invoice.Lines == nil || len(invoice.Lines.Data) == 0 {
		logger.Info(ctx, "No line items in invoice, skipping", map[string]any{
			"invoice_id": invoice.ID,
		})
		return nil
	}

	// Get subscription from first line item
	var subscriptionID string
	for _, line := range invoice.Lines.Data {
		if line.Subscription != nil {
			subscriptionID = line.Subscription.ID
			break
		}
	}

	if subscriptionID == "" {
		logger.Info(ctx, "No subscription associated with invoice, skipping", map[string]any{
			"invoice_id": invoice.ID,
		})
		return nil
	}

	// Find subscription by Stripe ID
	subscription, err := p.billingRepo.GetSubscriptionByStripeID(ctx, subscriptionID)
	if err != nil {
		// Gracefully handle missing subscriptions - they might not be in our system yet
		// This is intentional and should not fail the webhook
		logger.Warn(ctx, "Subscription not found for invoice payment, skipping update", map[string]any{
			"invoice_id":      invoice.ID,
			"subscription_id": subscriptionID,
			"error":           err.Error(),
		})
		// Return nil to acknowledge webhook without failing
		return nil //nolint:nilerr // Intentionally returning nil to avoid webhook retry
	}

	logger.Info(ctx, "Found subscription for invoice payment", map[string]any{
		"invoice_id":      invoice.ID,
		"subscription_id": subscriptionID,
		"current_status":  subscription.Status,
	})

	// Update subscription status to active and update periods
	_, err = p.billingRepo.UpdateSubscriptionStatus(ctx, dbbilling.UpdateSubscriptionStatusParams{
		StripeSubscriptionID: subscriptionID,
		Status:               dbbilling.SubscriptionStatusActive,
	})
	if err != nil {
		return fmt.Errorf("failed to update subscription status: %w", err)
	}

	logger.Info(ctx, "Updated subscription status to active", map[string]any{
		"subscription_id": subscriptionID,
		"invoice_id":      invoice.ID,
	})

	// Update billing period from invoice
	if invoice.PeriodStart > 0 && invoice.PeriodEnd > 0 {
		_, err = p.billingRepo.UpdateSubscriptionPeriod(ctx, &dbbilling.UpdateSubscriptionPeriodParams{
			StripeSubscriptionID: subscriptionID,
			CurrentPeriodStart:   pgtype.Timestamptz{Time: time.Unix(invoice.PeriodStart, 0), Valid: true},
			CurrentPeriodEnd:     pgtype.Timestamptz{Time: time.Unix(invoice.PeriodEnd, 0), Valid: true},
		})
		if err != nil {
			return fmt.Errorf("failed to update subscription period: %w", err)
		}

		logger.Info(ctx, "Updated subscription billing period", map[string]any{
			"subscription_id": subscriptionID,
			"period_start":    time.Unix(invoice.PeriodStart, 0).Format(time.RFC3339),
			"period_end":      time.Unix(invoice.PeriodEnd, 0).Format(time.RFC3339),
		})
	}

	logger.Info(ctx, "Successfully processed invoice payment succeeded", map[string]any{
		"invoice_id":      invoice.ID,
		"subscription_id": subscriptionID,
		"amount_paid":     invoice.AmountPaid,
		"currency":        invoice.Currency,
	})

	// Additional actions to consider in the future:
	// - Send a receipt email to customer
	// - Update payment history table
	// - Trigger analytics events
	// - Reset usage quotas for new billing period

	return nil
}

// ProcessInvoicePaymentFailed handles invoice.payment_failed events.
func (p *EventProcessorImpl) ProcessInvoicePaymentFailed(ctx context.Context, invoice *stripe.Invoice) error {
	logger.Error(ctx, "Processing invoice payment failed", nil, map[string]any{
		"invoice_id":    invoice.ID,
		"customer_id":   invoice.Customer.ID,
		"amount_due":    invoice.AmountDue,
		"currency":      invoice.Currency,
		"attempt_count": invoice.AttemptCount,
	})

	// Extract subscription ID from invoice lines
	if invoice.Lines == nil || len(invoice.Lines.Data) == 0 {
		logger.Info(ctx, "No line items in failed invoice, skipping", map[string]any{
			"invoice_id": invoice.ID,
		})
		return nil
	}

	// Get subscription from first line item
	var subscriptionID string
	for _, line := range invoice.Lines.Data {
		if line.Subscription != nil {
			subscriptionID = line.Subscription.ID
			break
		}
	}

	if subscriptionID == "" {
		logger.Info(ctx, "No subscription associated with failed invoice, skipping", map[string]any{
			"invoice_id": invoice.ID,
		})
		return nil
	}

	// Find subscription by Stripe ID
	subscription, err := p.billingRepo.GetSubscriptionByStripeID(ctx, subscriptionID)
	if err != nil {
		// Gracefully handle missing subscriptions - they might not be in our system yet
		// This is intentional and should not fail the webhook
		logger.Warn(ctx, "Subscription not found for failed invoice payment, skipping update", map[string]any{
			"invoice_id":      invoice.ID,
			"subscription_id": subscriptionID,
			"error":           err.Error(),
		})
		// Return nil to acknowledge webhook without failing
		return nil //nolint:nilerr // Intentionally returning nil to avoid webhook retry
	}

	logger.Error(ctx, "Found subscription for failed payment", nil, map[string]any{
		"invoice_id":      invoice.ID,
		"subscription_id": subscriptionID,
		"current_status":  subscription.Status,
		"attempt_count":   invoice.AttemptCount,
	})

	// Update subscription status to past_due
	_, err = p.billingRepo.UpdateSubscriptionStatus(ctx, dbbilling.UpdateSubscriptionStatusParams{
		StripeSubscriptionID: subscriptionID,
		Status:               dbbilling.SubscriptionStatusPastDue,
	})
	if err != nil {
		return fmt.Errorf("failed to update subscription status to past_due: %w", err)
	}

	logger.Error(ctx, "Updated subscription status to past_due", nil, map[string]any{
		"subscription_id": subscriptionID,
		"invoice_id":      invoice.ID,
		"amount_due":      invoice.AmountDue,
	})

	// Send payment failure notification email
	go p.sendPaymentFailedEmail(context.Background(), subscription, invoice)

	logger.Info(ctx, "Successfully processed invoice payment failed", map[string]any{
		"invoice_id":      invoice.ID,
		"subscription_id": subscriptionID,
		"new_status":      "past_due",
	})

	return nil
}

// sendPaymentFailedEmail sends a payment failed notification to the organization owner
func (p *EventProcessorImpl) sendPaymentFailedEmail(ctx context.Context, subscription *dbbilling.Subscription, invoice *stripe.Invoice) {
	// Skip if notification service is not available (e.g., in tests)
	if p.notificationSvc == nil {
		return
	}

	// Get organization to find owner
	orgUUID, err := uuid.FromBytes(subscription.OrganizationID.Bytes[:])
	if err != nil {
		logger.Error(ctx, "Failed to parse organization ID for payment failed email", err, nil)
		return
	}

	org, err := p.orgsRepo.GetOrganizationByID(ctx, orgUUID)
	if err != nil {
		logger.Error(ctx, "Failed to get organization for payment failed email", err, map[string]any{
			"organization_id": orgUUID,
		})
		return
	}

	if !org.CreatedBy.Valid {
		logger.Warn(ctx, "Organization has no owner for payment failed email", map[string]any{
			"organization_id": orgUUID,
		})
		return
	}

	// Get owner user
	ownerUUID, uuidErr := uuid.FromBytes(org.CreatedBy.Bytes[:])
	if uuidErr != nil {
		logger.Error(ctx, "Failed to parse owner UUID", uuidErr, nil)
		return
	}
	ownerPgUUID := pgtype.UUID{Bytes: ownerUUID, Valid: true}
	user, err := p.authDB.GetUserByID(ctx, ownerPgUUID)
	if err != nil {
		logger.Error(ctx, "Failed to get user for payment failed email", err, map[string]any{
			"user_id": ownerUUID,
		})
		return
	}

	if user.Email == "" {
		logger.Warn(ctx, "User has no email for payment failed notification", map[string]any{
			"user_id": ownerUUID,
		})
		return
	}

	// Get user preferences
	prefsBytes, err := p.authDB.GetUserPreferences(ctx, ownerPgUUID)
	if err != nil {
		logger.Error(ctx, "Failed to get user preferences for payment failed email", err, map[string]any{
			"user_id": ownerUUID,
		})
		return
	}

	// Parse preferences from JSON bytes
	var prefs map[string]any
	if len(prefsBytes) > 0 {
		if unmarshalErr := json.Unmarshal(prefsBytes, &prefs); unmarshalErr != nil {
			logger.Error(ctx, "Failed to parse user preferences", unmarshalErr, map[string]any{
				"user_id": ownerUUID,
			})
			prefs = make(map[string]any)
		}
	} else {
		prefs = make(map[string]any)
	}

	// Calculate next retry (Stripe typically retries in a few days)
	nextRetry := time.Now().Add(3 * 24 * time.Hour)
	amountDollars := float64(invoice.AmountDue) / 100.0

	htmlContent := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
</head>
<body style="margin: 0; padding: 0; font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif; background-color: #f9fafb;">
	<table role="presentation" style="width: 100%%; border-collapse: collapse;">
		<tr>
			<td style="padding: 40px 20px;">
				<table role="presentation" style="max-width: 600px; margin: 0 auto; background-color: #ffffff; border-radius: 8px; box-shadow: 0 1px 3px 0 rgba(0, 0, 0, 0.1);">
					<tr>
						<td style="padding: 32px 32px 24px 32px; text-align: center; border-bottom: 1px solid #e5e7eb;">
							<h1 style="margin: 0; font-size: 24px; font-weight: 600; color: #dc2626;">Payment Failed</h1>
						</td>
					</tr>

					<tr>
						<td style="padding: 32px;">
							<div style="margin: 0 0 24px 0; padding: 16px; background-color: #fee2e2; border-left: 4px solid #dc2626; border-radius: 6px;">
								<p style="margin: 0; font-size: 14px; line-height: 20px; color: #7f1d1d;">
									<strong>Action Required</strong><br>
									We were unable to process your payment of <strong>$%.2f</strong> for your %s subscription.
								</p>
							</div>

							<p style="margin: 0 0 16px 0; font-size: 16px; line-height: 24px; color: #374151;">
								This can happen for various reasons:
							</p>

							<ul style="margin: 0 0 24px 0; padding-left: 20px; font-size: 14px; line-height: 24px; color: #6b7280;">
								<li>Insufficient funds</li>
								<li>Expired card</li>
								<li>Card declined by your bank</li>
								<li>Incorrect billing information</li>
							</ul>

							<p style="margin: 0 0 16px 0; font-size: 16px; line-height: 24px; color: #374151;">
								We'll automatically retry the payment on <strong>%s</strong>. To avoid service interruption, please update your payment method.
							</p>

							<table role="presentation" style="margin: 24px 0;">
								<tr>
									<td style="text-align: center;">
										<a href="https://ryva.dev/app/settings/billing" style="display: inline-block; padding: 12px 24px; background-color: #dc2626; color: #ffffff; text-decoration: none; border-radius: 6px; font-size: 14px; font-weight: 500;">
											Update Payment Method
										</a>
									</td>
								</tr>
							</table>

							<p style="margin: 24px 0 0 0; font-size: 14px; line-height: 20px; color: #6b7280;">
								If you need help or have questions, please contact our support team.
							</p>
						</td>
					</tr>

					<tr>
						<td style="padding: 24px 32px; border-top: 1px solid #e5e7eb; text-align: center;">
							<p style="margin: 0; font-size: 12px; color: #9ca3af;">
								© %d Ryva. All rights reserved.
							</p>
						</td>
					</tr>
				</table>
			</td>
		</tr>
	</table>
</body>
</html>
`, amountDollars, subscription.Plan, nextRetry.Format("January 2, 2006"), time.Now().Year())

	// Send notification (payment failures are ALWAYS sent regardless of preferences)
	err = p.notificationSvc.SendNotification(ctx, email.NotificationRequest{
		To:              user.Email,
		Subject:         "Payment failed for your Ryva subscription",
		HTMLContent:     htmlContent,
		Type:            email.NotificationTypeBilling,
		UserPreferences: prefs,
	})

	if err != nil {
		logger.Error(ctx, "Failed to send payment failed email", err, map[string]any{
			"user_id": ownerUUID,
			"email":   user.Email,
		})
	} else {
		logger.Info(ctx, "Payment failed email sent", map[string]any{
			"user_id":         ownerUUID,
			"email":           user.Email,
			"subscription_id": subscription.StripeSubscriptionID,
			"amount":          amountDollars,
		})
	}
}

func (p *EventProcessorImpl) sendPlanUpdateEmail(ctx context.Context, orgID uuid.UUID, oldPlan, newPlan string) {
	// Get organization to find owner
	org, err := p.orgsRepo.GetOrganizationByID(ctx, orgID)
	if err != nil {
		logger.Error(ctx, "Failed to get organization for plan update email", err, map[string]any{
			"organization_id": orgID,
		})
		return
	}

	if !org.CreatedBy.Valid {
		logger.Warn(ctx, "Organization has no owner for plan update email", map[string]any{
			"organization_id": orgID,
		})
		return
	}

	// Get owner user
	ownerUUID, uuidErr := uuid.FromBytes(org.CreatedBy.Bytes[:])
	if uuidErr != nil {
		logger.Error(ctx, "Failed to parse owner UUID", uuidErr, nil)
		return
	}
	ownerPgUUID := pgtype.UUID{Bytes: ownerUUID, Valid: true}
	user, err := p.authDB.GetUserByID(ctx, ownerPgUUID)
	if err != nil {
		logger.Error(ctx, "Failed to get user for plan update email", err, map[string]any{
			"user_id": ownerUUID,
		})
		return
	}

	if user.Email == "" {
		logger.Warn(ctx, "User has no email for plan update notification", map[string]any{
			"user_id": ownerUUID,
		})
		return
	}

	// Get user preferences
	prefsBytes, err := p.authDB.GetUserPreferences(ctx, ownerPgUUID)
	if err != nil {
		logger.Error(ctx, "Failed to get user preferences for plan update email", err, map[string]any{
			"user_id": ownerUUID,
		})
		return
	}

	// Parse preferences
	var prefs map[string]any
	if len(prefsBytes) > 0 {
		if unmarshalErr := json.Unmarshal(prefsBytes, &prefs); unmarshalErr != nil {
			logger.Error(ctx, "Failed to parse user preferences", unmarshalErr, map[string]any{
				"user_id": ownerUUID,
			})
			prefs = make(map[string]any)
		}
	} else {
		prefs = make(map[string]any)
	}

	// Determine if upgrade or downgrade
	changeType := "updated"
	changeColor := "#2563eb"
	if newPlan == "pro" && oldPlan != "pro" {
		changeType = "upgraded"
		changeColor = "#059669"
	} else if oldPlan == "pro" && newPlan != "pro" {
		changeType = "downgraded"
		changeColor = "#dc2626"
	}

	htmlContent := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
</head>
<body style="margin: 0; padding: 0; font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif; background-color: #f9fafb;">
	<table role="presentation" style="width: 100%%; border-collapse: collapse;">
		<tr>
			<td style="padding: 40px 20px;">
				<table role="presentation" style="max-width: 600px; margin: 0 auto; background-color: #ffffff; border-radius: 8px; box-shadow: 0 1px 3px 0 rgba(0, 0, 0, 0.1);">
					<!-- Header -->
					<tr>
						<td style="padding: 32px 32px 24px 32px; text-align: center; border-bottom: 1px solid #e5e7eb;">
							<h1 style="margin: 0; font-size: 24px; font-weight: 600; color: #111827;">Subscription Plan Updated</h1>
						</td>
					</tr>

					<!-- Content -->
					<tr>
						<td style="padding: 32px;">
							<p style="margin: 0 0 16px 0; font-size: 16px; line-height: 24px; color: #374151;">
								Your subscription plan for <strong>%s</strong> has been %s.
							</p>

							<!-- Plan Change Details -->
							<table role="presentation" style="width: 100%%; margin: 24px 0; border: 1px solid #e5e7eb; border-radius: 6px;">
								<tr>
									<td style="padding: 16px; border-bottom: 1px solid #e5e7eb;">
										<table role="presentation" style="width: 100%%;">
											<tr>
												<td style="font-size: 14px; color: #6b7280; padding: 4px 0;">Previous Plan</td>
												<td style="font-size: 14px; font-weight: 600; color: #111827; text-align: right; padding: 4px 0; text-transform: capitalize;">%s</td>
											</tr>
										</table>
									</td>
								</tr>
								<tr>
									<td style="padding: 16px;">
										<table role="presentation" style="width: 100%%;">
											<tr>
												<td style="font-size: 14px; color: #6b7280; padding: 4px 0;">New Plan</td>
												<td style="font-size: 14px; font-weight: 600; text-align: right; padding: 4px 0; text-transform: capitalize;"
												    style="color: %s;">%s</td>
											</tr>
										</table>
									</td>
								</tr>
							</table>

							<p style="margin: 24px 0 16px 0; font-size: 16px; line-height: 24px; color: #374151;">
								Your new plan features are now active. You can view your subscription details and manage your plan at any time.
							</p>

							<!-- CTA Button -->
							<table role="presentation" style="margin: 24px 0;">
								<tr>
									<td style="text-align: center;">
										<a href="https://ryva.dev/app/settings/billing" style="display: inline-block; padding: 12px 24px; background-color: #2563eb; color: #ffffff; text-decoration: none; border-radius: 6px; font-size: 14px; font-weight: 500;">
											View Subscription
										</a>
									</td>
								</tr>
							</table>

							<p style="margin: 24px 0 0 0; font-size: 14px; line-height: 20px; color: #6b7280;">
								If you have any questions about your plan or need assistance, please don't hesitate to contact our support team.
							</p>
						</td>
					</tr>

					<!-- Footer -->
					<tr>
						<td style="padding: 24px 32px; border-top: 1px solid #e5e7eb; text-align: center;">
							<p style="margin: 0; font-size: 12px; color: #9ca3af;">
								© %d Ryva. All rights reserved.<br>
								<a href="https://ryva.dev/app/settings/preferences" style="color: #2563eb; text-decoration: none;">Notification Preferences</a>
							</p>
						</td>
					</tr>
				</table>
			</td>
		</tr>
	</table>
</body>
</html>
`, org.Name, changeType, oldPlan, changeColor, newPlan, time.Now().Year())

	// Send notification (plan changes are billing-related and always sent)
	err = p.notificationSvc.SendNotification(ctx, email.NotificationRequest{
		To:              user.Email,
		Subject:         fmt.Sprintf("Your %s plan has been %s", org.Name, changeType),
		HTMLContent:     htmlContent,
		Type:            email.NotificationTypeBilling,
		UserPreferences: prefs,
	})

	if err != nil {
		logger.Error(ctx, "Failed to send plan update email", err, map[string]any{
			"user_id":         ownerUUID,
			"email":           user.Email,
			"organization_id": orgID,
			"old_plan":        oldPlan,
			"new_plan":        newPlan,
		})
	} else {
		logger.Info(ctx, "Plan update email sent", map[string]any{
			"user_id":         ownerUUID,
			"email":           user.Email,
			"organization_id": orgID,
			"old_plan":        oldPlan,
			"new_plan":        newPlan,
		})
	}
}

// ProcessEmailDeliveryFailed handles failed email delivery notifications from Resend
func (p *EventProcessorImpl) ProcessEmailDeliveryFailed(ctx context.Context, emailID, recipient, errorMsg string) error {
	logger.Error(ctx, "Email delivery failed", nil, map[string]any{
		"email_id":  emailID,
		"recipient": recipient,
		"error":     errorMsg,
	})

	// Log the failure for monitoring and debugging
	// In the future, you could:
	// - Store failed emails in a database table
	// - Implement retry logic for transient failures
	// - Update user email verification status
	// - Send alerts for high failure rates

	return nil
}

// Helper functions

// determinePlanFromSubscription extracts the plan from subscription metadata or items.
func determinePlanFromSubscription(subscription *stripe.Subscription) dbbilling.OrganizationPlan {
	// First check metadata
	if planStr, ok := subscription.Metadata["plan"]; ok {
		return dbbilling.OrganizationPlan(planStr)
	}

	// Fallback to checking price IDs if needed
	// In a real implementation, you'd maintain a mapping of price IDs to plans
	if subscription.Items != nil && len(subscription.Items.Data) > 0 {
		priceID := subscription.Items.Data[0].Price.ID
		// This is a placeholder - in production, map price IDs to plans
		_ = priceID
	}

	// Default to team plan
	return dbbilling.OrganizationPlanTeam
}
