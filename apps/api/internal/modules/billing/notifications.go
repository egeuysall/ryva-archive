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

// sendSubscriptionCreatedEmail sends an email when a subscription is created
func (s *Service) sendSubscriptionCreatedEmail(ctx context.Context, userID uuid.UUID, userEmail, plan string, amount int64, periodEnd time.Time) {
	// Get user preferences
	userUUID := pgtype.UUID{Bytes: userID, Valid: true}
	prefsBytes, err := s.authQueries.GetUserPreferences(ctx, userUUID)
	if err != nil {
		logger.Error(ctx, "Failed to get user preferences for subscription email", err, map[string]any{
			"user_id": userID,
		})
		return
	}

	// Parse preferences from JSON bytes
	var prefs map[string]any
	if len(prefsBytes) > 0 {
		if unmarshalErr := json.Unmarshal(prefsBytes, &prefs); unmarshalErr != nil {
			logger.Error(ctx, "Failed to parse user preferences", unmarshalErr, map[string]any{
				"user_id": userID,
			})
			prefs = make(map[string]any)
		}
	} else {
		prefs = make(map[string]any)
	}

	// Format amount (Stripe amounts are in cents)
	amountDollars := float64(amount) / 100.0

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
							<h1 style="margin: 0; font-size: 24px; font-weight: 600; color: #111827;">Welcome to Ryva %s Plan! 🎉</h1>
						</td>
					</tr>

					<!-- Content -->
					<tr>
						<td style="padding: 32px;">
							<p style="margin: 0 0 16px 0; font-size: 16px; line-height: 24px; color: #374151;">
								Your subscription has been successfully activated. Thank you for choosing Ryva!
							</p>

							<!-- Subscription Details -->
							<table role="presentation" style="width: 100%%; margin: 24px 0; border: 1px solid #e5e7eb; border-radius: 6px;">
								<tr>
									<td style="padding: 16px; border-bottom: 1px solid #e5e7eb;">
										<table role="presentation" style="width: 100%%;">
											<tr>
												<td style="font-size: 14px; color: #6b7280; padding: 4px 0;">Plan</td>
												<td style="font-size: 14px; font-weight: 600; color: #111827; text-align: right; padding: 4px 0;">%s</td>
											</tr>
										</table>
									</td>
								</tr>
								<tr>
									<td style="padding: 16px; border-bottom: 1px solid #e5e7eb;">
										<table role="presentation" style="width: 100%%;">
											<tr>
												<td style="font-size: 14px; color: #6b7280; padding: 4px 0;">Amount</td>
												<td style="font-size: 14px; font-weight: 600; color: #111827; text-align: right; padding: 4px 0;">$%.2f/month</td>
											</tr>
										</table>
									</td>
								</tr>
								<tr>
									<td style="padding: 16px;">
										<table role="presentation" style="width: 100%%;">
											<tr>
												<td style="font-size: 14px; color: #6b7280; padding: 4px 0;">Next billing date</td>
												<td style="font-size: 14px; font-weight: 600; color: #111827; text-align: right; padding: 4px 0;">%s</td>
											</tr>
										</table>
									</td>
								</tr>
							</table>

							<p style="margin: 24px 0 16px 0; font-size: 16px; line-height: 24px; color: #374151;">
								You can manage your subscription, update payment methods, or view invoices anytime from your billing dashboard.
							</p>

							<!-- CTA Button -->
							<table role="presentation" style="margin: 24px 0;">
								<tr>
									<td style="text-align: center;">
										<a href="https://ryva.dev/app/settings/billing" style="display: inline-block; padding: 12px 24px; background-color: #2563eb; color: #ffffff; text-decoration: none; border-radius: 6px; font-size: 14px; font-weight: 500;">
											View Billing Dashboard
										</a>
									</td>
								</tr>
							</table>

							<p style="margin: 24px 0 0 0; font-size: 14px; line-height: 20px; color: #6b7280;">
								If you have any questions, feel free to reply to this email or contact our support team.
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
`, plan, plan, amountDollars, periodEnd.Format("January 2, 2006"), time.Now().Year())

	// Send notification
	err = s.notificationSvc.SendNotification(ctx, email.NotificationRequest{
		To:              userEmail,
		Subject:         fmt.Sprintf("Welcome to Ryva %s Plan!", plan),
		HTMLContent:     htmlContent,
		Type:            email.NotificationTypeBilling,
		UserPreferences: prefs,
	})

	if err != nil {
		logger.Error(ctx, "Failed to send subscription created email", err, map[string]any{
			"user_id": userID,
			"email":   userEmail,
		})
	} else {
		logger.Info(ctx, "Subscription created email sent", map[string]any{
			"user_id": userID,
			"email":   userEmail,
			"plan":    plan,
		})
	}
}

// sendSubscriptionCancelledEmail sends an email when a subscription is canceled
func (s *Service) sendSubscriptionCancelledEmail(ctx context.Context, userID uuid.UUID, userEmail, plan string, periodEnd time.Time) {
	userUUID := pgtype.UUID{Bytes: userID, Valid: true}
	prefsBytes, err := s.authQueries.GetUserPreferences(ctx, userUUID)
	if err != nil {
		logger.Error(ctx, "Failed to get user preferences for cancellation email", err, map[string]any{
			"user_id": userID,
		})
		return
	}

	// Parse preferences from JSON bytes
	var prefs map[string]any
	if len(prefsBytes) > 0 {
		if unmarshalErr := json.Unmarshal(prefsBytes, &prefs); unmarshalErr != nil {
			logger.Error(ctx, "Failed to parse user preferences", unmarshalErr, map[string]any{
				"user_id": userID,
			})
			prefs = make(map[string]any)
		}
	} else {
		prefs = make(map[string]any)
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
					<tr>
						<td style="padding: 32px 32px 24px 32px; text-align: center; border-bottom: 1px solid #e5e7eb;">
							<h1 style="margin: 0; font-size: 24px; font-weight: 600; color: #111827;">Subscription Canceled</h1>
						</td>
					</tr>

					<tr>
						<td style="padding: 32px;">
							<p style="margin: 0 0 16px 0; font-size: 16px; line-height: 24px; color: #374151;">
								Your Ryva %s subscription has been canceled. We're sorry to see you go!
							</p>

							<div style="margin: 24px 0; padding: 16px; background-color: #fef3c7; border-left: 4px solid #f59e0b; border-radius: 6px;">
								<p style="margin: 0; font-size: 14px; line-height: 20px; color: #92400e;">
									<strong>Access until %s</strong><br>
									You'll continue to have access to all %s features until your current billing period ends.
								</p>
							</div>

							<p style="margin: 24px 0 16px 0; font-size: 16px; line-height: 24px; color: #374151;">
								If you change your mind, you can reactivate your subscription at any time before %s.
							</p>

							<table role="presentation" style="margin: 24px 0;">
								<tr>
									<td style="text-align: center;">
										<a href="https://ryva.dev/app/settings/billing" style="display: inline-block; padding: 12px 24px; background-color: #2563eb; color: #ffffff; text-decoration: none; border-radius: 6px; font-size: 14px; font-weight: 500;">
											Reactivate Subscription
										</a>
									</td>
								</tr>
							</table>

							<p style="margin: 24px 0 0 0; font-size: 14px; line-height: 20px; color: #6b7280;">
								We'd love to hear your feedback. Please reply to this email and let us know how we can improve.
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
`, plan, periodEnd.Format("January 2, 2006"), plan, periodEnd.Format("January 2, 2006"), time.Now().Year())

	err = s.notificationSvc.SendNotification(ctx, email.NotificationRequest{
		To:              userEmail,
		Subject:         "Your Ryva subscription has been canceled",
		HTMLContent:     htmlContent,
		Type:            email.NotificationTypeBilling,
		UserPreferences: prefs,
	})

	if err != nil {
		logger.Error(ctx, "Failed to send subscription canceled email", err, map[string]any{
			"user_id": userID,
			"email":   userEmail,
		})
	}
}

