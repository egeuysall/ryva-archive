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

	// Render template
	htmlContent, err := s.templateRenderer.RenderInvitation(ctx, &email.InvitationData{
		InviterName:      inviterName,
		OrganizationName: orgName,
		Role:             role,
		InvitationID:     invitationID.String(),
		DaysUntilExpiry:  daysUntilExpiry,
	})
	if err != nil {
		logger.Error(ctx, "Failed to render invitation template", err, map[string]any{
			"invitation_id": invitationID,
		})
		return
	}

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

	// Render template
	htmlContent, err := s.templateRenderer.RenderInvitationAccepted(ctx, &email.InvitationAcceptedData{
		MemberName:       newMemberName,
		MemberEmail:      newMemberEmail,
		OrganizationName: orgName,
		Role:             role,
	})
	if err != nil {
		logger.Error(ctx, "Failed to render invitation accepted template", err, map[string]any{
			"owner_id":         ownerID,
			"new_member_email": newMemberEmail,
		})
		return
	}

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

	// Render template
	htmlContent, err := s.templateRenderer.RenderOrganizationDeleted(ctx, &email.OrganizationDeletedData{
		OrganizationName: orgName,
	})
	if err != nil {
		logger.Error(ctx, "Failed to render organization deleted template", err, map[string]any{
			"owner_id": ownerID,
			"org_name": orgName,
		})
		return
	}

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
