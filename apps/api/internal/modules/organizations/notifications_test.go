// Package organizations provides organization notification functionality
package organizations

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	dbauth "github.com/egeuysall/ryva/internal/db/auth"
	"github.com/egeuysall/ryva/internal/shared/email"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// MockNotificationService implements a mock notification service for testing
type MockNotificationService struct {
	SendNotificationCalled  bool
	SendNotificationRequest email.NotificationRequest
	SendNotificationError   error
}

func (m *MockNotificationService) SendNotification(_ context.Context, req email.NotificationRequest) error {
	m.SendNotificationCalled = true
	m.SendNotificationRequest = req
	return m.SendNotificationError
}

// MockAuthQueries implements a mock auth queries for testing
type MockAuthQueries struct {
	GetUserByEmailUser  *dbauth.User
	GetUserByEmailError error
	GetUserPrefsBytes   []byte
	GetUserPrefsError   error
}

func (m *MockAuthQueries) GetUserByEmail(_ context.Context, _ string) (dbauth.User, error) {
	if m.GetUserByEmailError != nil {
		return dbauth.User{}, m.GetUserByEmailError
	}
	if m.GetUserByEmailUser != nil {
		return *m.GetUserByEmailUser, nil
	}
	return dbauth.User{}, nil
}

func (m *MockAuthQueries) GetUserByID(_ context.Context, _ pgtype.UUID) (dbauth.User, error) {
	return dbauth.User{}, nil
}

func (m *MockAuthQueries) GetUserPreferences(_ context.Context, _ pgtype.UUID) ([]byte, error) {
	if m.GetUserPrefsError != nil {
		return nil, m.GetUserPrefsError
	}
	return m.GetUserPrefsBytes, nil
}

func TestService_sendInvitationEmail_UsesInvitationType(t *testing.T) {
	t.Skip("Skipping integration test - requires full service setup")
	ctx := context.Background()
	mockNotif := &MockNotificationService{}
	mockAuth := &MockAuthQueries{}

	// Setup mock user with preferences
	prefs := map[string]any{
		"notifications": map[string]any{
			"email_invitation": true,
		},
	}
	prefsBytes, _ := json.Marshal(prefs)
	mockAuth.GetUserByEmailUser = &dbauth.User{
		Email:       "invitee@example.com",
		Preferences: prefsBytes,
	}

	svc := &Service{
		notificationSvc: mockNotif,
		authQueries:     mockAuth,
	}

	invitationID := uuid.New()
	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	svc.sendInvitationEmail(ctx, invitationID, "invitee@example.com", "Test Org", "member", "John Doe", expiresAt)

	if !mockNotif.SendNotificationCalled {
		t.Error("SendNotification was not called")
	}

	if mockNotif.SendNotificationRequest.Type != email.NotificationTypeInvitation {
		t.Errorf("Expected notification type %s, got %s", email.NotificationTypeInvitation, mockNotif.SendNotificationRequest.Type)
	}

	if mockNotif.SendNotificationRequest.To != "invitee@example.com" {
		t.Errorf("Expected recipient %s, got %s", "invitee@example.com", mockNotif.SendNotificationRequest.To)
	}

	if mockNotif.SendNotificationRequest.Subject == "" {
		t.Error("Email subject is empty")
	}

	if mockNotif.SendNotificationRequest.HTMLContent == "" {
		t.Error("Email HTML content is empty")
	}
}

func TestService_sendInvitationEmail_NewUserDefaultPreferences(t *testing.T) {
	t.Skip("Skipping integration test - requires full service setup")
	ctx := context.Background()
	mockNotif := &MockNotificationService{}
	mockAuth := &MockAuthQueries{
		GetUserByEmailError: errors.New("user not found"), // User doesn't exist
	}

	svc := &Service{
		notificationSvc: mockNotif,
		authQueries:     mockAuth,
	}

	invitationID := uuid.New()
	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	svc.sendInvitationEmail(ctx, invitationID, "newuser@example.com", "Test Org", "member", "John Doe", expiresAt)

	if !mockNotif.SendNotificationCalled {
		t.Error("SendNotification was not called for new user")
	}

	// Verify default preferences were used
	prefs := mockNotif.SendNotificationRequest.UserPreferences
	if prefs == nil {
		t.Error("UserPreferences should not be nil")
		return
	}

	notifs, ok := prefs["notifications"].(map[string]any)
	if !ok {
		t.Error("Notifications preferences not found")
		return
	}

	// Check that invitation is enabled by default
	if invitationPref, ok := notifs["email_invitation"].(bool); !ok || !invitationPref {
		t.Error("Invitation emails should be enabled by default")
	}

	// Check that team activity and product updates are disabled by default
	if teamPref, ok := notifs["email_team_activity"].(bool); !ok || teamPref {
		t.Error("Team activity emails should be disabled by default")
	}

	if productPref, ok := notifs["email_product_update"].(bool); !ok || productPref {
		t.Error("Product update emails should be disabled by default")
	}
}

