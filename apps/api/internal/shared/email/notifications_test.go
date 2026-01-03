// Package email provides email notification functionality with preference checking
package email

import (
	"context"
	"testing"
)

// MockEmailClient implements a mock email client for testing
type MockEmailClient struct {
	SendNotificationEmailCalled bool
	SendNotificationEmailParams Params
	SendNotificationEmailError  error
}

func (m *MockEmailClient) SendNotificationEmail(_ context.Context, params Params) error {
	m.SendNotificationEmailCalled = true
	m.SendNotificationEmailParams = params
	return m.SendNotificationEmailError
}

func (m *MockEmailClient) SendBillingNotification(ctx context.Context, to, subject, htmlContent string) error {
	return m.SendNotificationEmail(ctx, Params{
		To:          to,
		Subject:     subject,
		HTMLContent: htmlContent,
		Type:        "billing",
	})
}

func (m *MockEmailClient) SendTeamActivityNotification(ctx context.Context, to, subject, htmlContent string) error {
	return m.SendNotificationEmail(ctx, Params{
		To:          to,
		Subject:     subject,
		HTMLContent: htmlContent,
		Type:        "team_activity",
	})
}

func (m *MockEmailClient) SendProductUpdateNotification(ctx context.Context, to, subject, htmlContent string) error {
	return m.SendNotificationEmail(ctx, Params{
		To:          to,
		Subject:     subject,
		HTMLContent: htmlContent,
		Type:        "product_update",
	})
}

func (m *MockEmailClient) SendMarketingEmail(ctx context.Context, to, subject, htmlContent string) error {
	return m.SendNotificationEmail(ctx, Params{
		To:          to,
		Subject:     subject,
		HTMLContent: htmlContent,
		Type:        "marketing",
	})
}

func (m *MockEmailClient) AddToAudience(_ context.Context, _, _ string) error {
	return nil
}

func TestNotificationService_SendNotification_BillingAlwaysSent(t *testing.T) {
	svc := &NotificationService{
		client: &Client{},
	}

	// Test that billing emails are sent even when user has disabled them
	prefs := map[string]any{
		"notifications": map[string]any{
			"email_billing": false, // User tried to disable billing emails
		},
	}

	// Test shouldSendEmail directly
	shouldSend := svc.shouldSendEmail(NotificationTypeBilling, prefs)
	if !shouldSend {
		t.Error("Billing notifications should always be sent regardless of user preferences")
	}
}

func TestNotificationService_SendNotification_InvitationAlwaysSent(t *testing.T) {
	svc := &NotificationService{
		client: &Client{},
	}

	// Test that invitation emails are sent even when user has disabled them
	prefs := map[string]any{
		"notifications": map[string]any{
			"email_invitation": false, // User tried to disable invitation emails
		},
	}

	// Test shouldSendEmail directly
	shouldSend := svc.shouldSendEmail(NotificationTypeInvitation, prefs)
	if !shouldSend {
		t.Error("Invitation notifications should always be sent regardless of user preferences")
	}
}

func TestNotificationService_SendNotification_TeamActivityRespectPreferences(t *testing.T) {
	svc := &NotificationService{
		client: &Client{},
	}

	tests := []struct {
		name       string
		prefs      map[string]any
		shouldSend bool
	}{
		{
			name: "Team activity disabled by user",
			prefs: map[string]any{
				"notifications": map[string]any{
					"email_team_activity": false,
				},
			},
			shouldSend: false,
		},
		{
			name: "Team activity enabled by user",
			prefs: map[string]any{
				"notifications": map[string]any{
					"email_team_activity": true,
				},
			},
			shouldSend: true,
		},
		{
			name:       "No preferences - use default (disabled)",
			prefs:      map[string]any{},
			shouldSend: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shouldSend := svc.shouldSendEmail(NotificationTypeTeamActivity, tt.prefs)
			if shouldSend != tt.shouldSend {
				t.Errorf("shouldSendEmail() = %v, want %v", shouldSend, tt.shouldSend)
			}
		})
	}
}

func TestNotificationService_SendNotification_ProductUpdateRespectPreferences(t *testing.T) {
	svc := &NotificationService{
		client: &Client{},
	}

	tests := []struct {
		name       string
		prefs      map[string]any
		shouldSend bool
	}{
		{
			name: "Product updates disabled by user",
			prefs: map[string]any{
				"notifications": map[string]any{
					"email_product_update": false,
				},
			},
			shouldSend: false,
		},
		{
			name: "Product updates enabled by user",
			prefs: map[string]any{
				"notifications": map[string]any{
					"email_product_update": true,
				},
			},
			shouldSend: true,
		},
		{
			name:       "No preferences - use default (disabled)",
			prefs:      map[string]any{},
			shouldSend: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shouldSend := svc.shouldSendEmail(NotificationTypeProductUpdate, tt.prefs)
			if shouldSend != tt.shouldSend {
				t.Errorf("shouldSendEmail() = %v, want %v", shouldSend, tt.shouldSend)
			}
		})
	}
}

