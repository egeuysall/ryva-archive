package billing

import (
	"context"
	"fmt"
	"time"

	dbbilling "github.com/egeuysall/ryva/internal/db/billing"
	"github.com/egeuysall/ryva/internal/shared/apperrors"
	"github.com/egeuysall/ryva/internal/shared/logger"
	sharedstripe "github.com/egeuysall/ryva/internal/shared/stripe"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stripe/stripe-go/v84"
)

// Service handles billing business logic.
type Service struct {
	repo         Repository
	stripeClient *sharedstripe.Client
}

// NewService creates a new billing service.
func NewService(repo Repository, stripeClient *sharedstripe.Client) *Service {
	return &Service{
		repo:         repo,
		stripeClient: stripeClient,
	}
}

// CreateCheckoutSession creates a Stripe Checkout session for a subscription upgrade.
func (s *Service) CreateCheckoutSession(ctx context.Context, _ uuid.UUID, req CreateCheckoutSessionRequest) (*CreateCheckoutSessionResponse, error) {
	// Get or create Stripe customer
	// Note: In a real implementation, you'd want to store stripe_customer_id on the organization
	// For this example, we'll create a new customer
	customerParams := &stripe.CustomerCreateParams{
		Metadata: map[string]string{
			"organization_id": req.OrganizationID,
		},
	}

	customer, err := s.stripeClient.CreateCustomer(ctx, customerParams)
	if err != nil {
		logger.Error(ctx, "Failed to create Stripe customer", err, map[string]any{
			"organization_id": req.OrganizationID,
		})
		return nil, apperrors.Internal("Failed to create checkout session")
	}

	// Create checkout session
	successURL := req.SuccessURL

	params := &stripe.CheckoutSessionCreateParams{
		Customer: stripe.String(customer.ID),
		Mode:     stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		UIMode:   stripe.String("embedded"),
		LineItems: []*stripe.CheckoutSessionCreateLineItemParams{
			{
				Price:    stripe.String(req.PriceID),
				Quantity: stripe.Int64(1),
			},
		},
		ReturnURL: stripe.String(successURL),
		Metadata: map[string]string{
			"organization_id": req.OrganizationID,
		},
		SubscriptionData: &stripe.CheckoutSessionCreateSubscriptionDataParams{
			Metadata: map[string]string{
				"organization_id": req.OrganizationID,
			},
		},
		BrandingSettings: &stripe.CheckoutSessionCreateBrandingSettingsParams{
			DisplayName:     stripe.String("Ryva"),
			BackgroundColor: stripe.String("#0a0a0a"),
			ButtonColor:     stripe.String("#0279B8"),
			BorderStyle:     stripe.String(stripe.CheckoutSessionBrandingSettingsBorderStyleRounded),
			FontFamily:      stripe.String("inter"),
		},
	}

	session, err := s.stripeClient.CreateCheckoutSession(ctx, params)
	if err != nil {
		logger.Error(ctx, "Failed to create checkout session", err, map[string]any{
			"organization_id": req.OrganizationID,
			"price_id":        req.PriceID,
		})
		return nil, apperrors.Internal("Failed to create checkout session")
	}

	logger.Info(ctx, "Checkout session created", map[string]any{
		"organization_id": req.OrganizationID,
		"session_id":      session.ID,
	})

	return &CreateCheckoutSessionResponse{
		SessionID:    session.ID,
		SessionURL:   session.URL,
		ClientSecret: session.ClientSecret,
	}, nil
}

// CreateBillingPortalSession creates a Stripe billing portal session.
func (s *Service) CreateBillingPortalSession(ctx context.Context, _ uuid.UUID, req CreateBillingPortalSessionRequest) (*CreateBillingPortalSessionResponse, error) {
	// Parse organization ID
	orgID, err := uuid.Parse(req.OrganizationID)
	if err != nil {
		return nil, apperrors.ValidationFailed("Invalid organization ID")
	}

	// Get subscription for organization
	sub, err := s.repo.GetSubscriptionByOrganizationID(ctx, orgID)
	if err != nil {
		logger.Error(ctx, "Failed to get subscription", err, map[string]any{
			"organization_id": req.OrganizationID,
		})
		return nil, apperrors.NotFound("No active subscription found")
	}

	// Create billing portal session
	params := &stripe.BillingPortalSessionCreateParams{
		Customer:  stripe.String(sub.StripeCustomerID),
		ReturnURL: stripe.String(req.ReturnURL),
	}

	session, err := s.stripeClient.CreateBillingPortalSession(ctx, params)
	if err != nil {
		logger.Error(ctx, "Failed to create billing portal session", err, map[string]any{
			"organization_id": req.OrganizationID,
			"customer_id":     sub.StripeCustomerID,
		})
		return nil, apperrors.Internal("Failed to create billing portal session")
	}

	logger.Info(ctx, "Billing portal session created", map[string]any{
		"organization_id": req.OrganizationID,
		"session_id":      session.ID,
	})

	return &CreateBillingPortalSessionResponse{
		SessionURL: session.URL,
	}, nil
}