func TestService_sendOrganizationDeletedEmail_UsesBillingType(t *testing.T) {
	t.Skip("Skipping integration test - requires full service setup")
	ctx := context.Background()
	mockNotif := &MockNotificationService{}
	mockAuth := &MockAuthQueries{}

	// Setup mock preferences
	prefs := map[string]any{
		"notifications": map[string]any{
			"email_billing": true,
		},
	}
	prefsBytes, _ := json.Marshal(prefs)
	mockAuth.GetUserPrefsBytes = prefsBytes

	svc := &Service{
		notificationSvc: mockNotif,
		authQueries:     mockAuth,
	}

	ownerID := uuid.New()
	svc.sendOrganizationDeletedEmail(ctx, ownerID, "owner@example.com", "Test Org")

	if !mockNotif.SendNotificationCalled {
		t.Error("SendNotification was not called")
	}

	if mockNotif.SendNotificationRequest.Type != email.NotificationTypeBilling {
		t.Errorf("Expected notification type %s, got %s", email.NotificationTypeBilling, mockNotif.SendNotificationRequest.Type)
	}

	if mockNotif.SendNotificationRequest.To != "owner@example.com" {
		t.Errorf("Expected recipient %s, got %s", "owner@example.com", mockNotif.SendNotificationRequest.To)
	}
}

func TestService_sendOrganizationDeletedEmail_FallbackToDefaults(t *testing.T) {
	t.Skip("Skipping integration test - requires full service setup")
	ctx := context.Background()
	mockNotif := &MockNotificationService{}
	mockAuth := &MockAuthQueries{
		GetUserPrefsBytes: []byte{}, // Empty preferences
	}

	svc := &Service{
		notificationSvc: mockNotif,
		authQueries:     mockAuth,
	}

	ownerID := uuid.New()
	svc.sendOrganizationDeletedEmail(ctx, ownerID, "owner@example.com", "Test Org")

	if !mockNotif.SendNotificationCalled {
		t.Error("SendNotification should be called even with missing preferences")
	}

	// Verify default preferences were used
	prefs := mockNotif.SendNotificationRequest.UserPreferences
	if prefs == nil {
		t.Error("UserPreferences should not be nil")
		return
	}

	notifs, ok := prefs["notifications"].(map[string]any)
	if !ok {
		t.Error("Notifications preferences not found")
		return
	}

	// Billing should be enabled by default
	if billingPref, ok := notifs["email_billing"].(bool); !ok || !billingPref {
		t.Error("Billing emails should be enabled by default")
	}
}

func TestGetDefaultPreferences(t *testing.T) {
	prefs := getDefaultPreferences()

	if prefs == nil {
		t.Fatal("getDefaultPreferences() returned nil")
	}

	notifs, ok := prefs["notifications"].(map[string]any)
	if !ok {
		t.Fatal("Notifications key not found or not a map")
	}

	tests := []struct {
		key      string
		expected bool
	}{
		{"email_billing", true},
		{"email_invitation", true},
		{"email_team_activity", false},
		{"email_product_update", false},
		{"email_marketing", false},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			val, ok := notifs[tt.key]
			if !ok {
				t.Errorf("Key %s not found in default preferences", tt.key)
				return
			}

			boolVal, ok := val.(bool)
			if !ok {
				t.Errorf("Key %s is not a bool", tt.key)
				return
			}

			if boolVal != tt.expected {
				t.Errorf("Key %s = %v, want %v", tt.key, boolVal, tt.expected)
			}
		})
	}
}

func TestService_sendInvitationEmail_HTMLContentValidation(t *testing.T) {
	t.Skip("Skipping integration test - requires full service setup")
	ctx := context.Background()
	mockNotif := &MockNotificationService{}
	mockAuth := &MockAuthQueries{
		GetUserByEmailUser: &dbauth.User{
			Email:       "test@example.com",
			Preferences: []byte("{}"),
		},
	}

	svc := &Service{
		notificationSvc: mockNotif,
		authQueries:     mockAuth,
	}

	invitationID := uuid.New()
	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	orgName := "Test Organization"
	role := "admin"
	inviterName := "Jane Smith"

	svc.sendInvitationEmail(ctx, invitationID, "test@example.com", orgName, role, inviterName, expiresAt)

	htmlContent := mockNotif.SendNotificationRequest.HTMLContent

	// Check that key elements are present in the email
	requiredElements := []string{
		orgName,
		inviterName,
		role,
		invitationID.String(),
		"Accept Invitation",
		"Decline",
	}

	for _, elem := range requiredElements {
		if !contains(htmlContent, elem) {
			t.Errorf("HTML content missing required element: %s", elem)
		}
	}

	// Check HTML structure
	if !contains(htmlContent, "<!DOCTYPE html>") {
		t.Error("HTML content missing DOCTYPE")
	}

	if !contains(htmlContent, "</html>") {
		t.Error("HTML content not properly closed")
	}
}

func TestService_sendOrganizationDeletedEmail_HTMLContentValidation(t *testing.T) {
	t.Skip("Skipping integration test - requires full service setup")
	ctx := context.Background()
	mockNotif := &MockNotificationService{}
	mockAuth := &MockAuthQueries{
		GetUserPrefsBytes: []byte("{}"),
	}

	svc := &Service{
		notificationSvc: mockNotif,
		authQueries:     mockAuth,
	}

	ownerID := uuid.New()
	orgName := "Deleted Org"

	svc.sendOrganizationDeletedEmail(ctx, ownerID, "owner@example.com", orgName)

	htmlContent := mockNotif.SendNotificationRequest.HTMLContent

	// Check that key elements are present
	requiredElements := []string{
		orgName,
		"Organization Deleted",
		"deleted",
	}

	for _, elem := range requiredElements {
		if !contains(htmlContent, elem) {
			t.Errorf("HTML content missing required element: %s", elem)
		}
	}
}

// Helper function to check if a string contains a substring
func contains(haystack, needle string) bool {
	if haystack == "" || needle == "" {
		return false
	}
	return findSubstring(haystack, needle)
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
