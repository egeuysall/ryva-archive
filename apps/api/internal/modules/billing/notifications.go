package billing

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/egeuysall/ryva/internal/shared/email"
	"github.com/egeuysall/ryva/internal/shared/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// getUserPreferences fetches and parses user preferences
func (s *Service) getUserPreferences(ctx context.Context, userID uuid.UUID) map[string]any {
	userUUID := pgtype.UUID{Bytes: userID, Valid: true}
	prefsBytes, err := s.authQueries.GetUserPreferences(ctx, userUUID)
	if err != nil {
		logger.Error(ctx, "Failed to get user preferences", err, map[string]any{
			"user_id": userID,
		})
		return make(map[string]any)
	}

	var prefs map[string]any
	if len(prefsBytes) > 0 {
		if unmarshalErr := json.Unmarshal(prefsBytes, &prefs); unmarshalErr != nil {
			logger.Error(ctx, "Failed to parse user preferences", unmarshalErr, map[string]any{
				"user_id": userID,
			})
			return make(map[string]any)
		}
	} else {
		prefs = make(map[string]any)
	}

	return prefs
}

// sendBillingEmail is a helper that sends templated billing emails
func (s *Service) sendBillingEmail(ctx context.Context, userID uuid.UUID, userEmail, subject, htmlContent string) {
	prefs := s.getUserPreferences(ctx, userID)

	err := s.notificationSvc.SendNotification(ctx, email.NotificationRequest{
		To:              userEmail,
		Subject:         subject,
		HTMLContent:     htmlContent,
		Type:            email.NotificationTypeBilling,
		UserPreferences: prefs,
	})

	if err != nil {
		logger.Error(ctx, "Failed to send billing email", err, map[string]any{
			"user_id": userID,
			"email":   userEmail,
			"subject": subject,
		})
	}
}

// sendSubscriptionCreatedEmail sends an email when a subscription is created
func (s *Service) sendSubscriptionCreatedEmail(ctx context.Context, userID uuid.UUID, userEmail, plan string, amount int64, periodEnd time.Time) {
	htmlContent, err := s.templateRenderer.RenderSubscriptionCreated(ctx, &email.SubscriptionCreatedData{
		Plan:      plan,
		Amount:    formatAmountDollars(amount),
		PeriodEnd: periodEnd.Format("January 2, 2006"),
	})
	if err != nil {
		logger.Error(ctx, "Failed to render subscription created template", err, map[string]any{
			"user_id": userID,
		})
		return
	}

	s.sendBillingEmail(ctx, userID, userEmail, fmt.Sprintf("Welcome to Ryva %s Plan!", plan), htmlContent)

	logger.Info(ctx, "Subscription created email sent", map[string]any{
		"user_id": userID,
		"email":   userEmail,
		"plan":    plan,
	})
}

// sendSubscriptionCancelledEmail sends an email when a subscription is canceled
func (s *Service) sendSubscriptionCancelledEmail(ctx context.Context, userID uuid.UUID, userEmail, plan string, periodEnd time.Time) {
	// Render template
	htmlContent, err := s.templateRenderer.RenderSubscriptionCancelled(ctx, &email.SubscriptionCancelledData{
		Plan:      plan,
		PeriodEnd: periodEnd.Format("January 2, 2006"),
	})
	if err != nil {
		logger.Error(ctx, "Failed to render subscription canceled template", err, map[string]any{
			"user_id": userID,
		})
		return
	}

	s.sendBillingEmail(ctx, userID, userEmail, "Your Ryva subscription has been canceled", htmlContent)
}

// formatAmountDollars converts Stripe cents to dollar string
func formatAmountDollars(amountCents int64) string {
	return fmt.Sprintf("%.2f", float64(amountCents)/100.0)
}

// sendPaymentFailedEmail sends an email when a payment fails
func (s *Service) sendPaymentFailedEmail(ctx context.Context, userID uuid.UUID, userEmail, plan string, amount int64, nextRetry time.Time) {
	htmlContent, err := s.templateRenderer.RenderPaymentFailed(ctx, &email.PaymentFailedData{
		Plan:      plan,
		Amount:    formatAmountDollars(amount),
		NextRetry: nextRetry.Format("January 2, 2006"),
	})
	if err != nil {
		logger.Error(ctx, "Failed to render payment failed template", err, map[string]any{
			"user_id": userID,
		})
		return
	}

	s.sendBillingEmail(ctx, userID, userEmail, "Payment failed for your Ryva subscription", htmlContent)
}