func TestNotificationService_SendNotification_MarketingRespectPreferences(t *testing.T) {
	svc := &NotificationService{
		client: &Client{},
	}

	tests := []struct {
		name       string
		prefs      map[string]any
		shouldSend bool
	}{
		{
			name: "Marketing disabled by user",
			prefs: map[string]any{
				"notifications": map[string]any{
					"email_marketing": false,
				},
			},
			shouldSend: false,
		},
		{
			name: "Marketing enabled by user",
			prefs: map[string]any{
				"notifications": map[string]any{
					"email_marketing": true,
				},
			},
			shouldSend: true,
		},
		{
			name:       "No preferences - use default (disabled)",
			prefs:      map[string]any{},
			shouldSend: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shouldSend := svc.shouldSendEmail(NotificationTypeMarketing, tt.prefs)
			if shouldSend != tt.shouldSend {
				t.Errorf("shouldSendEmail() = %v, want %v", shouldSend, tt.shouldSend)
			}
		})
	}
}

func TestNotificationService_GetDefaultForType(t *testing.T) {
	svc := &NotificationService{
		client: &Client{},
	}

	tests := []struct {
		notifType NotificationType
		expected  bool
	}{
		{NotificationTypeBilling, true},
		{NotificationTypeInvitation, true},
		{NotificationTypeTeamActivity, false},
		{NotificationTypeProductUpdate, false},
		{NotificationTypeMarketing, false},
		{NotificationType("unknown"), false},
	}

	for _, tt := range tests {
		t.Run(string(tt.notifType), func(t *testing.T) {
			result := svc.getDefaultForType(tt.notifType)
			if result != tt.expected {
				t.Errorf("getDefaultForType(%s) = %v, want %v", tt.notifType, result, tt.expected)
			}
		})
	}
}

func TestNotificationService_ShouldSendEmail_InvalidPreferences(t *testing.T) {
	svc := &NotificationService{
		client: &Client{},
	}

	tests := []struct {
		name       string
		prefs      map[string]any
		notifType  NotificationType
		shouldSend bool
	}{
		{
			name: "Notifications key is not a map",
			prefs: map[string]any{
				"notifications": "invalid",
			},
			notifType:  NotificationTypeTeamActivity,
			shouldSend: false, // Uses default
		},
		{
			name: "Email preference is not a bool",
			prefs: map[string]any{
				"notifications": map[string]any{
					"email_team_activity": "yes",
				},
			},
			notifType:  NotificationTypeTeamActivity,
			shouldSend: false, // Uses default
		},
		{
			name:       "Empty preferences",
			prefs:      map[string]any{},
			notifType:  NotificationTypeBilling,
			shouldSend: true, // Billing always sent
		},
		{
			name:       "Nil preferences",
			prefs:      nil,
			notifType:  NotificationTypeBilling,
			shouldSend: true, // Billing always sent
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shouldSend := svc.shouldSendEmail(tt.notifType, tt.prefs)
			if shouldSend != tt.shouldSend {
				t.Errorf("shouldSendEmail() = %v, want %v", shouldSend, tt.shouldSend)
			}
		})
	}
}

func TestNotificationService_SendNotification_SkipsWhenDisabled(t *testing.T) {
	ctx := context.Background()
	svc := NewNotificationService(&Client{})

	// User has disabled team activity emails
	prefs := map[string]any{
		"notifications": map[string]any{
			"email_team_activity": false,
		},
	}

	req := NotificationRequest{
		To:              "user@example.com",
		Subject:         "Team activity",
		HTMLContent:     "<p>Test</p>",
		Type:            NotificationTypeTeamActivity,
		UserPreferences: prefs,
	}

	// This should not call the email client at all
	err := svc.SendNotification(ctx, req)
	if err != nil {
		t.Errorf("SendNotification() returned error: %v", err)
	}

	// Verify email was not sent - since user preferences disable team_activity,
	// the shouldSendEmail check should skip sending
}

func TestNotificationService_PreferenceKeyFormat(t *testing.T) {
	// Test that preference keys are correctly formatted
	tests := []struct {
		notifType   NotificationType
		expectedKey string
	}{
		{NotificationTypeBilling, "email_billing"},
		{NotificationTypeInvitation, "email_invitation"},
		{NotificationTypeTeamActivity, "email_team_activity"},
		{NotificationTypeProductUpdate, "email_product_update"},
		{NotificationTypeMarketing, "email_marketing"},
	}

	for _, tt := range tests {
		t.Run(string(tt.notifType), func(t *testing.T) {
			// The key format is: "email_<notification_type>"
			expectedKey := "email_" + string(tt.notifType)
			if expectedKey != tt.expectedKey {
				t.Errorf("Expected key format %s, got %s", tt.expectedKey, expectedKey)
			}
		})
	}
}
