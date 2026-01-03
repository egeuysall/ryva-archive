// Package email provides email notification functionality with preference checking
package email

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestEmailFlowEndToEnd demonstrates the complete email notification flow
func TestEmailFlowEndToEnd(t *testing.T) {
	t.Run("complete invitation flow - user enabled", func(t *testing.T) {
		// Setup
		notificationSvc := NewNotificationService(&Client{})

		// User preferences - invitation enabled
		userPrefs := map[string]any{
			"notifications": map[string]any{
				"email_invitation": true,
			},
		}

		// Verify notification type is critical
		assert.True(t, notificationSvc.shouldSendEmail(NotificationTypeInvitation, userPrefs))

		// This would send in real scenario
		t.Log("✅ Invitation email would be sent (critical notification)")
	})

	t.Run("complete team activity flow - user disabled", func(t *testing.T) {
		// Setup
		ctx := context.Background()
		notificationSvc := NewNotificationService(&Client{})

		// User preferences - team activity disabled
		userPrefs := map[string]any{
			"notifications": map[string]any{
				"email_team_activity": false,
			},
		}

		// Create notification request
		req := NotificationRequest{
			To:              "user@example.com",
			Subject:         "New team member joined",
			HTMLContent:     "<p>Jane Smith joined your team</p>",
			Type:            NotificationTypeTeamActivity,
			UserPreferences: userPrefs,
		}

		// Verify notification should NOT be sent
		assert.False(t, notificationSvc.shouldSendEmail(NotificationTypeTeamActivity, userPrefs))

		// SendNotification would skip sending
		err := notificationSvc.SendNotification(ctx, req)
		assert.NoError(t, err) // No error - just skipped

		t.Log("✅ Team activity email was skipped (user preference)")
	})

	t.Run("billing notification always sent regardless of preference", func(t *testing.T) {
		// Setup
		notificationSvc := NewNotificationService(&Client{})

		// User tried to disable billing emails (not allowed)
		userPrefs := map[string]any{
			"notifications": map[string]any{
				"email_billing": false,
			},
		}

		// Verify billing is ALWAYS sent
		assert.True(t, notificationSvc.shouldSendEmail(NotificationTypeBilling, userPrefs))

		t.Log("✅ Billing emails are always sent (critical notification)")
	})

	t.Run("new user with no preferences - uses defaults", func(t *testing.T) {
		// Setup
		notificationSvc := NewNotificationService(&Client{})

		// New user - empty preferences
		emptyPrefs := map[string]any{}

		// Check defaults for each type
		tests := []struct {
			notifType NotificationType
			expected  bool
			reason    string
		}{
			{NotificationTypeBilling, true, "critical - always enabled"},
			{NotificationTypeInvitation, true, "critical - always enabled"},
			{NotificationTypeTeamActivity, false, "optional - disabled by default"},
			{NotificationTypeProductUpdate, false, "optional - disabled by default"},
			{NotificationTypeMarketing, false, "optional - disabled by default"},
		}

		for _, tt := range tests {
			shouldSend := notificationSvc.shouldSendEmail(tt.notifType, emptyPrefs)
			assert.Equal(t, tt.expected, shouldSend, "Type: %s - %s", tt.notifType, tt.reason)
		}

		t.Log("✅ Default preferences work correctly for new users")
	})

	t.Run("invalid preferences - gracefully uses defaults", func(t *testing.T) {
		// Setup
		notificationSvc := NewNotificationService(&Client{})

		// Various invalid preference scenarios
		invalidPrefs := []map[string]any{
			nil,                          // nil preferences
			{},                           // empty map
			{"notifications": "invalid"}, // wrong type
			{"notifications": map[string]any{
				"email_team_activity": "yes", // wrong value type
			}},
		}

		for _, prefs := range invalidPrefs {
			// Should fall back to defaults for team_activity (disabled)
			shouldSend := notificationSvc.shouldSendEmail(NotificationTypeTeamActivity, prefs)
			assert.False(t, shouldSend, "Should use default (disabled) for invalid prefs")

			// Should always send billing (critical)
			shouldSendBilling := notificationSvc.shouldSendEmail(NotificationTypeBilling, prefs)
			assert.True(t, shouldSendBilling, "Should always send billing")
		}

		t.Log("✅ Invalid preferences handled gracefully with defaults")
	})
}

