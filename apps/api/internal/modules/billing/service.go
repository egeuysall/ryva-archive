package billing

import (
	"context"
	"errors"
	"fmt"
	"time"

	dbauth "github.com/egeuysall/ryva/internal/db/auth"
	dbbilling "github.com/egeuysall/ryva/internal/db/billing"
	dborgs "github.com/egeuysall/ryva/internal/db/organizations"
	"github.com/egeuysall/ryva/internal/shared/apperrors"
	"github.com/egeuysall/ryva/internal/shared/email"
	"github.com/egeuysall/ryva/internal/shared/logger"
	"github.com/egeuysall/ryva/internal/shared/stringutil"
	sharedstripe "github.com/egeuysall/ryva/internal/shared/stripe"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stripe/stripe-go/v84"
)

const (
	// PlanPersonal represents the personal subscription plan
	PlanPersonal = "personal"
	// PlanTeam represents the team subscription plan
	PlanTeam = "team"
)

// OrganizationRepository defines organization operations needed by billing service.
type OrganizationRepository interface {
	GetOrganizationByID(ctx context.Context, id uuid.UUID) (*dborgs.Organization, error)
	GetOrganizationMember(ctx context.Context, params dborgs.GetOrganizationMemberParams) (*dborgs.OrganizationMember, error)
	IsSubdomainReserved(ctx context.Context, slug string) (bool, error)
	IsSubdomainAvailable(ctx context.Context, slug string) (bool, error)
}

// Service handles billing business logic.
type Service struct {
	repo             Repository
	orgRepo          OrganizationRepository
	orgQueries       *dborgs.Queries
	stripeClient     *sharedstripe.Client
	pool             *pgxpool.Pool
	notificationSvc  *email.NotificationService
	authQueries      *dbauth.Queries
	templateRenderer *email.TemplateRenderer
}

// NewService creates a new billing service.
func NewService(repo Repository, orgRepo OrganizationRepository, orgQueries *dborgs.Queries, stripeClient *sharedstripe.Client, pool *pgxpool.Pool, notificationSvc *email.NotificationService, authQueries *dbauth.Queries, templateRenderer *email.TemplateRenderer) *Service {
	return &Service{
		repo:             repo,
		orgRepo:          orgRepo,
		orgQueries:       orgQueries,
		stripeClient:     stripeClient,
		pool:             pool,
		notificationSvc:  notificationSvc,
		authQueries:      authQueries,
		templateRenderer: templateRenderer,
	}
}

// verifyOwnerAccess checks if the user is the owner of the organization.
// Only owners can manage billing (admins and members cannot).
func (s *Service) verifyOwnerAccess(ctx context.Context, userID, orgID uuid.UUID) error {
	// Get the organization to find the owner
	org, err := s.orgRepo.GetOrganizationByID(ctx, orgID)
	if err != nil {
		logger.Error(ctx, "Failed to get organization", err, map[string]any{
			"organization_id": orgID.String(),
			"user_id":         userID.String(),
		})
		return apperrors.NotFound("Organization not found")
	}

	// Check if user is the owner
	if !org.CreatedBy.Valid {
		logger.Error(ctx, "Organization has no owner", nil, map[string]any{
			"organization_id": orgID.String(),
		})
		return apperrors.Internal("Organization configuration error")
	}

	ownerUUID, err := uuid.FromBytes(org.CreatedBy.Bytes[:])
	if err != nil {
		logger.Error(ctx, "Failed to parse owner UUID", err, map[string]any{
			"organization_id": orgID.String(),
		})
		return apperrors.Internal("Organization configuration error")
	}

	if ownerUUID != userID {
		logger.Warn(ctx, "Non-owner attempted to access billing", map[string]any{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
			"owner_id":        ownerUUID.String(),
		})
		return apperrors.Forbidden("Only organization owners can manage billing")
	}

	return nil
}

