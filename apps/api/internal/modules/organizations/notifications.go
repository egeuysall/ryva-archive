package organizations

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

// sendInvitationEmail sends an email when a user is invited to an organization
func (s *Service) sendInvitationEmail(ctx context.Context, invitationID uuid.UUID, inviteeEmail, orgName, role, inviterName string, expiresAt time.Time) {
	// For invitations, we try to get the invitee's preferences if they exist
	// If they don't exist (new user), we use default preferences
	var prefs map[string]any

	inviteeUser, err := s.authQueries.GetUserByEmail(ctx, inviteeEmail)
	if err == nil {
		// User exists, get their preferences
		prefsBytes := inviteeUser.Preferences
		if len(prefsBytes) > 0 {
			if unmarshalErr := json.Unmarshal(prefsBytes, &prefs); unmarshalErr != nil {
				logger.Warn(ctx, "Failed to parse invitee preferences", map[string]any{
					"email": inviteeEmail,
					"error": unmarshalErr.Error(),
				})
				prefs = getDefaultPreferences()
			}
		} else {
			prefs = getDefaultPreferences()
		}
	} else {
		// User doesn't exist yet, use defaults
		prefs = getDefaultPreferences()
	}

	// Format expiration date
	expiresIn := time.Until(expiresAt)
	daysUntilExpiry := int(expiresIn.Hours() / 24)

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
							<h1 style="margin: 0; font-size: 24px; font-weight: 600; color: #111827;">You're invited to join %s! 🎉</h1>
						</td>
					</tr>

					<!-- Content -->
					<tr>
						<td style="padding: 32px;">
							<p style="margin: 0 0 16px 0; font-size: 16px; line-height: 24px; color: #374151;">
								<strong>%s</strong> has invited you to join their organization on Ryva.
							</p>

							<!-- Invitation Details -->
							<table role="presentation" style="width: 100%%; margin: 24px 0; border: 1px solid #e5e7eb; border-radius: 6px;">
								<tr>
									<td style="padding: 16px; border-bottom: 1px solid #e5e7eb;">
										<table role="presentation" style="width: 100%%;">
											<tr>
												<td style="font-size: 14px; color: #6b7280; padding: 4px 0;">Organization</td>
												<td style="font-size: 14px; font-weight: 600; color: #111827; text-align: right; padding: 4px 0;">%s</td>
											</tr>
										</table>
									</td>
								</tr>
								<tr>
									<td style="padding: 16px; border-bottom: 1px solid #e5e7eb;">
										<table role="presentation" style="width: 100%%;">
											<tr>
												<td style="font-size: 14px; color: #6b7280; padding: 4px 0;">Role</td>
												<td style="font-size: 14px; font-weight: 600; color: #111827; text-align: right; padding: 4px 0; text-transform: capitalize;">%s</td>
											</tr>
										</table>
									</td>
								</tr>
								<tr>
									<td style="padding: 16px;">
										<table role="presentation" style="width: 100%%;">
											<tr>
												<td style="font-size: 14px; color: #6b7280; padding: 4px 0;">Expires in</td>
												<td style="font-size: 14px; font-weight: 600; color: #111827; text-align: right; padding: 4px 0;">%d days</td>
											</tr>
										</table>
									</td>
								</tr>
							</table>

							<p style="margin: 24px 0 16px 0; font-size: 16px; line-height: 24px; color: #374151;">
								Click the button below to accept the invitation and start collaborating with the team.
							</p>

							<!-- CTA Buttons -->
							<table role="presentation" style="margin: 24px 0;">
								<tr>
									<td style="text-align: center; padding-bottom: 12px;">
										<a href="https://app.ryva.io/app/invitations/%s/accept" style="display: inline-block; padding: 12px 32px; background-color: #2563eb; color: #ffffff; text-decoration: none; border-radius: 6px; font-size: 14px; font-weight: 500;">
											Accept Invitation
										</a>
									</td>
								</tr>
								<tr>
									<td style="text-align: center;">
										<a href="https://app.ryva.io/app/invitations/%s/decline" style="display: inline-block; padding: 12px 32px; background-color: #f3f4f6; color: #374151; text-decoration: none; border-radius: 6px; font-size: 14px; font-weight: 500;">
											Decline
										</a>
									</td>
								</tr>
							</table>

							<p style="margin: 24px 0 0 0; font-size: 14px; line-height: 20px; color: #6b7280;">
								If you weren't expecting this invitation, you can safely ignore this email.
							</p>
						</td>
					</tr>

					<!-- Footer -->
					<tr>
						<td style="padding: 24px 32px; border-top: 1px solid #e5e7eb; text-align: center;">
							<p style="margin: 0; font-size: 12px; color: #9ca3af;">
								© %d Ryva. All rights reserved.<br>
								<a href="https://app.ryva.io/app/settings/preferences" style="color: #2563eb; text-decoration: none;">Notification Preferences</a>
							</p>
						</td>
					</tr>
				</table>
			</td>
		</tr>
	</table>
</body>
</html>
`, orgName, inviterName, orgName, role, daysUntilExpiry, invitationID.String(), invitationID.String(), time.Now().Year())

	// Send notification - use invitation type (always sent)
	err = s.notificationSvc.SendNotification(ctx, email.NotificationRequest{
		To:              inviteeEmail,
		Subject:         fmt.Sprintf("You've been invited to join %s on Ryva", orgName),
		HTMLContent:     htmlContent,
		Type:            email.NotificationTypeInvitation,
		UserPreferences: prefs,
	})

	if err != nil {
		logger.Error(ctx, "Failed to send invitation email", err, map[string]any{
			"invitation_id": invitationID.String(),
			"email":         inviteeEmail,
			"organization":  orgName,
		})
	} else {
		logger.Info(ctx, "Invitation email sent", map[string]any{
			"invitation_id": invitationID.String(),
			"email":         inviteeEmail,
			"organization":  orgName,
		})
	}
}

// sendInvitationAcceptedEmail notifies the organization owner when someone accepts an invitation
func (s *Service) sendInvitationAcceptedEmail(ctx context.Context, ownerID uuid.UUID, ownerEmail, newMemberName, newMemberEmail, orgName, role string) {
	// Get owner preferences
	ownerUUID := pgtype.UUID{Bytes: ownerID, Valid: true}
	prefsBytes, err := s.authQueries.GetUserPreferences(ctx, ownerUUID)
	if err != nil {
		logger.Error(ctx, "Failed to get owner preferences for invitation accepted email", err, map[string]any{
			"owner_id": ownerID,
		})
		return
	}

	// Parse preferences from JSON bytes
	var prefs map[string]any
	if len(prefsBytes) > 0 {
		if unmarshalErr := json.Unmarshal(prefsBytes, &prefs); unmarshalErr != nil {
			logger.Error(ctx, "Failed to parse owner preferences", unmarshalErr, map[string]any{
				"owner_id": ownerID,
			})
			prefs = getDefaultPreferences()
		}
	} else {
		prefs = getDefaultPreferences()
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
							<h1 style="margin: 0; font-size: 24px; font-weight: 600; color: #111827;">New Team Member Joined! 👋</h1>
						</td>
					</tr>

					<!-- Content -->
					<tr>
						<td style="padding: 32px;">
							<p style="margin: 0 0 16px 0; font-size: 16px; line-height: 24px; color: #374151;">
								Great news! <strong>%s</strong> has accepted your invitation and joined <strong>%s</strong>.
							</p>

							<!-- Member Details -->
							<table role="presentation" style="width: 100%%; margin: 24px 0; border: 1px solid #e5e7eb; border-radius: 6px;">
								<tr>
									<td style="padding: 16px; border-bottom: 1px solid #e5e7eb;">
										<table role="presentation" style="width: 100%%;">
											<tr>
												<td style="font-size: 14px; color: #6b7280; padding: 4px 0;">Name</td>
												<td style="font-size: 14px; font-weight: 600; color: #111827; text-align: right; padding: 4px 0;">%s</td>
											</tr>
										</table>
									</td>
								</tr>
								<tr>
									<td style="padding: 16px; border-bottom: 1px solid #e5e7eb;">
										<table role="presentation" style="width: 100%%;">
											<tr>
												<td style="font-size: 14px; color: #6b7280; padding: 4px 0;">Email</td>
												<td style="font-size: 14px; font-weight: 600; color: #111827; text-align: right; padding: 4px 0;">%s</td>
											</tr>
										</table>
									</td>
								</tr>
								<tr>
									<td style="padding: 16px;">
										<table role="presentation" style="width: 100%%;">
											<tr>
												<td style="font-size: 14px; color: #6b7280; padding: 4px 0;">Role</td>
												<td style="font-size: 14px; font-weight: 600; color: #111827; text-align: right; padding: 4px 0; text-transform: capitalize;">%s</td>
											</tr>
										</table>
									</td>
								</tr>
							</table>

							<p style="margin: 24px 0 16px 0; font-size: 16px; line-height: 24px; color: #374151;">
								You can view and manage your team members from your organization settings.
							</p>

							<!-- CTA Button -->
							<table role="presentation" style="margin: 24px 0;">
								<tr>
									<td style="text-align: center;">
										<a href="https://app.ryva.io/app/settings/organizations" style="display: inline-block; padding: 12px 24px; background-color: #2563eb; color: #ffffff; text-decoration: none; border-radius: 6px; font-size: 14px; font-weight: 500;">
											View Team
										</a>
									</td>
								</tr>
							</table>
						</td>
					</tr>

					<!-- Footer -->
					<tr>
						<td style="padding: 24px 32px; border-top: 1px solid #e5e7eb; text-align: center;">
							<p style="margin: 0; font-size: 12px; color: #9ca3af;">
								© %d Ryva. All rights reserved.<br>
								<a href="https://app.ryva.io/app/settings/preferences" style="color: #2563eb; text-decoration: none;">Notification Preferences</a>
							</p>
						</td>
					</tr>
				</table>
			</td>
		</tr>
	</table>
</body>
</html>
`, newMemberName, orgName, newMemberName, newMemberEmail, role, time.Now().Year())

	// Send notification
	err = s.notificationSvc.SendNotification(ctx, email.NotificationRequest{
		To:              ownerEmail,
		Subject:         fmt.Sprintf("%s joined %s", newMemberName, orgName),
		HTMLContent:     htmlContent,
		Type:            email.NotificationTypeTeamActivity,
		UserPreferences: prefs,
	})

	if err != nil {
		logger.Error(ctx, "Failed to send invitation accepted email", err, map[string]any{
			"owner_id":         ownerID,
			"owner_email":      ownerEmail,
			"new_member_email": newMemberEmail,
		})
	} else {
		logger.Info(ctx, "Invitation accepted email sent", map[string]any{
			"owner_id":         ownerID,
			"new_member_email": newMemberEmail,
		})
	}
}

