// Package email provides email notification functionality with preference checking
package email

import (
	"context"
	"fmt"
)

// NotificationType represents the type of notification email
type NotificationType string

const (
	// NotificationTypeBilling represents billing-related notifications
	NotificationTypeBilling NotificationType = "billing"
	// NotificationTypeInvitation represents organization invitation notifications
	NotificationTypeInvitation NotificationType = "invitation"
	// NotificationTypeTeamActivity represents team activity notifications
	NotificationTypeTeamActivity NotificationType = "team_activity"
	// NotificationTypeProductUpdate represents product update notifications
	NotificationTypeProductUpdate NotificationType = "product_update"
	// NotificationTypeMarketing represents marketing emails
	NotificationTypeMarketing NotificationType = "marketing"
)

// NotificationRequest represents a notification email request
type NotificationRequest struct {
	To              string
	Subject         string
	HTMLContent     string
	Type            NotificationType
	UserPreferences map[string]any
}

// NotificationService handles sending notification emails with preference checking
type NotificationService struct {
	client *Client
}

// NewNotificationService creates a new notification service
func NewNotificationService(client *Client) *NotificationService {
	return &NotificationService{
		client: client,
	}
}

// SendNotification sends a notification email after checking user preferences
func (s *NotificationService) SendNotification(ctx context.Context, req NotificationRequest) error {
	// Check if user has opted in for this type of notification
	if !s.shouldSendEmail(req.Type, req.UserPreferences) {
		// User has opted out, skip sending
		return nil
	}

	// Send the email immediately
	params := Params{
		To:          req.To,
		Subject:     req.Subject,
		HTMLContent: req.HTMLContent,
		Type:        string(req.Type),
	}

	return s.client.SendNotificationEmail(ctx, params)
}

// shouldSendEmail checks user preferences to determine if email should be sent
func (s *NotificationService) shouldSendEmail(notifType NotificationType, prefs map[string]any) bool {
	// Invitations and billing are always sent (critical notifications)
	if notifType == NotificationTypeInvitation || notifType == NotificationTypeBilling {
		return true
	}

	// Extract notifications preferences
	notificationsPrefs, ok := prefs["notifications"].(map[string]any)
	if !ok {
		// No preferences set, use defaults
		return s.getDefaultForType(notifType)
	}

	// Check preference for this notification type
	prefKey := fmt.Sprintf("email_%s", notifType)

	// Check if preference exists
	if prefValue, exists := notificationsPrefs[prefKey]; exists {
		if enabled, ok := prefValue.(bool); ok {
			return enabled
		}
	}

	// Default behavior if preference not set
	return s.getDefaultForType(notifType)
}

// getDefaultForType returns the default enabled state for a notification type
func (s *NotificationService) getDefaultForType(notifType NotificationType) bool {
	switch notifType {
	case NotificationTypeBilling:
		return true // Always enabled
	case NotificationTypeInvitation:
		return true // Always enabled
	case NotificationTypeTeamActivity:
		return false // Disabled by default (skip for now)
	case NotificationTypeProductUpdate:
		return false // Disabled by default (skip for now)
	case NotificationTypeMarketing:
		return false // Disabled by default
	default:
		return false
	}
}