// CreateCheckoutSession creates a Stripe Checkout session for a subscription upgrade or downgrade.
func (s *Service) CreateCheckoutSession(ctx context.Context, userID uuid.UUID, req CreateCheckoutSessionRequest) (*CreateCheckoutSessionResponse, error) {
	// Parse organization ID
	orgID, err := uuid.Parse(req.OrganizationID)
	if err != nil {
		return nil, apperrors.ValidationFailed("Invalid organization ID")
	}

	// Verify user is the owner
	if verifyErr := s.verifyOwnerAccess(ctx, userID, orgID); verifyErr != nil {
		return nil, verifyErr
	}

	// Determine plan from price ID
	plan := s.determinePlanFromPriceID(req.PriceID)

	logger.Info(ctx, "Creating checkout session", map[string]any{
		"organization_id": req.OrganizationID,
		"price_id":        req.PriceID,
		"determined_plan": plan,
	})

	// Check if organization has existing subscription
	existingSub, err := s.repo.GetSubscriptionByOrganizationID(ctx, orgID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		logger.Error(ctx, "Failed to check existing subscription", err, map[string]any{
			"organization_id": req.OrganizationID,
		})
		return nil, apperrors.Internal("Failed to check existing subscription")
	}

	// If existing subscription exists, check if it's the same plan
	if existingSub != nil && existingSub.Status == dbbilling.SubscriptionStatusActive {
		logger.Info(ctx, "Found existing active subscription", map[string]any{
			"organization_id":        req.OrganizationID,
			"existing_plan":          string(existingSub.Plan),
			"new_plan":               plan,
			"stripe_subscription_id": existingSub.StripeSubscriptionID,
		})

		// Get current subscription from Stripe to check the actual price
		stripeSubscription, err := s.stripeClient.GetSubscription(ctx, existingSub.StripeSubscriptionID, nil)
		if err != nil {
			logger.Error(ctx, "Failed to get Stripe subscription", err, map[string]any{
				"subscription_id": existingSub.StripeSubscriptionID,
			})
			return nil, apperrors.Internal("Failed to retrieve subscription details")
		}

		if len(stripeSubscription.Items.Data) == 0 {
			return nil, apperrors.Internal("Subscription has no items")
		}

		currentPriceID := stripeSubscription.Items.Data[0].Price.ID

		// If user is trying to subscribe to the same price, return error
		if currentPriceID == req.PriceID {
			logger.Info(ctx, "User already subscribed to this plan", map[string]any{
				"organization_id":  req.OrganizationID,
				"subscription_id":  existingSub.StripeSubscriptionID,
				"current_price_id": currentPriceID,
				"new_price_id":     req.PriceID,
			})
			return nil, apperrors.ValidationFailed("You are already subscribed to this plan")
		}

		// Fetch both prices to determine if this is an upgrade or downgrade
		currentPrice, err := s.stripeClient.GetPrice(ctx, currentPriceID, nil)
		if err != nil {
			logger.Error(ctx, "Failed to get current price", err, map[string]any{
				"price_id": currentPriceID,
			})
			return nil, apperrors.Internal("Failed to retrieve current plan details")
		}

		newPrice, err := s.stripeClient.GetPrice(ctx, req.PriceID, nil)
		if err != nil {
			logger.Error(ctx, "Failed to get new price", err, map[string]any{
				"price_id": req.PriceID,
			})
			return nil, apperrors.Internal("Failed to retrieve new plan details")
		}

		isDowngrade := newPrice.UnitAmount < currentPrice.UnitAmount

		logger.Info(ctx, "Detected plan change type", map[string]any{
			"organization_id":  req.OrganizationID,
			"subscription_id":  existingSub.StripeSubscriptionID,
			"current_price_id": currentPriceID,
			"new_price_id":     req.PriceID,
			"current_amount":   currentPrice.UnitAmount,
			"new_amount":       newPrice.UnitAmount,
			"is_downgrade":     isDowngrade,
		})

		// Handle downgrades differently - schedule at period end, no payment needed
		if isDowngrade {
			return s.handleDowngrade(ctx, existingSub, req.PriceID, plan, req.SuccessURL)
		}

		// For upgrades, create a checkout session to allow user to review charges
		logger.Info(ctx, "Creating checkout session for upgrade", map[string]any{
			"organization_id":  req.OrganizationID,
			"subscription_id":  existingSub.StripeSubscriptionID,
			"current_price_id": currentPriceID,
			"new_price_id":     req.PriceID,
		})

		// Create checkout session for upgrade
		params := &stripe.CheckoutSessionCreateParams{
			Customer: stripe.String(stripeSubscription.Customer.ID),
			Mode:     stripe.String(string(stripe.CheckoutSessionModeSubscription)),
			UIMode:   stripe.String("embedded"),
			LineItems: []*stripe.CheckoutSessionCreateLineItemParams{
				{
					Price:    stripe.String(req.PriceID),
					Quantity: stripe.Int64(1),
				},
			},
			SubscriptionData: &stripe.CheckoutSessionCreateSubscriptionDataParams{
				Metadata: map[string]string{
					"organization_id": req.OrganizationID,
					"plan":            plan,
				},
			},
			ReturnURL: stripe.String(req.SuccessURL),
			Metadata: map[string]string{
				"organization_id":          req.OrganizationID,
				"plan":                     plan,
				"existing_subscription_id": existingSub.StripeSubscriptionID,
			},
			BrandingSettings: &stripe.CheckoutSessionCreateBrandingSettingsParams{
				DisplayName:     stripe.String("Ryva"),
				BackgroundColor: stripe.String("#131313"),
				ButtonColor:     stripe.String("#0279B8"),
				BorderStyle:     stripe.String(stripe.CheckoutSessionBrandingSettingsBorderStyleRounded),
				FontFamily:      stripe.String("inter"),
			},
		}

		session, err := s.stripeClient.CreateCheckoutSession(ctx, params)
		if err != nil {
			logger.Error(ctx, "Failed to create checkout session for plan change", err, map[string]any{
				"organization_id": req.OrganizationID,
				"price_id":        req.PriceID,
			})
			return nil, apperrors.Internal("Failed to create checkout session")
		}

		logger.Info(ctx, "Created checkout session for plan change", map[string]any{
			"organization_id": req.OrganizationID,
			"session_id":      session.ID,
			"plan":            plan,
		})

		return &CreateCheckoutSessionResponse{
			SessionID:     session.ID,
			SessionURL:    session.URL,
			ClientSecret:  session.ClientSecret,
			InstantUpdate: false,
		}, nil
	}

	// No existing subscription - create new one via checkout
	return s.createNewCheckoutSession(ctx, req.OrganizationID, req.PriceID, plan, req.SuccessURL)
}