// GetSubscription retrieves the subscription for an organization.
func (s *Service) GetSubscription(ctx context.Context, _, orgID uuid.UUID) (*GetSubscriptionResponse, error) {
	// Get subscription
	sub, err := s.repo.GetSubscriptionByOrganizationID(ctx, orgID)
	if err != nil {
		logger.Error(ctx, "Failed to get subscription", err, map[string]any{
			"organization_id": orgID.String(),
		})
		return nil, apperrors.NotFound("No subscription found")
	}

	return toSubscriptionResponse(sub), nil
}

// CancelSubscription cancels a subscription at period end.
func (s *Service) CancelSubscription(ctx context.Context, _, orgID uuid.UUID, req CancelSubscriptionRequest) (*CancelSubscriptionResponse, error) {
	// Get subscription
	sub, err := s.repo.GetSubscriptionByOrganizationID(ctx, orgID)
	if err != nil {
		logger.Error(ctx, "Failed to get subscription", err, map[string]any{
			"organization_id": orgID.String(),
		})
		return nil, apperrors.NotFound("No subscription found")
	}

	// Cancel in Stripe or update to cancel at period end
	var stripeSubscription *stripe.Subscription
	if req.CancelAtPeriodEnd {
		// Update subscription to cancel at period end
		updateParams := &stripe.SubscriptionUpdateParams{
			CancelAtPeriodEnd: stripe.Bool(true),
		}
		stripeSubscription, err = s.stripeClient.UpdateSubscription(ctx, sub.StripeSubscriptionID, updateParams)
	} else {
		// Cancel immediately
		cancelParams := &stripe.SubscriptionCancelParams{}
		stripeSubscription, err = s.stripeClient.CancelSubscription(ctx, sub.StripeSubscriptionID, cancelParams)
	}
	if err != nil {
		logger.Error(ctx, "Failed to cancel subscription in Stripe", err, map[string]any{
			"organization_id": orgID.String(),
			"subscription_id": sub.StripeSubscriptionID,
		})
		return nil, apperrors.Internal("Failed to cancel subscription")
	}

	// Update in database
	updatedSub, err := s.repo.CancelSubscription(ctx, sub.StripeSubscriptionID)
	if err != nil {
		logger.Error(ctx, "Failed to update subscription in database", err, map[string]any{
			"organization_id": orgID.String(),
			"subscription_id": sub.StripeSubscriptionID,
		})
		return nil, apperrors.Internal("Failed to cancel subscription")
	}

	logger.Info(ctx, "Subscription canceled", map[string]any{
		"organization_id":      orgID.String(),
		"subscription_id":      sub.StripeSubscriptionID,
		"cancel_at_period_end": req.CancelAtPeriodEnd,
	})

	return &CancelSubscriptionResponse{
		ID:                uuid.UUID(updatedSub.ID.Bytes).String(),
		Status:            string(stripeSubscription.Status),
		CancelAtPeriodEnd: updatedSub.CancelAtPeriodEnd,
		CurrentPeriodEnd:  updatedSub.CurrentPeriodEnd.Time.Format(time.RFC3339),
	}, nil
}

// HandleSubscriptionCreated handles the subscription.created webhook event.
func (s *Service) HandleSubscriptionCreated(ctx context.Context, subscription *stripe.Subscription) error {
	// Extract organization ID from metadata
	orgIDStr, ok := subscription.Metadata["organization_id"]
	if !ok {
		return fmt.Errorf("organization_id not found in subscription metadata")
	}

	orgID, err := uuid.Parse(orgIDStr)
	if err != nil {
		return fmt.Errorf("invalid organization_id in metadata: %w", err)
	}

	// Determine plan from price ID
	plan := determinePlanFromPriceID(subscription.Items.Data[0].Price.ID)

	// Create subscription in database
	params := &dbbilling.CreateSubscriptionParams{
		OrganizationID:       pgtype.UUID{Bytes: orgID, Valid: true},
		StripeSubscriptionID: subscription.ID,
		StripeCustomerID:     subscription.Customer.ID,
		Plan:                 dbbilling.OrganizationPlan(plan),
		Status:               dbbilling.SubscriptionStatus(subscription.Status),
		CurrentPeriodStart:   pgtype.Timestamptz{Time: time.Unix(subscription.BillingCycleAnchor, 0), Valid: true},
		CurrentPeriodEnd:     pgtype.Timestamptz{Time: time.Unix(subscription.BillingCycleAnchor, 0).AddDate(0, 1, 0), Valid: true},
		CancelAtPeriodEnd:    subscription.CancelAtPeriodEnd,
	}

	// Add trial dates if present
	if subscription.TrialStart != 0 {
		params.TrialStart = pgtype.Timestamptz{Time: time.Unix(subscription.TrialStart, 0), Valid: true}
	}
	if subscription.TrialEnd != 0 {
		params.TrialEnd = pgtype.Timestamptz{Time: time.Unix(subscription.TrialEnd, 0), Valid: true}
	}

	_, err = s.repo.CreateSubscription(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to create subscription in database: %w", err)
	}

	logger.Info(ctx, "Subscription created from webhook", map[string]any{
		"organization_id": orgID.String(),
		"subscription_id": subscription.ID,
		"plan":            plan,
	})

	return nil
}

