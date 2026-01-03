// Package organizations provides organization notification functionality
package organizations

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	dbauth "github.com/egeuysall/ryva/internal/db/auth"
	"github.com/egeuysall/ryva/internal/shared/email"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEmailNotificationFlow tests the complete email notification flow with user preferences
func TestEmailNotificationFlow(t *testing.T) {
	ctx := context.Background()

	// Create a template renderer for tests
	renderer, err := email.NewTemplateRenderer("http://localhost:3000")
	require.NoError(t, err, "Failed to create template renderer")

	t.Run("invitation email respects user preferences for existing users", func(t *testing.T) {
		mockNotif := &MockNotificationService{}
		mockAuth := &MockAuthQueries{
			GetUserByEmailUser: &dbauth.User{
				Email: "existing@example.com",
				Preferences: mustMarshalJSON(map[string]any{
					"notifications": map[string]any{
						"email_invitation": true, // User has enabled invitation emails
					},
				}),
			},
		}

		svc := &Service{
			notificationSvc:  mockNotif,
			authQueries:      mockAuth,
			templateRenderer: renderer,
		}

		invitationID := uuid.New()
		expiresAt := time.Now().Add(7 * 24 * time.Hour)

		svc.sendInvitationEmail(ctx, invitationID, "existing@example.com", "Test Org", "member", "John Doe", expiresAt)

		assert.True(t, mockNotif.SendNotificationCalled, "SendNotification should be called")
		assert.Equal(t, email.NotificationTypeInvitation, mockNotif.SendNotificationRequest.Type)
		assert.Equal(t, "existing@example.com", mockNotif.SendNotificationRequest.To)
		assert.NotEmpty(t, mockNotif.SendNotificationRequest.Subject)
		assert.NotEmpty(t, mockNotif.SendNotificationRequest.HTMLContent)
	})

	t.Run("invitation email sent to new users with default preferences", func(t *testing.T) {
		mockNotif := &MockNotificationService{}
		mockAuth := &MockAuthQueries{
			GetUserByEmailError: assert.AnError, // User doesn't exist
		}

		svc := &Service{
			notificationSvc:  mockNotif,
			authQueries:      mockAuth,
			templateRenderer: renderer,
		}

		invitationID := uuid.New()
		expiresAt := time.Now().Add(7 * 24 * time.Hour)

		svc.sendInvitationEmail(ctx, invitationID, "newuser@example.com", "Test Org", "member", "John Doe", expiresAt)

		assert.True(t, mockNotif.SendNotificationCalled, "SendNotification should be called for new users")
		assert.Equal(t, email.NotificationTypeInvitation, mockNotif.SendNotificationRequest.Type)

		// Verify default preferences are used
		prefs := mockNotif.SendNotificationRequest.UserPreferences
		assert.NotNil(t, prefs)
		notifs, ok := prefs["notifications"].(map[string]any)
		assert.True(t, ok)
		assert.Equal(t, true, notifs["email_invitation"])
		assert.Equal(t, true, notifs["email_billing"])
	})

	t.Run("organization deleted email uses billing type", func(t *testing.T) {
		mockNotif := &MockNotificationService{}
		mockAuth := &MockAuthQueries{
			GetUserPrefsBytes: mustMarshalJSON(map[string]any{
				"notifications": map[string]any{
					"email_billing": true,
				},
			}),
		}

		svc := &Service{
			notificationSvc:  mockNotif,
			authQueries:      mockAuth,
			templateRenderer: renderer,
		}

		ownerID := uuid.New()
		svc.sendOrganizationDeletedEmail(ctx, ownerID, "owner@example.com", "Test Org")

		assert.True(t, mockNotif.SendNotificationCalled)
		assert.Equal(t, email.NotificationTypeBilling, mockNotif.SendNotificationRequest.Type)
		assert.Equal(t, "owner@example.com", mockNotif.SendNotificationRequest.To)
		assert.Contains(t, mockNotif.SendNotificationRequest.Subject, "deleted")
	})

	t.Run("organization deleted email sent even if billing disabled - critical notification", func(t *testing.T) {
		mockNotif := &MockNotificationService{}
		mockAuth := &MockAuthQueries{
			GetUserPrefsBytes: mustMarshalJSON(map[string]any{
				"notifications": map[string]any{
					"email_billing": false, // User tried to disable billing emails
				},
			}),
		}

		svc := &Service{
			notificationSvc:  mockNotif,
			authQueries:      mockAuth,
			templateRenderer: renderer,
		}

		ownerID := uuid.New()
		svc.sendOrganizationDeletedEmail(ctx, ownerID, "owner@example.com", "Test Org")

		// Should still be sent because billing notifications are always sent
		assert.True(t, mockNotif.SendNotificationCalled)
		assert.Equal(t, email.NotificationTypeBilling, mockNotif.SendNotificationRequest.Type)
	})

	t.Run("invitation accepted email respects team activity preference", func(t *testing.T) {
		mockNotif := &MockNotificationService{}
		mockAuth := &MockAuthQueries{
			GetUserPrefsBytes: mustMarshalJSON(map[string]any{
				"notifications": map[string]any{
					"email_team_activity": true, // Owner enabled team activity emails
				},
			}),
		}

		svc := &Service{
			notificationSvc:  mockNotif,
			authQueries:      mockAuth,
			templateRenderer: renderer,
		}

		ownerID := uuid.New()
		svc.sendInvitationAcceptedEmail(ctx, ownerID, "owner@example.com", "Jane Smith", "jane@example.com", "Test Org", "member")

		assert.True(t, mockNotif.SendNotificationCalled)
		assert.Equal(t, email.NotificationTypeTeamActivity, mockNotif.SendNotificationRequest.Type)
		assert.Equal(t, "owner@example.com", mockNotif.SendNotificationRequest.To)
		assert.Contains(t, mockNotif.SendNotificationRequest.Subject, "joined")
	})

	t.Run("invitation accepted email not sent when team activity disabled", func(t *testing.T) {
		mockNotif := &MockNotificationService{}
		mockAuth := &MockAuthQueries{
			GetUserPrefsBytes: mustMarshalJSON(map[string]any{
				"notifications": map[string]any{
					"email_team_activity": false, // Owner disabled team activity emails
				},
			}),
		}

		svc := &Service{
			notificationSvc:  mockNotif,
			authQueries:      mockAuth,
			templateRenderer: renderer,
		}

		ownerID := uuid.New()
		svc.sendInvitationAcceptedEmail(ctx, ownerID, "owner@example.com", "Jane Smith", "jane@example.com", "Test Org", "member")

		// Should still be called but notification service will skip sending
		assert.True(t, mockNotif.SendNotificationCalled)
		assert.Equal(t, email.NotificationTypeTeamActivity, mockNotif.SendNotificationRequest.Type)

		// The actual skipping happens in NotificationService.SendNotification
		// based on the preferences passed
		prefs := mockNotif.SendNotificationRequest.UserPreferences
		notifs, ok := prefs["notifications"].(map[string]any)
		assert.True(t, ok)
		assert.Equal(t, false, notifs["email_team_activity"])
	})

	t.Run("handles invalid preferences gracefully", func(t *testing.T) {
		mockNotif := &MockNotificationService{}
		mockAuth := &MockAuthQueries{
			GetUserPrefsBytes: []byte("invalid json"), // Invalid JSON
		}

		svc := &Service{
			notificationSvc:  mockNotif,
			authQueries:      mockAuth,
			templateRenderer: renderer,
		}

		ownerID := uuid.New()
		svc.sendOrganizationDeletedEmail(ctx, ownerID, "owner@example.com", "Test Org")

		// Should still send with default preferences
		assert.True(t, mockNotif.SendNotificationCalled)

		// Verify default preferences were used
		prefs := mockNotif.SendNotificationRequest.UserPreferences
		assert.NotNil(t, prefs)
		notifs, ok := prefs["notifications"].(map[string]any)
		assert.True(t, ok)
		assert.Equal(t, true, notifs["email_billing"])
	})

	t.Run("email content contains required elements", func(t *testing.T) {
		mockNotif := &MockNotificationService{}
		mockAuth := &MockAuthQueries{
			GetUserByEmailUser: &dbauth.User{
				Email:       "user@example.com",
				Preferences: mustMarshalJSON(getDefaultPreferences()),
			},
		}

		svc := &Service{
			notificationSvc:  mockNotif,
			authQueries:      mockAuth,
			templateRenderer: renderer,
		}

		invitationID := uuid.New()
		expiresAt := time.Now().Add(7 * 24 * time.Hour)

		svc.sendInvitationEmail(ctx, invitationID, "user@example.com", "Test Organization", "admin", "Inviter Name", expiresAt)

		assert.True(t, mockNotif.SendNotificationCalled)

		// Verify HTML content contains key elements
		html := mockNotif.SendNotificationRequest.HTMLContent
		assert.Contains(t, html, "Test Organization", "Should contain organization name")
		assert.Contains(t, html, "Inviter Name", "Should contain inviter name")
		assert.Contains(t, html, "admin", "Should contain role")
		assert.Contains(t, html, invitationID.String(), "Should contain invitation ID in accept link")
		assert.Contains(t, html, "Accept Invitation", "Should contain accept button")
		assert.Contains(t, html, "Decline", "Should contain decline button")
		assert.Contains(t, html, "Notification Preferences", "Should contain preferences link")
	})

	t.Run("getUserPreferencesWithDefault handles all error cases", func(t *testing.T) {
		tests := []struct {
			name              string
			mockAuth          *MockAuthQueries
			shouldUseDefaults bool
		}{
			{
				name: "error getting preferences",
				mockAuth: &MockAuthQueries{
					GetUserPrefsError: assert.AnError,
				},
				shouldUseDefaults: true,
			},
			{
				name: "empty preferences",
				mockAuth: &MockAuthQueries{
					GetUserPrefsBytes: []byte{},
				},
				shouldUseDefaults: true,
			},
			{
				name: "invalid JSON preferences",
				mockAuth: &MockAuthQueries{
					GetUserPrefsBytes: []byte("not json"),
				},
				shouldUseDefaults: true,
			},
			{
				name: "valid preferences",
				mockAuth: &MockAuthQueries{
					GetUserPrefsBytes: mustMarshalJSON(map[string]any{
						"notifications": map[string]any{
							"email_billing": false,
						},
					}),
				},
				shouldUseDefaults: false,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				svc := &Service{
					authQueries:      tt.mockAuth,
					templateRenderer: renderer,
				}

				userID := uuid.New()
				prefs := svc.getUserPreferencesWithDefault(ctx, userID)

				assert.NotNil(t, prefs)
				notifs, ok := prefs["notifications"].(map[string]any)
				assert.True(t, ok, "Should have notifications key")

				if tt.shouldUseDefaults {
					// Verify default values
					assert.Equal(t, true, notifs["email_billing"])
					assert.Equal(t, true, notifs["email_invitation"])
					assert.Equal(t, false, notifs["email_team_activity"])
					assert.Equal(t, false, notifs["email_product_update"])
					assert.Equal(t, false, notifs["email_marketing"])
				} else {
					// Verify custom values were preserved
					assert.Equal(t, false, notifs["email_billing"])
				}
			})
		}
	})
}

// Helper function to marshal JSON or panic
func mustMarshalJSON(v any) []byte {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return data
}