// handleDowngrade schedules a downgrade to take effect at the end of the current billing period.
func (s *Service) handleDowngrade(ctx context.Context, existingSub *dbbilling.Subscription, newPriceID, newPlan, successURL string) (*CreateCheckoutSessionResponse, error) {
	logger.Info(ctx, "Scheduling downgrade at period end", map[string]any{
		"organization_id":    existingSub.OrganizationID,
		"subscription_id":    existingSub.StripeSubscriptionID,
		"new_price_id":       newPriceID,
		"new_plan":           newPlan,
		"current_period_end": existingSub.CurrentPeriodEnd.Time,
	})

	// Get the subscription from Stripe
	stripeSubscription, err := s.stripeClient.GetSubscription(ctx, existingSub.StripeSubscriptionID, nil)
	if err != nil {
		logger.Error(ctx, "Failed to get Stripe subscription", err, map[string]any{
			"subscription_id": existingSub.StripeSubscriptionID,
		})
		return nil, apperrors.Internal("Failed to retrieve subscription details")
	}

	if len(stripeSubscription.Items.Data) == 0 {
		return nil, apperrors.Internal("Subscription has no items")
	}

	// Get organization UUID for metadata
	orgUUID, err := uuid.FromBytes(existingSub.OrganizationID.Bytes[:])
	if err != nil {
		logger.Error(ctx, "Failed to convert organization ID", err, map[string]any{
			"organization_id": existingSub.OrganizationID,
		})
		return nil, apperrors.Internal("Failed to process organization ID")
	}

	// For downgrades, we need to:
	// 1. Keep the current subscription active until period end
	// 2. Store the pending downgrade information in metadata
	// 3. Use a webhook or cron job to apply the downgrade at period end

	// Update subscription metadata to mark it for downgrade
	subscriptionUpdateParams := &stripe.SubscriptionUpdateParams{
		Metadata: map[string]string{
			"organization_id":   orgUUID.String(),
			"plan":              string(existingSub.Plan), // Keep current plan
			"pending_downgrade": "true",
			"downgrade_to_plan": newPlan,
			"downgrade_price":   newPriceID,
		},
	}

	updatedSubscription, err := s.stripeClient.UpdateSubscription(ctx, existingSub.StripeSubscriptionID, subscriptionUpdateParams)
	if err != nil {
		logger.Error(ctx, "Failed to mark subscription for downgrade", err, map[string]any{
			"organization_id": existingSub.OrganizationID,
			"subscription_id": existingSub.StripeSubscriptionID,
		})
		return nil, apperrors.Internal("Failed to schedule downgrade")
	}

	// Also update the database to store the pending downgrade
	// We'll add a new field to track this
	logger.Info(ctx, "Downgrade scheduled successfully", map[string]any{
		"organization_id":   existingSub.OrganizationID,
		"subscription_id":   updatedSubscription.ID,
		"current_plan":      string(existingSub.Plan),
		"downgrade_to_plan": newPlan,
		"effective_date":    existingSub.CurrentPeriodEnd.Time,
	})

	// Return success response with instant_update flag
	// Frontend will show success message and redirect to billing page
	return &CreateCheckoutSessionResponse{
		SessionID:     updatedSubscription.ID,
		SessionURL:    successURL,
		ClientSecret:  "",
		InstantUpdate: true, // No checkout needed, just confirmation
	}, nil
}

// createNewCheckoutSession creates a new checkout session for first-time subscriptions.
func (s *Service) createNewCheckoutSession(ctx context.Context, organizationID, priceID, plan, successURL string) (*CreateCheckoutSessionResponse, error) {
	// Get or create Stripe customer
	// Note: In a real implementation, you'd want to store stripe_customer_id on the organization
	// For this example, we'll create a new customer
	customerParams := &stripe.CustomerCreateParams{
		Metadata: map[string]string{
			"organization_id": organizationID,
		},
	}

	customer, err := s.stripeClient.CreateCustomer(ctx, customerParams)
	if err != nil {
		logger.Error(ctx, "Failed to create Stripe customer", err, map[string]any{
			"organization_id": organizationID,
		})
		return nil, apperrors.Internal("Failed to create checkout session")
	}

	// Create checkout session with default proration for new subscriptions
	params := &stripe.CheckoutSessionCreateParams{
		Customer: stripe.String(customer.ID),
		Mode:     stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		UIMode:   stripe.String("embedded"),
		LineItems: []*stripe.CheckoutSessionCreateLineItemParams{
			{
				Price:    stripe.String(priceID),
				Quantity: stripe.Int64(1),
			},
		},
		ReturnURL: stripe.String(successURL),
		Metadata: map[string]string{
			"organization_id": organizationID,
			"plan":            plan,
		},
		SubscriptionData: &stripe.CheckoutSessionCreateSubscriptionDataParams{
			Metadata: map[string]string{
				"organization_id": organizationID,
				"plan":            plan,
			},
		},
		BrandingSettings: &stripe.CheckoutSessionCreateBrandingSettingsParams{
			DisplayName:     stripe.String("Ryva"),
			BackgroundColor: stripe.String("#131313"),
			ButtonColor:     stripe.String("#0279B8"),
			BorderStyle:     stripe.String(stripe.CheckoutSessionBrandingSettingsBorderStyleRounded),
			FontFamily:      stripe.String("inter"),
		},
	}

	session, err := s.stripeClient.CreateCheckoutSession(ctx, params)
	if err != nil {
		logger.Error(ctx, "Failed to create checkout session", err, map[string]any{
			"organization_id": organizationID,
			"price_id":        priceID,
		})
		return nil, apperrors.Internal("Failed to create checkout session")
	}

	logger.Info(ctx, "Checkout session created for new subscription", map[string]any{
		"organization_id": organizationID,
		"session_id":      session.ID,
		"plan":            plan,
	})

	return &CreateCheckoutSessionResponse{
		SessionID:     session.ID,
		SessionURL:    session.URL,
		ClientSecret:  session.ClientSecret,
		InstantUpdate: false, // This is a real checkout session
	}, nil
}