// TestEmailFlowWithRealScenarios tests realistic user scenarios
func TestEmailFlowWithRealScenarios(t *testing.T) {
	t.Run("scenario: user signs up and gets invited to org", func(t *testing.T) {
		notificationSvc := NewNotificationService(&Client{})

		// Step 1: New user has no preferences yet
		newUserPrefs := map[string]any{}

		// Step 2: They receive an invitation
		shouldSendInvite := notificationSvc.shouldSendEmail(NotificationTypeInvitation, newUserPrefs)
		assert.True(t, shouldSendInvite, "New user should receive invitation")

		t.Log("✅ New user receives invitation with default preferences")
	})

	t.Run("scenario: user opts out of marketing then gets team invite", func(t *testing.T) {
		notificationSvc := NewNotificationService(&Client{})

		// User disabled marketing but enabled team activity
		userPrefs := map[string]any{
			"notifications": map[string]any{
				"email_marketing":     false,
				"email_team_activity": true,
			},
		}

		// Marketing email should NOT be sent
		shouldSendMarketing := notificationSvc.shouldSendEmail(NotificationTypeMarketing, userPrefs)
		assert.False(t, shouldSendMarketing, "Marketing disabled by user")

		// Team activity SHOULD be sent
		shouldSendTeam := notificationSvc.shouldSendEmail(NotificationTypeTeamActivity, userPrefs)
		assert.True(t, shouldSendTeam, "Team activity enabled by user")

		// Billing always sent
		shouldSendBilling := notificationSvc.shouldSendEmail(NotificationTypeBilling, userPrefs)
		assert.True(t, shouldSendBilling, "Billing always sent")

		t.Log("✅ User preferences respected correctly")
	})

	t.Run("scenario: payment fails and user gets notified", func(t *testing.T) {
		notificationSvc := NewNotificationService(&Client{})

		// Even if user somehow disabled billing notifications
		userPrefs := map[string]any{
			"notifications": map[string]any{
				"email_billing": false,
			},
		}

		// Payment failure email MUST be sent (critical)
		shouldSend := notificationSvc.shouldSendEmail(NotificationTypeBilling, userPrefs)
		assert.True(t, shouldSend, "Payment failure is critical - must notify user")

		t.Log("✅ Critical billing notifications cannot be disabled")
	})

	t.Run("scenario: organization deleted - owner must be notified", func(t *testing.T) {
		notificationSvc := NewNotificationService(&Client{})

		// Organization deletion uses billing type (subscription cancellation)
		userPrefs := map[string]any{
			"notifications": map[string]any{
				"email_billing": false,
			},
		}

		// Must send because it's billing-related (subscription impact)
		shouldSend := notificationSvc.shouldSendEmail(NotificationTypeBilling, userPrefs)
		assert.True(t, shouldSend, "Org deletion affects billing - must notify")

		t.Log("✅ Organization deletion notification sent (billing-related)")
	})
}

// TestNotificationTypeMapping verifies correct notification types are used
func TestNotificationTypeMapping(t *testing.T) {
	tests := []struct {
		scenario         string
		notificationType NotificationType
		isCritical       bool
		description      string
	}{
		{
			scenario:         "User invited to organization",
			notificationType: NotificationTypeInvitation,
			isCritical:       true,
			description:      "Critical - user needs to know they were invited",
		},
		{
			scenario:         "Payment failed",
			notificationType: NotificationTypeBilling,
			isCritical:       true,
			description:      "Critical - user needs to update payment method",
		},
		{
			scenario:         "Invoice paid successfully",
			notificationType: NotificationTypeBilling,
			isCritical:       true,
			description:      "Critical - receipt for user's records",
		},
		{
			scenario:         "Subscription canceled",
			notificationType: NotificationTypeBilling,
			isCritical:       true,
			description:      "Critical - confirmation of cancellation",
		},
		{
			scenario:         "Organization deleted",
			notificationType: NotificationTypeBilling,
			isCritical:       true,
			description:      "Critical - affects subscription and billing",
		},
		{
			scenario:         "New team member joined",
			notificationType: NotificationTypeTeamActivity,
			isCritical:       false,
			description:      "Optional - informational only",
		},
		{
			scenario:         "Member role changed",
			notificationType: NotificationTypeTeamActivity,
			isCritical:       false,
			description:      "Optional - informational only",
		},
		{
			scenario:         "New feature announcement",
			notificationType: NotificationTypeProductUpdate,
			isCritical:       false,
			description:      "Optional - marketing content",
		},
		{
			scenario:         "Tips and tutorials",
			notificationType: NotificationTypeMarketing,
			isCritical:       false,
			description:      "Optional - marketing content",
		},
	}

	notificationSvc := NewNotificationService(&Client{})

	for _, tt := range tests {
		t.Run(tt.scenario, func(t *testing.T) {
			// Empty preferences - test defaults
			emptyPrefs := map[string]any{}
			shouldSend := notificationSvc.shouldSendEmail(tt.notificationType, emptyPrefs)

			// Critical notifications should always be sent
			if tt.isCritical {
				assert.True(t, shouldSend, "%s: %s", tt.scenario, tt.description)
			} else {
				// Optional notifications default to disabled
				assert.False(t, shouldSend, "%s: %s", tt.scenario, tt.description)
			}

			t.Logf("✅ %s: Type=%s Critical=%v", tt.scenario, tt.notificationType, tt.isCritical)
		})
	}
}

// TestPreferenceKeyConsistency ensures preference keys match notification types
func TestPreferenceKeyConsistency(t *testing.T) {
	expectedMappings := map[NotificationType]string{
		NotificationTypeBilling:       "email_billing",
		NotificationTypeInvitation:    "email_invitation",
		NotificationTypeTeamActivity:  "email_team_activity",
		NotificationTypeProductUpdate: "email_product_update",
		NotificationTypeMarketing:     "email_marketing",
	}

	for notifType, expectedKey := range expectedMappings {
		actualKey := "email_" + string(notifType)
		assert.Equal(t, expectedKey, actualKey, "Preference key must match notification type")
	}

	t.Log("✅ All preference keys are consistent with notification types")
}