// sendPaymentFailedEmail sends an email when a payment fails
func (s *Service) sendPaymentFailedEmail(ctx context.Context, userID uuid.UUID, userEmail, plan string, amount int64, nextRetry time.Time) {
	userUUID := pgtype.UUID{Bytes: userID, Valid: true}
	prefsBytes, err := s.authQueries.GetUserPreferences(ctx, userUUID)
	if err != nil {
		logger.Error(ctx, "Failed to get user preferences for payment failed email", err, map[string]any{
			"user_id": userID,
		})
		return
	}

	// Parse preferences from JSON bytes
	var prefs map[string]any
	if len(prefsBytes) > 0 {
		if unmarshalErr := json.Unmarshal(prefsBytes, &prefs); unmarshalErr != nil {
			logger.Error(ctx, "Failed to parse user preferences", unmarshalErr, map[string]any{
				"user_id": userID,
			})
			prefs = make(map[string]any)
		}
	} else {
		prefs = make(map[string]any)
	}

	amountDollars := float64(amount) / 100.0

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
`, amountDollars, plan, nextRetry.Format("January 2, 2006"), time.Now().Year())

	err = s.notificationSvc.SendNotification(ctx, email.NotificationRequest{
		To:              userEmail,
		Subject:         "Payment failed for your Ryva subscription",
		HTMLContent:     htmlContent,
		Type:            email.NotificationTypeBilling,
		UserPreferences: prefs,
	})

	if err != nil {
		logger.Error(ctx, "Failed to send payment failed email", err, map[string]any{
			"user_id": userID,
			"email":   userEmail,
		})
	}
}

// sendUpcomingRenewalEmail sends an email reminder before subscription renewal
// sendUpcomingRenewalEmail is reserved for future use
// nolint:unused
func (s *Service) sendUpcomingRenewalEmail(ctx context.Context, userID uuid.UUID, userEmail, plan string, amount int64, renewalDate time.Time) {
	userUUID := pgtype.UUID{Bytes: userID, Valid: true}
	prefsBytes, err := s.authQueries.GetUserPreferences(ctx, userUUID)
	if err != nil {
		logger.Error(ctx, "Failed to get user preferences for renewal reminder email", err, map[string]any{
			"user_id": userID,
		})
		return
	}

	// Parse preferences from JSON bytes
	var prefs map[string]any
	if len(prefsBytes) > 0 {
		if unmarshalErr := json.Unmarshal(prefsBytes, &prefs); unmarshalErr != nil {
			logger.Error(ctx, "Failed to parse user preferences", unmarshalErr, map[string]any{
				"user_id": userID,
			})
			prefs = make(map[string]any)
		}
	} else {
		prefs = make(map[string]any)
	}

	amountDollars := float64(amount) / 100.0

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
							<h1 style="margin: 0; font-size: 24px; font-weight: 600; color: #111827;">Subscription Renewal Reminder</h1>
						</td>
					</tr>

					<tr>
						<td style="padding: 32px;">
							<p style="margin: 0 0 16px 0; font-size: 16px; line-height: 24px; color: #374151;">
								Your Ryva %s subscription will automatically renew in 3 days.
							</p>

							<table role="presentation" style="width: 100%%; margin: 24px 0; border: 1px solid #e5e7eb; border-radius: 6px;">
								<tr>
									<td style="padding: 16px; border-bottom: 1px solid #e5e7eb;">
										<table role="presentation" style="width: 100%%;">
											<tr>
												<td style="font-size: 14px; color: #6b7280; padding: 4px 0;">Renewal Date</td>
												<td style="font-size: 14px; font-weight: 600; color: #111827; text-align: right; padding: 4px 0;">%s</td>
											</tr>
										</table>
									</td>
								</tr>
								<tr>
									<td style="padding: 16px;">
										<table role="presentation" style="width: 100%%;">
											<tr>
												<td style="font-size: 14px; color: #6b7280; padding: 4px 0;">Amount</td>
												<td style="font-size: 14px; font-weight: 600; color: #111827; text-align: right; padding: 4px 0;">$%.2f</td>
											</tr>
										</table>
									</td>
								</tr>
							</table>

							<p style="margin: 24px 0 16px 0; font-size: 16px; line-height: 24px; color: #374151;">
								No action is required. Your payment method will be charged automatically. You can manage your subscription or update your payment method anytime.
							</p>

							<table role="presentation" style="margin: 24px 0;">
								<tr>
									<td style="text-align: center;">
										<a href="https://ryva.dev/app/settings/billing" style="display: inline-block; padding: 12px 24px; background-color: #2563eb; color: #ffffff; text-decoration: none; border-radius: 6px; font-size: 14px; font-weight: 500;">
											Manage Subscription
										</a>
									</td>
								</tr>
							</table>

							<p style="margin: 24px 0 0 0; font-size: 14px; line-height: 20px; color: #6b7280;">
								Want to cancel? You can do so anytime before the renewal date.
							</p>
						</td>
					</tr>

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
`, plan, renewalDate.Format("January 2, 2006"), amountDollars, time.Now().Year())

	err = s.notificationSvc.SendNotification(ctx, email.NotificationRequest{
		To:              userEmail,
		Subject:         "Your Ryva subscription renews in 3 days",
		HTMLContent:     htmlContent,
		Type:            email.NotificationTypeBilling,
		UserPreferences: prefs,
	})

	if err != nil {
		logger.Error(ctx, "Failed to send upcoming renewal email", err, map[string]any{
			"user_id": userID,
			"email":   userEmail,
		})
	}
}