// CreateBillingPortalSession creates a Stripe billing portal session.
func (s *Service) CreateBillingPortalSession(ctx context.Context, userID uuid.UUID, req CreateBillingPortalSessionRequest) (*CreateBillingPortalSessionResponse, error) {
	// Parse organization ID
	orgID, err := uuid.Parse(req.OrganizationID)
	if err != nil {
		return nil, apperrors.ValidationFailed("Invalid organization ID")
	}

	// Verify user is the owner
	if verifyErr := s.verifyOwnerAccess(ctx, userID, orgID); verifyErr != nil {
		return nil, verifyErr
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

// GetSubscription retrieves the subscription details for an organization.
func (s *Service) GetSubscription(ctx context.Context, userID, orgID uuid.UUID) (*GetSubscriptionResponse, error) {
	// Verify user is the owner
	if verifyErr := s.verifyOwnerAccess(ctx, userID, orgID); verifyErr != nil {
		return nil, verifyErr
	}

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
func (s *Service) CancelSubscription(ctx context.Context, userID, orgID uuid.UUID, req CancelSubscriptionRequest) (*CancelSubscriptionResponse, error) {
	// Verify user is the owner
	if verifyErr := s.verifyOwnerAccess(ctx, userID, orgID); verifyErr != nil {
		return nil, verifyErr
	}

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

	// Send cancellation email
	org, orgErr := s.orgRepo.GetOrganizationByID(ctx, orgID)
	if orgErr == nil && org.CreatedBy.Valid {
		ownerUUID, uuidErr := uuid.FromBytes(org.CreatedBy.Bytes[:])
		if uuidErr != nil {
			logger.Error(ctx, "Failed to parse owner UUID", uuidErr, nil)
			// Continue with response even if email fails
		} else {
			userPgUUID := pgtype.UUID{Bytes: ownerUUID, Valid: true}
			user, userErr := s.authQueries.GetUserByID(ctx, userPgUUID)
			if userErr == nil && user.Email != "" {
				// Calculate period end from current_period_end in our database (it's more reliable)
				periodEnd := sub.CurrentPeriodEnd.Time
				// Send email asynchronously
				go s.sendSubscriptionCancelledEmail(context.Background(), ownerUUID, user.Email, string(sub.Plan), periodEnd)
			}
		}
	}

	return &CancelSubscriptionResponse{
		ID:                uuid.UUID(updatedSub.ID.Bytes).String(),
		Status:            string(stripeSubscription.Status),
		CancelAtPeriodEnd: updatedSub.CancelAtPeriodEnd,
		CurrentPeriodEnd:  updatedSub.CurrentPeriodEnd.Time.Format(time.RFC3339),
	}, nil
}

// HandleSubscriptionCreated handles the subscription.created webhook event.
//
//nolint:gocyclo // Complex webhook processing with multiple validation steps
func (s *Service) HandleSubscriptionCreated(ctx context.Context, subscription *stripe.Subscription) error {
	// Extract organization ID from metadata
	orgIDStr, ok := subscription.Metadata["organization_id"]
	if !ok {
		logger.Warn(ctx, "organization_id not found in subscription metadata, skipping", map[string]any{
			"subscription_id": subscription.ID,
		})
		return nil // Don't fail - this might be a subscription not created through our system
	}

	orgID, err := uuid.Parse(orgIDStr)
	if err != nil {
		return fmt.Errorf("invalid organization_id in metadata: %w", err)
	}

	// First check if this subscription already exists (might have been created by checkout.session.completed)
	existing, err := s.repo.GetSubscriptionByStripeID(ctx, subscription.ID)
	if err == nil && existing != nil {
		logger.Info(ctx, "Subscription already exists, skipping creation", map[string]any{
			"subscription_id": subscription.ID,
			"organization_id": orgID.String(),
		})
		return nil
	}

	// Determine plan from metadata first (more reliable), fallback to price ID
	var plan string
	if planStr, ok := subscription.Metadata["plan"]; ok {
		plan = planStr
		logger.Info(ctx, "Using plan from subscription metadata", map[string]any{
			"plan":            plan,
			"subscription_id": subscription.ID,
		})
	} else {
		// Fallback to determining from price ID
		plan = s.determinePlanFromPriceID(subscription.Items.Data[0].Price.ID)
		logger.Warn(ctx, "No plan in metadata, determined from price ID", map[string]any{
			"plan":            plan,
			"price_id":        subscription.Items.Data[0].Price.ID,
			"subscription_id": subscription.ID,
		})
	}

	// Verify organization exists
	org, err := s.orgRepo.GetOrganizationByID(ctx, orgID)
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
		logger.Info(ctx, "Generating slug for organization upgrade (subscription.created)", map[string]any{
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
		reserved, reservedErr := s.orgRepo.IsSubdomainReserved(ctx, generatedSlug)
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
		available, availErr := s.orgRepo.IsSubdomainAvailable(ctx, generatedSlug)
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
				available, availableErr := s.orgRepo.IsSubdomainAvailable(ctx, candidateSlug)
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

	// Start transaction
	tx, err := s.pool.Begin(ctx)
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

	sub, err := billingTx.CreateSubscription(ctx, *params)
	if err != nil {
		return fmt.Errorf("failed to create subscription in database: %w", err)
	}

	logger.Info(ctx, "Created subscription record", map[string]any{
		"subscription_id": sub.ID,
		"organization_id": orgID.String(),
		"stripe_sub_id":   subscription.ID,
		"plan":            plan,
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
			"plan":            plan,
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
			"plan":            plan,
		})
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	logger.Info(ctx, "Subscription created from webhook successfully", map[string]any{
		"organization_id": orgID.String(),
		"subscription_id": subscription.ID,
		"plan":            plan,
		"slug_generated":  needsSlug,
	})

	// Send subscription created email
	if org.CreatedBy.Valid {
		ownerUUID, uuidErr := uuid.FromBytes(org.CreatedBy.Bytes[:])
		if uuidErr != nil {
			logger.Error(ctx, "Failed to parse owner UUID", uuidErr, nil)
			return nil
		}
		// Get owner email - we need to fetch from auth.users
		userPgUUID := pgtype.UUID{Bytes: ownerUUID, Valid: true}
		user, userErr := s.authQueries.GetUserByID(ctx, userPgUUID)
		if userErr == nil && user.Email != "" {
			amount := subscription.Items.Data[0].Price.UnitAmount
			// Calculate period end: BillingCycleAnchor + 1 month
			periodEnd := time.Unix(subscription.BillingCycleAnchor, 0).AddDate(0, 1, 0)
			// Send email asynchronously to avoid blocking webhook
			go s.sendSubscriptionCreatedEmail(context.Background(), ownerUUID, user.Email, plan, amount, periodEnd)
		}
	}

	return nil
}

// HandleSubscriptionUpdated handles the subscription.updated webhook event.
//
//nolint:gocyclo // Complex webhook processing with multiple validation steps
func (s *Service) HandleSubscriptionUpdated(ctx context.Context, subscription *stripe.Subscription) error {
	// Get the subscription from database to find organization ID
	existingSub, err := s.repo.GetSubscriptionByStripeID(ctx, subscription.ID)
	if err != nil {
		logger.Error(ctx, "Failed to get subscription for update", err, map[string]any{
			"subscription_id": subscription.ID,
		})
		return fmt.Errorf("failed to get subscription: %w", err)
	}

	// Check if this subscription renewal should trigger a pending downgrade
	if pendingDowngrade, hasPending := subscription.Metadata["pending_downgrade"]; hasPending && pendingDowngrade == "true" {
		// Check if we've reached the period end (new billing cycle started)
		if subscription.BillingCycleAnchor > existingSub.CurrentPeriodEnd.Time.Unix() {
			// Time to apply the downgrade
			downgradePlan := subscription.Metadata["downgrade_to_plan"]
			downgradePrice := subscription.Metadata["downgrade_price"]

			logger.Info(ctx, "Applying pending downgrade at period renewal", map[string]any{
				"subscription_id":   subscription.ID,
				"current_plan":      string(existingSub.Plan),
				"downgrade_to_plan": downgradePlan,
				"downgrade_price":   downgradePrice,
			})

			// Update the subscription items to the new plan
			if len(subscription.Items.Data) > 0 {
				subscriptionUpdateParams := &stripe.SubscriptionUpdateParams{
					Items: []*stripe.SubscriptionUpdateItemParams{
						{
							ID:    stripe.String(subscription.Items.Data[0].ID),
							Price: stripe.String(downgradePrice),
						},
					},
					Metadata: map[string]string{
						"organization_id":   subscription.Metadata["organization_id"],
						"plan":              downgradePlan,
						"pending_downgrade": "", // Clear the pending downgrade flag
					},
				}

				_, updateErr := s.stripeClient.UpdateSubscription(ctx, subscription.ID, subscriptionUpdateParams)
				if updateErr != nil {
					logger.Error(ctx, "Failed to apply pending downgrade", updateErr, map[string]any{
						"subscription_id": subscription.ID,
					})
					// Continue with webhook processing
				} else {
					logger.Info(ctx, "Successfully applied pending downgrade", map[string]any{
						"subscription_id": subscription.ID,
						"new_plan":        downgradePlan,
					})
					// The subscription.updated webhook will fire again with the new plan
					// So we can return early here
					return nil
				}
			}
		}
	}

	// Determine the plan from the subscription items (price ID)
	var newPlan string
	if len(subscription.Items.Data) > 0 {
		priceID := subscription.Items.Data[0].Price.ID
		newPlan = s.determinePlanFromPriceID(priceID)
		logger.Info(ctx, "Determined plan from subscription update", map[string]any{
			"subscription_id": subscription.ID,
			"price_id":        priceID,
			"new_plan":        newPlan,
			"old_plan":        string(existingSub.Plan),
		})
	} else {
		// Fallback to existing plan if no items found
		newPlan = string(existingSub.Plan)
		logger.Warn(ctx, "No subscription items found, keeping existing plan", map[string]any{
			"subscription_id": subscription.ID,
			"plan":            newPlan,
		})
	}

	// Start transaction to update both subscription and organization
	tx, err := s.pool.Begin(ctx)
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
	statusParams := dbbilling.UpdateSubscriptionStatusParams{
		StripeSubscriptionID: subscription.ID,
		Status:               dbbilling.SubscriptionStatus(subscription.Status),
	}
	_, err = billingTx.UpdateSubscriptionStatus(ctx, statusParams)
	if err != nil {
		return fmt.Errorf("failed to update subscription status: %w", err)
	}

	// Update subscription period
	periodParams := &dbbilling.UpdateSubscriptionPeriodParams{
		StripeSubscriptionID: subscription.ID,
		CurrentPeriodStart:   pgtype.Timestamptz{Time: time.Unix(subscription.BillingCycleAnchor, 0), Valid: true},
		CurrentPeriodEnd:     pgtype.Timestamptz{Time: time.Unix(subscription.BillingCycleAnchor, 0).AddDate(0, 1, 0), Valid: true},
	}
	_, err = billingTx.UpdateSubscriptionPeriod(ctx, *periodParams)
	if err != nil {
		return fmt.Errorf("failed to update subscription period: %w", err)
	}

	// Update subscription plan if it changed
	if string(existingSub.Plan) != newPlan {
		planParams := &dbbilling.UpdateSubscriptionPlanParams{
			StripeSubscriptionID: subscription.ID,
			Plan:                 dbbilling.OrganizationPlan(newPlan),
		}
		_, err = billingTx.UpdateSubscriptionPlan(ctx, *planParams)
		if err != nil {
			return fmt.Errorf("failed to update subscription plan: %w", err)
		}

		// Also update the organization plan
		orgUUID, err := uuid.FromBytes(existingSub.OrganizationID.Bytes[:])
		if err != nil {
			return fmt.Errorf("failed to parse organization ID: %w", err)
		}

		_, err = orgsTx.UpdateOrganizationPlan(ctx, dborgs.UpdateOrganizationPlanParams{
			ID:   pgtype.UUID{Bytes: orgUUID, Valid: true},
			Plan: dborgs.OrganizationPlan(newPlan),
		})
		if err != nil {
			return fmt.Errorf("failed to update organization plan: %w", err)
		}

		logger.Info(ctx, "Updated subscription and organization plan", map[string]any{
			"subscription_id": subscription.ID,
			"organization_id": orgUUID.String(),
			"old_plan":        string(existingSub.Plan),
			"new_plan":        newPlan,
		})
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	logger.Info(ctx, "Subscription updated from webhook", map[string]any{
		"subscription_id": subscription.ID,
		"status":          subscription.Status,
		"plan":            newPlan,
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

// HandleInvoicePaymentFailed handles the invoice.payment_failed webhook event.
func (s *Service) HandleInvoicePaymentFailed(ctx context.Context, invoice *stripe.Invoice) error {
	logger.Error(ctx, "Processing invoice payment failed", nil, map[string]any{
		"invoice_id":    invoice.ID,
		"customer_id":   invoice.Customer.ID,
		"amount_due":    invoice.AmountDue,
		"currency":      invoice.Currency,
		"attempt_count": invoice.AttemptCount,
	})

	// Extract subscription ID from invoice lines
	var subscriptionID string
	if invoice.Lines != nil && len(invoice.Lines.Data) > 0 {
		for _, line := range invoice.Lines.Data {
			if line.Subscription != nil {
				subscriptionID = line.Subscription.ID
				break
			}
		}
	}

	if subscriptionID == "" {
		logger.Info(ctx, "No subscription associated with failed invoice, skipping", map[string]any{
			"invoice_id": invoice.ID,
		})
		return nil
	}

	// Find subscription by Stripe ID
	subscription, err := s.repo.GetSubscriptionByStripeID(ctx, subscriptionID)
	if err != nil {
		logger.Warn(ctx, "Subscription not found for failed invoice payment", map[string]any{
			"invoice_id":      invoice.ID,
			"subscription_id": subscriptionID,
			"error":           err.Error(),
		})
		return err
	}

	// Update subscription status to past_due
	_, err = s.repo.UpdateSubscriptionStatus(ctx, dbbilling.UpdateSubscriptionStatusParams{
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

	// Get organization to find owner
	orgUUID, err := uuid.FromBytes(subscription.OrganizationID.Bytes[:])
	if err != nil {
		logger.Error(ctx, "Failed to parse organization ID", err, nil)
		return nil
	}

	org, err := s.orgRepo.GetOrganizationByID(ctx, orgUUID)
	if err != nil {
		logger.Error(ctx, "Failed to get organization for plan change email", err, map[string]any{
			"organization_id": orgUUID,
		})
		return nil
	}

	if !org.CreatedBy.Valid {
		logger.Warn(ctx, "Organization has no owner", map[string]any{
			"organization_id": orgUUID,
		})
		return nil
	}

	// Get owner user
	ownerUUID, uuidErr := uuid.FromBytes(org.CreatedBy.Bytes[:])
	if uuidErr != nil {
		logger.Error(ctx, "Failed to parse owner UUID", uuidErr, nil)
		return nil
	}
	ownerPgUUID := pgtype.UUID{Bytes: ownerUUID, Valid: true}
	user, err := s.authQueries.GetUserByID(ctx, ownerPgUUID)
	if err != nil {
		logger.Error(ctx, "Failed to get user for payment failed email", err, map[string]any{
			"user_id": ownerUUID,
		})
		return nil
	}

	if user.Email == "" {
		return nil
	}

	// Send payment failure notification (always sent regardless of preferences)
	nextRetry := time.Now().Add(3 * 24 * time.Hour)
	go s.sendPaymentFailedEmail(context.Background(), ownerUUID, user.Email, string(subscription.Plan), invoice.AmountDue, nextRetry)

	logger.Info(ctx, "Successfully processed invoice payment failed", map[string]any{
		"invoice_id":      invoice.ID,
		"subscription_id": subscriptionID,
		"new_status":      "past_due",
	})

	return nil
}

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

// determinePlanFromPriceID determines the organization plan from a Stripe price ID
func (s *Service) determinePlanFromPriceID(priceID string) string {
	config := s.stripeClient.Config()

	logger.Info(context.Background(), "Determining plan from price ID", map[string]any{
		"price_id":          priceID,
		"personal_price_id": config.PersonalPriceID,
		"team_price_id":     config.TeamPriceID,
	})

	switch priceID {
	case config.PersonalPriceID:
		logger.Info(context.Background(), "Matched personal plan", map[string]any{
			"price_id": priceID,
		})
		return PlanPersonal
	case config.TeamPriceID:
		logger.Info(context.Background(), "Matched team plan", map[string]any{
			"price_id": priceID,
		})
		return PlanTeam
	default:
		logger.Warn(context.Background(), "Unknown price ID, defaulting to team plan", map[string]any{
			"price_id":          priceID,
			"personal_price_id": config.PersonalPriceID,
			"team_price_id":     config.TeamPriceID,
		})
		return PlanTeam
	}
}

// HandleCheckoutSessionCompleted processes checkout.session.completed webhook events.
//
//nolint:gocyclo // Complex webhook processing with multiple validation steps
func (s *Service) HandleCheckoutSessionCompleted(ctx context.Context, session *stripe.CheckoutSession) error {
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
		"session_id":       session.ID,
		"organization_id":  orgID.String(),
		"subscription_id":  subscriptionID,
		"customer_id":      customerID,
		"session_metadata": session.Metadata,
	})

	// Verify organization exists
	org, err := s.orgRepo.GetOrganizationByID(ctx, orgID)
	if err != nil {
		logger.Error(ctx, "Failed to get organization", err, map[string]any{
			"organization_id": orgID.String(),
		})
		return fmt.Errorf("failed to get organization: %w", err)
	}

	// Check if this is a subscription change (metadata will have existing_subscription_id)
	if existingSubID, hasExisting := session.Metadata["existing_subscription_id"]; hasExisting {
		logger.Info(ctx, "Detected subscription change, canceling old subscription", map[string]any{
			"organization_id":     orgID.String(),
			"old_subscription_id": existingSubID,
			"new_subscription_id": subscriptionID,
		})

		// Cancel the old subscription immediately since user completed payment for new one
		cancelParams := &stripe.SubscriptionCancelParams{}
		_, cancelErr := s.stripeClient.CancelSubscription(ctx, existingSubID, cancelParams)
		if cancelErr != nil {
			logger.Error(ctx, "Failed to cancel old subscription", cancelErr, map[string]any{
				"old_subscription_id": existingSubID,
			})
			// Don't fail the webhook - the new subscription was created successfully
		}

		// Update database to mark old subscription as canceled
		_, dbCancelErr := s.repo.CancelSubscription(ctx, existingSubID)
		if dbCancelErr != nil {
			logger.Error(ctx, "Failed to mark old subscription as canceled in database", dbCancelErr, map[string]any{
				"old_subscription_id": existingSubID,
			})
		}
	}

	// Auto-generate slug if missing (upgrading from free to paid)
	needsSlug := !org.Slug.Valid || org.Slug.String == ""
	var generatedSlug string

	if needsSlug {
		logger.Info(ctx, "Generating slug for organization upgrade", map[string]any{
			"organization_id":   orgID.String(),
			"organization_name": org.Name,
			"current_slug":      org.Slug,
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
		reserved, reservedErr := s.orgRepo.IsSubdomainReserved(ctx, generatedSlug)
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
		available, availErr := s.orgRepo.IsSubdomainAvailable(ctx, generatedSlug)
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
				available, availableErr := s.orgRepo.IsSubdomainAvailable(ctx, candidateSlug)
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
	} else {
		logger.Info(ctx, "Organization already has slug, skipping generation", map[string]any{
			"organization_id": orgID.String(),
			"existing_slug":   org.Slug.String,
		})
	}

	// Start transaction for atomicity
	tx, err := s.pool.Begin(ctx)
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
		logger.Info(ctx, "Found plan in session metadata", map[string]any{
			"plan":       planStr,
			"session_id": session.ID,
		})
		switch planStr {
		case PlanPersonal:
			plan = dbbilling.OrganizationPlanPersonal
			logger.Info(ctx, "Set plan to personal", nil)
		case PlanTeam:
			plan = dbbilling.OrganizationPlanTeam
			logger.Info(ctx, "Set plan to team", nil)
		case "enterprise":
			plan = dbbilling.OrganizationPlanEnterprise
			logger.Info(ctx, "Set plan to enterprise", nil)
		default:
			logger.Warn(ctx, "Unknown plan in metadata, defaulting to team", map[string]any{
				"plan": planStr,
			})
		}
	} else {
		logger.Warn(ctx, "No plan in session metadata, defaulting to team", map[string]any{
			"session_id":    session.ID,
			"metadata_keys": fmt.Sprintf("%v", session.Metadata),
			"all_metadata":  session.Metadata,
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
		"needs_slug":      needsSlug,
		"generated_slug":  generatedSlug,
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

// VerifyCheckoutSession verifies a checkout session and checks if it belongs to the current user.
func (s *Service) VerifyCheckoutSession(ctx context.Context, userID uuid.UUID, sessionID string) (*VerifyCheckoutSessionResponse, error) {
	logger.Info(ctx, "Verifying checkout session", map[string]any{
		"user_id":    userID.String(),
		"session_id": sessionID,
	})

	// Retrieve the session from Stripe
	session, err := s.stripeClient.GetCheckoutSession(ctx, sessionID)
	if err != nil {
		logger.Error(ctx, "Failed to retrieve checkout session from Stripe", err, map[string]any{
			"session_id": sessionID,
		})
		return nil, apperrors.InvalidInput("Invalid or expired session")
	}

	// Check payment status
	if session.PaymentStatus != stripe.CheckoutSessionPaymentStatusPaid {
		logger.Warn(ctx, "Checkout session payment not completed", map[string]any{
			"session_id":     sessionID,
			"payment_status": session.PaymentStatus,
		})
		return &VerifyCheckoutSessionResponse{
			Valid:         false,
			SessionID:     sessionID,
			PaymentStatus: string(session.PaymentStatus),
		}, nil
	}

	// Extract organization ID from metadata
	orgIDStr, ok := session.Metadata["organization_id"]
	if !ok {
		logger.Error(ctx, "organization_id not found in session metadata", nil, map[string]any{
			"session_id": sessionID,
		})
		return nil, apperrors.InvalidInput("Invalid session metadata")
	}

	orgID, err := uuid.Parse(orgIDStr)
	if err != nil {
		logger.Error(ctx, "Invalid organization_id in session metadata", err, map[string]any{
			"session_id":      sessionID,
			"organization_id": orgIDStr,
		})
		return nil, apperrors.InvalidInput("Invalid organization ID")
	}

	// Verify the organization belongs to the user
	org, err := s.orgRepo.GetOrganizationByID(ctx, orgID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			logger.Warn(ctx, "Organization not found", map[string]any{
				"organization_id": orgID.String(),
				"session_id":      sessionID,
			})
			return nil, apperrors.NotFound("Organization not found")
		}
		logger.Error(ctx, "Failed to get organization", err, map[string]any{
			"organization_id": orgID.String(),
		})
		return nil, apperrors.Internal("Failed to verify organization")
	}

	// Check if organization belongs to user
	if uuid.UUID(org.CreatedBy.Bytes) != userID {
		logger.Warn(ctx, "Organization does not belong to user", map[string]any{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
			"created_by":      uuid.UUID(org.CreatedBy.Bytes).String(),
		})
		return nil, apperrors.Forbidden("You don't have access to this organization")
	}

	// Extract plan from metadata
	plan, ok := session.Metadata["plan"]
	if !ok {
		logger.Warn(ctx, "plan not found in session metadata, using default", map[string]any{
			"session_id": sessionID,
		})
		plan = PlanPersonal // Default fallback
	}

	// Get subscription ID if available
	subscriptionID := ""
	if session.Subscription != nil {
		subscriptionID = session.Subscription.ID
	}

	// Get customer email
	customerEmail := ""
	if session.CustomerDetails != nil {
		customerEmail = session.CustomerDetails.Email
	}

	logger.Info(ctx, "Checkout session verified successfully", map[string]any{
		"session_id":      sessionID,
		"organization_id": orgID.String(),
		"user_id":         userID.String(),
		"payment_status":  session.PaymentStatus,
	})

	return &VerifyCheckoutSessionResponse{
		Valid:          true,
		SessionID:      sessionID,
		OrganizationID: orgID.String(),
		Plan:           plan,
		PaymentStatus:  string(session.PaymentStatus),
		SubscriptionID: subscriptionID,
		CustomerEmail:  customerEmail,
		AmountTotal:    session.AmountTotal,
		Currency:       string(session.Currency),
	}, nil
}