// HandleSubscriptionUpdated handles the subscription.updated webhook event.
func (s *Service) HandleSubscriptionUpdated(ctx context.Context, subscription *stripe.Subscription) error {
	// Update subscription status and period
	statusParams := dbbilling.UpdateSubscriptionStatusParams{
		StripeSubscriptionID: subscription.ID,
		Status:               dbbilling.SubscriptionStatus(subscription.Status),
	}

	_, err := s.repo.UpdateSubscriptionStatus(ctx, statusParams)
	if err != nil {
		return fmt.Errorf("failed to update subscription status: %w", err)
	}

	// Update period
	periodParams := &dbbilling.UpdateSubscriptionPeriodParams{
		StripeSubscriptionID: subscription.ID,
		CurrentPeriodStart:   pgtype.Timestamptz{Time: time.Unix(subscription.BillingCycleAnchor, 0), Valid: true},
		CurrentPeriodEnd:     pgtype.Timestamptz{Time: time.Unix(subscription.BillingCycleAnchor, 0).AddDate(0, 1, 0), Valid: true},
	}

	_, err = s.repo.UpdateSubscriptionPeriod(ctx, periodParams)
	if err != nil {
		return fmt.Errorf("failed to update subscription period: %w", err)
	}

	logger.Info(ctx, "Subscription updated from webhook", map[string]any{
		"subscription_id": subscription.ID,
		"status":          subscription.Status,
	})

	return nil
}

// HandleSubscriptionDeleted handles the subscription.deleted webhook event.
func (s *Service) HandleSubscriptionDeleted(ctx context.Context, subscription *stripe.Subscription) error {
	// Mark subscription as canceled
	_, err := s.repo.CancelSubscription(ctx, subscription.ID)
	if err != nil {
		return fmt.Errorf("failed to cancel subscription: %w", err)
	}

	logger.Info(ctx, "Subscription deleted from webhook", map[string]any{
		"subscription_id": subscription.ID,
	})

	return nil
}

// Helper functions

func toSubscriptionResponse(sub *dbbilling.Subscription) *GetSubscriptionResponse {
	resp := &GetSubscriptionResponse{
		ID:                 uuid.UUID(sub.ID.Bytes).String(),
		OrganizationID:     uuid.UUID(sub.OrganizationID.Bytes).String(),
		Plan:               string(sub.Plan),
		Status:             string(sub.Status),
		CurrentPeriodStart: sub.CurrentPeriodStart.Time.Format(time.RFC3339),
		CurrentPeriodEnd:   sub.CurrentPeriodEnd.Time.Format(time.RFC3339),
		CancelAtPeriodEnd:  sub.CancelAtPeriodEnd,
		CreatedAt:          sub.CreatedAt.Time.Format(time.RFC3339),
		UpdatedAt:          sub.UpdatedAt.Time.Format(time.RFC3339),
	}

	if sub.CanceledAt.Valid {
		canceledAt := sub.CanceledAt.Time.Format(time.RFC3339)
		resp.CanceledAt = &canceledAt
	}

	if sub.TrialStart.Valid {
		trialStart := sub.TrialStart.Time.Format(time.RFC3339)
		resp.TrialStart = &trialStart
	}

	if sub.TrialEnd.Valid {
		trialEnd := sub.TrialEnd.Time.Format(time.RFC3339)
		resp.TrialEnd = &trialEnd
	}

	return resp
}

func determinePlanFromPriceID(_ string) string {
	// In a real implementation, you'd want to maintain a mapping of price IDs to plans
	// or fetch this from your configuration
	// For now, return a default
	return "team"
}
