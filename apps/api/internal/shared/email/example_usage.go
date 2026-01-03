// Package email provides example usage for sending notification emails with preference checking
package email

import (
	"context"
	"fmt"

	"github.com/egeuysall/ryva/internal/config"
)

// This file contains example usage patterns for the email notification system.
// These examples show how to send emails that respect user preferences.

// ExampleSendBillingNotification demonstrates sending a billing notification
func ExampleSendBillingNotification() {
	// 1. Initialize email client (typically done at app startup)
	cfg := config.EmailConfig{
		APIKey:     "re_xxx",
		AudienceID: "aud_xxx",
		FromEmail:  "noreply@ryva.dev",
		FromName:   "Ryva",
	}
	client := NewClient(Config{
		APIKey:     cfg.APIKey,
		AudienceID: cfg.AudienceID,
		FromEmail:  cfg.FromEmail,
		FromName:   cfg.FromName,
	})
	notifService := NewNotificationService(client)

	// 2. Get user preferences (from database)
	userPreferences := map[string]any{
		"notifications": map[string]any{
			"email_billing":         true,
			"email_team_activity":   true,
			"email_product_updates": true,
			"email_marketing":       false,
			"email_frequency":       "realtime",
		},
	}

	// 3. Send notification
	ctx := context.Background()
	err := notifService.SendNotification(ctx, NotificationRequest{
		To:      "user@example.com",
		Subject: "Payment Receipt - Invoice #12345",
		HTMLContent: `
			<h1>Payment Received</h1>
			<p>Thank you for your payment of $29.00</p>
			<p>Invoice #12345 has been paid.</p>
		`,
		Type:            NotificationTypeBilling,
		UserPreferences: userPreferences,
	})
	if err != nil {
		fmt.Printf("Failed to send billing notification: %v\n", err)
	}
}

// ExampleSendTeamActivityNotification demonstrates sending a team activity notification
func ExampleSendTeamActivityNotification() {
	client := NewClient(Config{
		APIKey:     "re_xxx",
		AudienceID: "aud_xxx",
		FromEmail:  "noreply@ryva.dev",
		FromName:   "Ryva",
	})
	notifService := NewNotificationService(client)

	userPreferences := map[string]any{
		"notifications": map[string]any{
			"email_billing":         true,
			"email_team_activity":   true,
			"email_product_updates": true,
			"email_marketing":       false,
			"email_frequency":       "realtime",
		},
	}

	ctx := context.Background()
	err := notifService.SendNotification(ctx, NotificationRequest{
		To:      "user@example.com",
		Subject: "New Team Member Joined",
		HTMLContent: `
			<h1>Team Update</h1>
			<p>Jane Doe has joined your organization "Acme Corp".</p>
			<p>Role: Member</p>
		`,
		Type:            NotificationTypeTeamActivity,
		UserPreferences: userPreferences,
	})
	if err != nil {
		fmt.Printf("Failed to send team notification: %v\n", err)
	}
}

// ExampleSendProductUpdateNotification demonstrates sending a product update
func ExampleSendProductUpdateNotification() {
	client := NewClient(Config{
		APIKey:     "re_xxx",
		AudienceID: "aud_xxx",
		FromEmail:  "noreply@ryva.dev",
		FromName:   "Ryva",
	})
	notifService := NewNotificationService(client)

	userPreferences := map[string]any{
		"notifications": map[string]any{
			"email_billing":         true,
			"email_team_activity":   true,
			"email_product_updates": true,
			"email_marketing":       false,
			"email_frequency":       "realtime",
		},
	}

	ctx := context.Background()
	err := notifService.SendNotification(ctx, NotificationRequest{
		To:      "user@example.com",
		Subject: "New Feature: Dark Mode is Here!",
		HTMLContent: `
			<h1>New Feature Release</h1>
			<p>We're excited to announce dark mode support!</p>
			<p>Check out the new theme in your settings.</p>
		`,
		Type:            NotificationTypeProductUpdate,
		UserPreferences: userPreferences,
	})
	if err != nil {
		fmt.Printf("Failed to send product update: %v\n", err)
	}
}

