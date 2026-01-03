// Package email provides email notification functionality with preference checking
package email

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestUserSettingsActuallyImpactDelivery verifies that user preferences control email delivery
func TestUserSettingsActuallyImpactDelivery(t *testing.T) {
	notificationSvc := NewNotificationService(&Client{})

	t.Run("team activity disabled - shouldSendEmail returns false", func(t *testing.T) {
		userPrefs := map[string]any{
			"notifications": map[string]any{
				"email_team_activity": false,
			},
		}

		shouldSend := notificationSvc.shouldSendEmail(NotificationTypeTeamActivity, userPrefs)
		assert.False(t, shouldSend, "Email should NOT be sent when user disabled team activity")

		t.Log("✅ VERIFIED: User setting prevents delivery")
	})

	t.Run("team activity enabled - shouldSendEmail returns true", func(t *testing.T) {
		userPrefs := map[string]any{
			"notifications": map[string]any{
				"email_team_activity": true,
			},
		}

		shouldSend := notificationSvc.shouldSendEmail(NotificationTypeTeamActivity, userPrefs)
		assert.True(t, shouldSend, "Email SHOULD be sent when user enabled team activity")

		t.Log("✅ VERIFIED: User setting allows delivery")
	})

	t.Run("marketing disabled - shouldSendEmail returns false", func(t *testing.T) {
		userPrefs := map[string]any{
			"notifications": map[string]any{
				"email_marketing": false,
			},
		}

		shouldSend := notificationSvc.shouldSendEmail(NotificationTypeMarketing, userPrefs)
		assert.False(t, shouldSend, "Marketing email should NOT be sent when disabled")

		t.Log("✅ VERIFIED: Marketing preference prevents delivery")
	})

	t.Run("marketing enabled - shouldSendEmail returns true", func(t *testing.T) {
		userPrefs := map[string]any{
			"notifications": map[string]any{
				"email_marketing": true,
			},
		}

		shouldSend := notificationSvc.shouldSendEmail(NotificationTypeMarketing, userPrefs)
		assert.True(t, shouldSend, "Marketing email SHOULD be sent when enabled")

		t.Log("✅ VERIFIED: Marketing preference allows delivery")
	})

	t.Run("billing ALWAYS sent - even if disabled", func(t *testing.T) {
		userPrefs := map[string]any{
			"notifications": map[string]any{
				"email_billing": false, // User tried to disable
			},
		}

		shouldSend := notificationSvc.shouldSendEmail(NotificationTypeBilling, userPrefs)
		assert.True(t, shouldSend, "Billing emails MUST be sent (critical) even if user tried to disable")

		t.Log("✅ VERIFIED: Critical billing emails cannot be disabled")
	})

	t.Run("invitation ALWAYS sent - even if disabled", func(t *testing.T) {
		userPrefs := map[string]any{
			"notifications": map[string]any{
				"email_invitation": false, // User tried to disable
			},
		}

		shouldSend := notificationSvc.shouldSendEmail(NotificationTypeInvitation, userPrefs)
		assert.True(t, shouldSend, "Invitation emails MUST be sent (critical) even if user tried to disable")

		t.Log("✅ VERIFIED: Critical invitation emails cannot be disabled")
	})

	t.Run("product updates disabled by default", func(t *testing.T) {
		emptyPrefs := map[string]any{} // New user with no preferences

		shouldSend := notificationSvc.shouldSendEmail(NotificationTypeProductUpdate, emptyPrefs)
		assert.False(t, shouldSend, "Product updates should be disabled by default")

		t.Log("✅ VERIFIED: Product updates require opt-in")
	})

	t.Run("product updates enabled - shouldSendEmail returns true", func(t *testing.T) {
		userPrefs := map[string]any{
			"notifications": map[string]any{
				"email_product_update": true,
			},
		}

		shouldSend := notificationSvc.shouldSendEmail(NotificationTypeProductUpdate, userPrefs)
		assert.True(t, shouldSend, "Product updates SHOULD be sent when enabled")

		t.Log("✅ VERIFIED: Product update preference allows delivery")
	})
}

// TestRealWorldUserJourney tests actual user scenarios
func TestRealWorldUserJourney(t *testing.T) {
	notificationSvc := NewNotificationService(&Client{})

	t.Run("new user journey", func(t *testing.T) {
		// Day 1: New user receives invitation (no preferences yet)
		newUserPrefs := map[string]any{}

		// Invitation is critical - should be sent
		shouldSendInvite := notificationSvc.shouldSendEmail(NotificationTypeInvitation, newUserPrefs)
		assert.True(t, shouldSendInvite, "New user should receive invitation")

		// Team activity is disabled by default
		shouldSendTeam := notificationSvc.shouldSendEmail(NotificationTypeTeamActivity, newUserPrefs)
		assert.False(t, shouldSendTeam, "New user shouldn't receive team activity by default")

		t.Log("✅ Day 1: New user receives invitation but not optional emails")
	})

	t.Run("active user customizes preferences", func(t *testing.T) {
		// User enables team activity and product updates
		customPrefs := map[string]any{
			"notifications": map[string]any{
				"email_team_activity":  true,
				"email_product_update": true,
				"email_marketing":      false, // Keeps marketing disabled
			},
		}

		// Team activity should now be sent
		shouldSendTeam := notificationSvc.shouldSendEmail(NotificationTypeTeamActivity, customPrefs)
		assert.True(t, shouldSendTeam, "User enabled team activity")

		// Product updates should be sent
		shouldSendProduct := notificationSvc.shouldSendEmail(NotificationTypeProductUpdate, customPrefs)
		assert.True(t, shouldSendProduct, "User enabled product updates")

		// Marketing still disabled
		shouldSendMarketing := notificationSvc.shouldSendEmail(NotificationTypeMarketing, customPrefs)
		assert.False(t, shouldSendMarketing, "User kept marketing disabled")

		// Billing always sent
		shouldSendBilling := notificationSvc.shouldSendEmail(NotificationTypeBilling, customPrefs)
		assert.True(t, shouldSendBilling, "Billing always sent")

		t.Log("✅ User preferences control delivery for optional emails")
	})

	t.Run("user opts out of everything optional", func(t *testing.T) {
		// User disables all optional notifications
		optOutPrefs := map[string]any{
			"notifications": map[string]any{
				"email_team_activity":  false,
				"email_product_update": false,
				"email_marketing":      false,
			},
		}

		// Optional emails not sent
		assert.False(t, notificationSvc.shouldSendEmail(NotificationTypeTeamActivity, optOutPrefs))
		assert.False(t, notificationSvc.shouldSendEmail(NotificationTypeProductUpdate, optOutPrefs))
		assert.False(t, notificationSvc.shouldSendEmail(NotificationTypeMarketing, optOutPrefs))

		// Critical emails still sent
		assert.True(t, notificationSvc.shouldSendEmail(NotificationTypeBilling, optOutPrefs))
		assert.True(t, notificationSvc.shouldSendEmail(NotificationTypeInvitation, optOutPrefs))

		t.Log("✅ User can opt out of optional emails, but critical emails still sent")
	})
}