// sendOrganizationDeletedEmail sends a confirmation email when an organization is deleted
func (s *Service) sendOrganizationDeletedEmail(ctx context.Context, ownerID uuid.UUID, ownerEmail, orgName string) {
	// Get owner preferences
	ownerUUID := pgtype.UUID{Bytes: ownerID, Valid: true}
	prefsBytes, err := s.authQueries.GetUserPreferences(ctx, ownerUUID)
	if err != nil {
		logger.Error(ctx, "Failed to get owner preferences for org deletion email", err, map[string]any{
			"owner_id": ownerID,
		})
		return
	}

	// Parse preferences from JSON bytes
	var prefs map[string]any
	if len(prefsBytes) > 0 {
		if unmarshalErr := json.Unmarshal(prefsBytes, &prefs); unmarshalErr != nil {
			logger.Error(ctx, "Failed to parse owner preferences", unmarshalErr, map[string]any{
				"owner_id": ownerID,
			})
			prefs = getDefaultPreferences()
		}
	} else {
		prefs = getDefaultPreferences()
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
							<h1 style="margin: 0; font-size: 24px; font-weight: 600; color: #111827;">Organization Deleted</h1>
						</td>
					</tr>

					<!-- Content -->
					<tr>
						<td style="padding: 32px;">
							<p style="margin: 0 0 16px 0; font-size: 16px; line-height: 24px; color: #374151;">
								Your organization <strong>%s</strong> has been successfully deleted.
							</p>

							<!-- Info Box -->
							<div style="margin: 24px 0; padding: 16px; background-color: #fef3c7; border-left: 4px solid #f59e0b; border-radius: 4px;">
								<p style="margin: 0; font-size: 14px; line-height: 20px; color: #92400e;">
									<strong>What happens next:</strong><br>
									• All organization data has been removed<br>
									• Team members no longer have access<br>
									• Active subscriptions have been canceled<br>
									• You will not be charged further
								</p>
							</div>

							<p style="margin: 24px 0 16px 0; font-size: 16px; line-height: 24px; color: #374151;">
								If you deleted this organization by mistake, you can create a new organization at any time. However, the data from this organization cannot be recovered.
							</p>

							<!-- CTA Button -->
							<table role="presentation" style="margin: 24px 0;">
								<tr>
									<td style="text-align: center;">
										<a href="https://app.ryva.io/app/settings/organizations" style="display: inline-block; padding: 12px 24px; background-color: #2563eb; color: #ffffff; text-decoration: none; border-radius: 6px; font-size: 14px; font-weight: 500;">
											View Organizations
										</a>
									</td>
								</tr>
							</table>

							<p style="margin: 24px 0 0 0; font-size: 14px; line-height: 20px; color: #6b7280;">
								If you have any questions or concerns, please don't hesitate to contact our support team.
							</p>
						</td>
					</tr>

					<!-- Footer -->
					<tr>
						<td style="padding: 24px 32px; border-top: 1px solid #e5e7eb; text-align: center;">
							<p style="margin: 0; font-size: 12px; color: #9ca3af;">
								© %d Ryva. All rights reserved.<br>
								<a href="https://app.ryva.io/app/settings/preferences" style="color: #2563eb; text-decoration: none;">Notification Preferences</a>
							</p>
						</td>
					</tr>
				</table>
			</td>
		</tr>
	</table>
</body>
</html>
`, orgName, time.Now().Year())

	// Send notification - use billing type since this is org deletion with potential billing implications
	err = s.notificationSvc.SendNotification(ctx, email.NotificationRequest{
		To:              ownerEmail,
		Subject:         fmt.Sprintf("Organization %s has been deleted", orgName),
		HTMLContent:     htmlContent,
		Type:            email.NotificationTypeBilling,
		UserPreferences: prefs,
	})

	if err != nil {
		logger.Error(ctx, "Failed to send organization deleted email", err, map[string]any{
			"owner_id":    ownerID,
			"owner_email": ownerEmail,
			"org_name":    orgName,
		})
	} else {
		logger.Info(ctx, "Organization deleted email sent", map[string]any{
			"owner_id":    ownerID,
			"owner_email": ownerEmail,
			"org_name":    orgName,
		})
	}
}

// getDefaultPreferences returns default notification preferences
func getDefaultPreferences() map[string]any {
	return map[string]any{
		"notifications": map[string]any{
			"email_billing":        true,
			"email_invitation":     true,
			"email_team_activity":  false, // Disabled by default for now
			"email_product_update": false, // Disabled by default for now
			"email_marketing":      false,
		},
	}
}

// getUserPreferencesWithDefault fetches user preferences with fallback to defaults
func (s *Service) getUserPreferencesWithDefault(ctx context.Context, userID uuid.UUID) map[string]any {
	userUUID := pgtype.UUID{Bytes: userID, Valid: true}
	prefsBytes, err := s.authQueries.GetUserPreferences(ctx, userUUID)
	if err != nil {
		logger.Warn(ctx, "Failed to get user preferences, using defaults", map[string]any{
			"user_id": userID,
			"error":   err.Error(),
		})
		return getDefaultPreferences()
	}

	var prefs map[string]any
	if len(prefsBytes) > 0 {
		if unmarshalErr := json.Unmarshal(prefsBytes, &prefs); unmarshalErr != nil {
			logger.Warn(ctx, "Failed to parse user preferences, using defaults", map[string]any{
				"user_id": userID,
				"error":   unmarshalErr.Error(),
			})
			return getDefaultPreferences()
		}
		return prefs
	}

	return getDefaultPreferences()
}