// sendPlanChangedEmail sends an email when a subscription plan is changed
// sendPlanChangedEmail is reserved for future use
// nolint:unused
func (s *Service) sendPlanChangedEmail(ctx context.Context, userID uuid.UUID, userEmail, oldPlan, newPlan string, newAmount int64, nextBillingDate time.Time) {
	// Get user preferences
	userUUID := pgtype.UUID{Bytes: userID, Valid: true}
	prefsBytes, err := s.authQueries.GetUserPreferences(ctx, userUUID)
	if err != nil {
		logger.Error(ctx, "Failed to get user preferences for plan change email", err, map[string]any{
			"user_id": userID,
		})
		return
	}

	// Parse preferences from JSON bytes
	var prefs map[string]any
	if len(prefsBytes) > 0 {
		if unmarshalErr := json.Unmarshal(prefsBytes, &prefs); unmarshalErr != nil {
			logger.Error(ctx, "Failed to parse user preferences", unmarshalErr, map[string]any{
				"user_id": userID,
			})
			prefs = make(map[string]any)
		}
	} else {
		prefs = make(map[string]any)
	}

	// Format amount (Stripe amounts are in cents)
	amountDollars := float64(newAmount) / 100.0

	// Determine if upgrade or downgrade
	changeType := "changed"
	changeEmoji := "🔄"
	if (oldPlan == PlanPersonal && newPlan == PlanTeam) || (oldPlan == "free" && (newPlan == PlanPersonal || newPlan == PlanTeam)) {
		changeType = "upgraded"
		changeEmoji = "⬆️"
	} else if (newPlan == PlanPersonal && oldPlan == PlanTeam) || (newPlan == "free" && (oldPlan == PlanPersonal || oldPlan == PlanTeam)) {
		changeType = "downgraded"
		changeEmoji = "⬇️"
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
							<h1 style="margin: 0; font-size: 24px; font-weight: 600; color: #111827;">Plan %s %s</h1>
						</td>
					</tr>

					<!-- Content -->
					<tr>
						<td style="padding: 32px;">
							<p style="margin: 0 0 16px 0; font-size: 16px; line-height: 24px; color: #374151;">
								Your subscription plan has been successfully %s.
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
									<td style="padding: 16px; border-bottom: 1px solid #e5e7eb;">
										<table role="presentation" style="width: 100%%;">
											<tr>
												<td style="font-size: 14px; color: #6b7280; padding: 4px 0;">New Plan</td>
												<td style="font-size: 14px; font-weight: 600; color: #2563eb; text-align: right; padding: 4px 0; text-transform: capitalize;">%s</td>
											</tr>
										</table>
									</td>
								</tr>
								<tr>
									<td style="padding: 16px; border-bottom: 1px solid #e5e7eb;">
										<table role="presentation" style="width: 100%%;">
											<tr>
												<td style="font-size: 14px; color: #6b7280; padding: 4px 0;">New Amount</td>
												<td style="font-size: 14px; font-weight: 600; color: #111827; text-align: right; padding: 4px 0;">$%.2f/month</td>
											</tr>
										</table>
									</td>
								</tr>
								<tr>
									<td style="padding: 16px;">
										<table role="presentation" style="width: 100%%;">
											<tr>
												<td style="font-size: 14px; color: #6b7280; padding: 4px 0;">Next billing date</td>
												<td style="font-size: 14px; font-weight: 600; color: #111827; text-align: right; padding: 4px 0;">%s</td>
											</tr>
										</table>
									</td>
								</tr>
							</table>

							<p style="margin: 24px 0 16px 0; font-size: 16px; line-height: 24px; color: #374151;">
								Your new plan is now active and will be reflected in your next billing cycle.
							</p>

							<!-- CTA Button -->
							<table role="presentation" style="margin: 24px 0;">
								<tr>
									<td style="text-align: center;">
										<a href="https://ryva.dev/app/settings/billing" style="display: inline-block; padding: 12px 24px; background-color: #2563eb; color: #ffffff; text-decoration: none; border-radius: 6px; font-size: 14px; font-weight: 500;">
											View Billing Details
										</a>
									</td>
								</tr>
							</table>

							<p style="margin: 24px 0 0 0; font-size: 14px; line-height: 20px; color: #6b7280;">
								If you have any questions about your plan change, feel free to contact our support team.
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
`, changeEmoji, changeType, changeType, oldPlan, newPlan, amountDollars, nextBillingDate.Format("January 2, 2006"), time.Now().Year())

	// Send notification
	err = s.notificationSvc.SendNotification(ctx, email.NotificationRequest{
		To:              userEmail,
		Subject:         fmt.Sprintf("Your Ryva plan has been %s to %s", changeType, newPlan),
		HTMLContent:     htmlContent,
		Type:            email.NotificationTypeBilling,
		UserPreferences: prefs,
	})

	if err != nil {
		logger.Error(ctx, "Failed to send plan change email", err, map[string]any{
			"user_id":  userID,
			"email":    userEmail,
			"old_plan": oldPlan,
			"new_plan": newPlan,
		})
	} else {
		logger.Info(ctx, "Plan change email sent", map[string]any{
			"user_id":  userID,
			"email":    userEmail,
			"old_plan": oldPlan,
			"new_plan": newPlan,
		})
	}
}