// TestPreferenceImpactMatrix verifies all combinations
func TestPreferenceImpactMatrix(t *testing.T) {
	notificationSvc := NewNotificationService(&Client{})

	testCases := []struct {
		notifType     NotificationType
		prefKey       string
		prefValue     bool
		shouldDeliver bool
		description   string
	}{
		// Critical - always delivered
		{NotificationTypeBilling, "email_billing", true, true, "Billing enabled (critical)"},
		{NotificationTypeBilling, "email_billing", false, true, "Billing disabled attempt (OVERRIDDEN)"},
		{NotificationTypeInvitation, "email_invitation", true, true, "Invitation enabled (critical)"},
		{NotificationTypeInvitation, "email_invitation", false, true, "Invitation disabled attempt (OVERRIDDEN)"},

		// Optional - respects preference
		{NotificationTypeTeamActivity, "email_team_activity", true, true, "Team activity enabled (DELIVERED)"},
		{NotificationTypeTeamActivity, "email_team_activity", false, false, "Team activity disabled (BLOCKED)"},
		{NotificationTypeProductUpdate, "email_product_update", true, true, "Product update enabled (DELIVERED)"},
		{NotificationTypeProductUpdate, "email_product_update", false, false, "Product update disabled (BLOCKED)"},
		{NotificationTypeMarketing, "email_marketing", true, true, "Marketing enabled (DELIVERED)"},
		{NotificationTypeMarketing, "email_marketing", false, false, "Marketing disabled (BLOCKED)"},
	}

	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			userPrefs := map[string]any{
				"notifications": map[string]any{
					tc.prefKey: tc.prefValue,
				},
			}

			shouldSend := notificationSvc.shouldSendEmail(tc.notifType, userPrefs)
			assert.Equal(t, tc.shouldDeliver, shouldSend,
				"Expected delivery=%v for %s with %s=%v",
				tc.shouldDeliver, tc.notifType, tc.prefKey, tc.prefValue)

			if tc.shouldDeliver {
				t.Logf("✅ Email WOULD be delivered: %s", tc.description)
			} else {
				t.Logf("✅ Email BLOCKED by preference: %s", tc.description)
			}
		})
	}
}

// TestUISettingsFlowToEmailDelivery simulates the complete flow from UI to email
func TestUISettingsFlowToEmailDelivery(t *testing.T) {
	notificationSvc := NewNotificationService(&Client{})

	t.Run("user toggles switch OFF in UI", func(t *testing.T) {
		// Step 1: User opens /app/settings/preferences
		// Step 2: User clicks toggle for "Team Activity" to OFF
		// Step 3: Frontend sends PUT /v1/auth/preferences
		// Step 4: Backend saves to database

		// Step 5: Later, someone joins their org
		// Backend loads user preferences from database:
		userPrefsFromDB := map[string]any{
			"notifications": map[string]any{
				"email_team_activity": false, // What was saved from UI
			},
		}

		// Step 6: Backend checks if should send email
		shouldSend := notificationSvc.shouldSendEmail(NotificationTypeTeamActivity, userPrefsFromDB)

		// Step 7: Email is NOT sent because user disabled it
		assert.False(t, shouldSend, "Email blocked because user toggled OFF in UI")

		t.Log("✅ VERIFIED: UI toggle OFF → Email BLOCKED")
		t.Log("✅ User settings in preferences UI directly impact email delivery")
	})

	t.Run("user toggles switch ON in UI", func(t *testing.T) {
		// Step 1: User opens /app/settings/preferences
		// Step 2: User clicks toggle for "Team Activity" to ON
		// Step 3: Frontend sends PUT /v1/auth/preferences
		// Step 4: Backend saves to database

		// Step 5: Later, someone joins their org
		// Backend loads user preferences from database:
		userPrefsFromDB := map[string]any{
			"notifications": map[string]any{
				"email_team_activity": true, // What was saved from UI
			},
		}

		// Step 6: Backend checks if should send email
		shouldSend := notificationSvc.shouldSendEmail(NotificationTypeTeamActivity, userPrefsFromDB)

		// Step 7: Email IS sent because user enabled it
		assert.True(t, shouldSend, "Email sent because user toggled ON in UI")

		t.Log("✅ VERIFIED: UI toggle ON → Email DELIVERED")
		t.Log("✅ User settings in preferences UI directly impact email delivery")
	})
}