// ExampleSendMarketingEmail demonstrates sending a marketing email
func ExampleSendMarketingEmail() {
	client := NewClient(Config{
		APIKey:     "re_xxx",
		AudienceID: "aud_xxx",
		FromEmail:  "noreply@ryva.dev",
		FromName:   "Ryva",
	})
	notifService := NewNotificationService(client)

	userPreferences := map[string]any{
		"notifications": map[string]any{
			"email_billing":         true,
			"email_team_activity":   true,
			"email_product_updates": true,
			"email_marketing":       true, // User opted in
			"email_frequency":       "realtime",
		},
	}

	ctx := context.Background()
	err := notifService.SendNotification(ctx, NotificationRequest{
		To:      "user@example.com",
		Subject: "Pro Tips: Getting the Most Out of Ryva",
		HTMLContent: `
			<h1>Weekly Tips & Tricks</h1>
			<p>Here are some pro tips to boost your productivity...</p>
		`,
		Type:            NotificationTypeMarketing,
		UserPreferences: userPreferences,
	})
	if err != nil {
		fmt.Printf("Failed to send marketing email: %v\n", err)
	}
}

// ExampleIntegrationWithStripeWebhook shows how to integrate with Stripe webhooks
func ExampleIntegrationWithStripeWebhook() {
	// This example shows how to send billing notifications when Stripe events occur

	/*
		// In your Stripe webhook handler (e.g., billing/service.go):

		import (
			"github.com/egeuysall/ryva/internal/shared/email"
		)

		// In the service struct:
		type Service struct {
			repo         RepositoryInterface
			stripe       *stripe.Client
			emailService *email.NotificationService
		}

		// When invoice payment succeeds:
		func (s *Service) HandleInvoicePaymentSucceeded(ctx context.Context, invoice *stripe.Invoice) error {
			// Get user preferences
			user, err := s.getUserByStripeCustomerID(ctx, invoice.Customer.ID)
			if err != nil {
				return err
			}

			// Send email if user has billing notifications enabled
			err = s.emailService.SendNotification(ctx, email.NotificationRequest{
				To:      user.Email,
				Subject: fmt.Sprintf("Payment Receipt - Invoice #%s", invoice.Number),
				HTMLContent: s.generateInvoiceHTML(invoice),
				Type:            email.NotificationTypeBilling,
				UserPreferences: user.Preferences,
			})
			if err != nil {
				// Log error but don't fail the webhook
				logger.Error(ctx, "Failed to send invoice email", err, nil)
			}

			return nil
		}

		// When payment fails:
		func (s *Service) HandleInvoicePaymentFailed(ctx context.Context, invoice *stripe.Invoice) error {
			user, err := s.getUserByStripeCustomerID(ctx, invoice.Customer.ID)
			if err != nil {
				return err
			}

			// This is critical, so we check preferences but send anyway if needed
			err = s.emailService.SendNotification(ctx, email.NotificationRequest{
				To:      user.Email,
				Subject: "Payment Failed - Action Required",
				HTMLContent: s.generatePaymentFailedHTML(invoice),
				Type:            email.NotificationTypeBilling,
				UserPreferences: user.Preferences,
			})
			if err != nil {
				logger.Error(ctx, "Failed to send payment failure email", err, nil)
			}

			return nil
		}
	*/
}

// ExampleIntegrationWithOrganizationInvitations shows how to send team activity emails
func ExampleIntegrationWithOrganizationInvitations() {
	/*
		// In your organizations service (e.g., organizations/service.go):

		// When sending an invitation:
		func (s *Service) SendInvitation(ctx context.Context, req SendInvitationRequest) error {
			// ... create invitation in database ...

			// Get invitee preferences (if they're already a user)
			inviteeUser, err := s.userRepo.GetUserByEmail(ctx, req.Email)

			var userPrefs map[string]any
			if err == nil {
				userPrefs = inviteeUser.Preferences
			} else {
				// Default preferences for new users
				userPrefs = map[string]any{
					"notifications": map[string]any{
						"email_team_activity": true,
					},
				}
			}

			// Send invitation email
			err = s.emailService.SendNotification(ctx, email.NotificationRequest{
				To:      req.Email,
				Subject: fmt.Sprintf("You've been invited to join %s", req.OrganizationName),
				HTMLContent: s.generateInvitationHTML(req),
				Type:            email.NotificationTypeTeamActivity,
				UserPreferences: userPrefs,
			})
			if err != nil {
				logger.Warn(ctx, "Failed to send invitation email", map[string]any{
					"email": req.Email,
					"error": err.Error(),
				})
			}

			return nil
		}

		// When a member joins:
		func (s *Service) AcceptInvitation(ctx context.Context, token string) error {
			// ... accept invitation logic ...

			// Notify organization owners/admins
			members, err := s.repo.GetOrganizationMembers(ctx, org.ID, "owner", "admin")
			if err != nil {
				return err
			}

			for _, member := range members {
				err = s.emailService.SendNotification(ctx, email.NotificationRequest{
					To:      member.Email,
					Subject: fmt.Sprintf("%s joined your organization", newMember.Name),
					HTMLContent: s.generateMemberJoinedHTML(newMember, org),
					Type:            email.NotificationTypeTeamActivity,
					UserPreferences: member.Preferences,
				})
				if err != nil {
					logger.Warn(ctx, "Failed to send member joined notification", nil)
				}
			}

			return nil
		}
	*/
}

// ExampleCheckingEmailFrequency shows that all emails are sent immediately
func ExampleCheckingEmailFrequency() {
	// All emails are sent immediately if user has enabled that notification type
	// The NotificationService checks preferences before sending
	fmt.Println("Emails are sent immediately based on user preferences")
	fmt.Println("Check the shouldSendEmail method in notifications.go for preference logic")
}

// ExampleCompleteIntegrationPattern shows the recommended pattern
func ExampleCompleteIntegrationPattern() {
	/*
		// 1. At application startup (main.go or server initialization):

		cfg, err := config.Load()
		if err != nil {
			log.Fatal(err)
		}

		// Initialize email client
		emailClient := email.NewClient(email.Config{
			APIKey:     cfg.Email.APIKey,
			AudienceID: cfg.Email.AudienceID,
			FromEmail:  cfg.Email.FromEmail,
			FromName:   cfg.Email.FromName,
		})
		emailNotifService := email.NewNotificationService(emailClient)

		// Pass to services that need it
		billingService := billing.NewService(billingRepo, stripeClient, emailNotifService)
		orgService := organizations.NewService(orgRepo, emailNotifService)

		// 2. In your service methods, send emails with preference checking:

		func (s *BillingService) ProcessPayment(ctx context.Context, userID uuid.UUID) error {
			// ... payment processing logic ...

			// Get user with preferences
			user, err := s.userRepo.GetUserByID(ctx, userID)
			if err != nil {
				return err
			}

			// Send email (automatically respects preferences)
			err = s.emailService.SendNotification(ctx, email.NotificationRequest{
				To:              user.Email,
				Subject:         "Payment Successful",
				HTMLContent:     s.generateReceiptHTML(...),
				Type:            email.NotificationTypeBilling,
				UserPreferences: user.Preferences,
			})
			if err != nil {
				// Log but don't fail the operation
				logger.Error(ctx, "Failed to send payment email", err, nil)
			}

			return nil
		}

		// 3. For critical emails that should always send (security, password reset):
		// Just use the client directly without preference checking:

		func (s *AuthService) SendPasswordReset(ctx context.Context, email string) error {
			// Security emails bypass preferences
			return s.emailClient.SendEmail(ctx, email, "Password Reset", htmlContent)
		}
	*/
}
