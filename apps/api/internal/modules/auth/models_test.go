package auth

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/egeuysall/ryva/internal/db/auth"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFromDB(t *testing.T) {
	testID := uuid.New()
	testEmail := "test@example.com"
	testName := "Test User"
	testAvatar := "https://example.com/avatar.jpg"
	now := time.Now()

	tests := []struct {
		name    string
		dbUser  *auth.User
		want    *User
		wantErr bool
	}{
		{
			name: "complete user",
			dbUser: &auth.User{
				ID: pgtype.UUID{
					Bytes: [16]byte(testID),
					Valid: true,
				},
				Email: testEmail,
				FullName: pgtype.Text{
					String: testName,
					Valid:  true,
				},
				AvatarUrl: pgtype.Text{
					String: testAvatar,
					Valid:  true,
				},
				OnboardingCompleted: true,
				Preferences:         []byte(`{"theme":"dark","language":"en"}`),
				CreatedAt: pgtype.Timestamptz{
					Time:  now,
					Valid: true,
				},
				UpdatedAt: pgtype.Timestamptz{
					Time:  now,
					Valid: true,
				},
			},
			want: &User{
				ID:                  testID,
				Email:               testEmail,
				FullName:            &testName,
				AvatarURL:           &testAvatar,
				OnboardingCompleted: true,
				Preferences: map[string]interface{}{
					"theme":    "dark",
					"language": "en",
				},
				CreatedAt: now,
				UpdatedAt: now,
			},
			wantErr: false,
		},
		{
			name: "minimal user without optional fields",
			dbUser: &auth.User{
				ID: pgtype.UUID{
					Bytes: [16]byte(testID),
					Valid: true,
				},
				Email:               testEmail,
				FullName:            pgtype.Text{Valid: false},
				AvatarUrl:           pgtype.Text{Valid: false},
				OnboardingCompleted: false,
				Preferences:         []byte(`{}`),
				CreatedAt: pgtype.Timestamptz{
					Time:  now,
					Valid: true,
				},
				UpdatedAt: pgtype.Timestamptz{
					Time:  now,
					Valid: true,
				},
			},
			want: &User{
				ID:                  testID,
				Email:               testEmail,
				FullName:            nil,
				AvatarURL:           nil,
				OnboardingCompleted: false,
				Preferences:         map[string]interface{}{},
				CreatedAt:           now,
				UpdatedAt:           now,
			},
			wantErr: false,
		},
		{
			name: "empty preferences bytes",
			dbUser: &auth.User{
				ID: pgtype.UUID{
					Bytes: [16]byte(testID),
					Valid: true,
				},
				Email:               testEmail,
				OnboardingCompleted: false,
				Preferences:         []byte{},
				CreatedAt: pgtype.Timestamptz{
					Time:  now,
					Valid: true,
				},
				UpdatedAt: pgtype.Timestamptz{
					Time:  now,
					Valid: true,
				},
			},
			want: &User{
				ID:                  testID,
				Email:               testEmail,
				OnboardingCompleted: false,
				Preferences:         map[string]interface{}{},
				CreatedAt:           now,
				UpdatedAt:           now,
			},
			wantErr: false,
		},
		{
			name: "invalid preferences JSON defaults to empty map",
			dbUser: &auth.User{
				ID: pgtype.UUID{
					Bytes: [16]byte(testID),
					Valid: true,
				},
				Email:               testEmail,
				OnboardingCompleted: false,
				Preferences:         []byte(`{invalid json`),
				CreatedAt: pgtype.Timestamptz{
					Time:  now,
					Valid: true,
				},
				UpdatedAt: pgtype.Timestamptz{
					Time:  now,
					Valid: true,
				},
			},
			want: &User{
				ID:                  testID,
				Email:               testEmail,
				OnboardingCompleted: false,
				Preferences:         map[string]interface{}{},
				CreatedAt:           now,
				UpdatedAt:           now,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FromDB(tt.dbUser)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want.ID, got.ID)
			assert.Equal(t, tt.want.Email, got.Email)
			assert.Equal(t, tt.want.FullName, got.FullName)
			assert.Equal(t, tt.want.AvatarURL, got.AvatarURL)
			assert.Equal(t, tt.want.OnboardingCompleted, got.OnboardingCompleted)
			assert.Equal(t, tt.want.Preferences, got.Preferences)
			assert.WithinDuration(t, tt.want.CreatedAt, got.CreatedAt, time.Second)
			assert.WithinDuration(t, tt.want.UpdatedAt, got.UpdatedAt, time.Second)
		})
	}
}

func TestFromDBWithOrganizations(t *testing.T) {
	testID := uuid.New()
	orgID1 := uuid.New()
	orgID2 := uuid.New()
	testEmail := "test@example.com"
	now := time.Now()

	orgsJSON := []map[string]interface{}{
		{
			"organization_id":   orgID1.String(),
			"organization_name": "Org 1",
			"organization_slug": "org1",
			"organization_plan": "team",
			"user_role":         "owner",
			"joined_at":         now.Format(time.RFC3339),
		},
		{
			"organization_id":   orgID2.String(),
			"organization_name": "Org 2",
			"organization_slug": nil,
			"organization_plan": "free",
			"user_role":         "member",
			"joined_at":         now.Format(time.RFC3339),
		},
	}
	orgsBytes, _ := json.Marshal(orgsJSON)

	tests := []struct {
		name    string
		dbRow   *auth.GetUserWithOrganizationsRow
		wantErr bool
	}{
		{
			name: "user with organizations",
			dbRow: &auth.GetUserWithOrganizationsRow{
				ID: pgtype.UUID{
					Bytes: [16]byte(testID),
					Valid: true,
				},
				Email:               testEmail,
				OnboardingCompleted: true,
				Preferences:         []byte(`{}`),
				CreatedAt: pgtype.Timestamptz{
					Time:  now,
					Valid: true,
				},
				UpdatedAt: pgtype.Timestamptz{
					Time:  now,
					Valid: true,
				},
				Organizations: orgsBytes,
			},
			wantErr: false,
		},
		{
			name: "user without organizations",
			dbRow: &auth.GetUserWithOrganizationsRow{
				ID: pgtype.UUID{
					Bytes: [16]byte(testID),
					Valid: true,
				},
				Email:               testEmail,
				OnboardingCompleted: false,
				Preferences:         []byte(`{}`),
				CreatedAt: pgtype.Timestamptz{
					Time:  now,
					Valid: true,
				},
				UpdatedAt: pgtype.Timestamptz{
					Time:  now,
					Valid: true,
				},
				Organizations: []byte(`[]`),
			},
			wantErr: false,
		},
		{
			name: "user with nil organizations",
			dbRow: &auth.GetUserWithOrganizationsRow{
				ID: pgtype.UUID{
					Bytes: [16]byte(testID),
					Valid: true,
				},
				Email:               testEmail,
				OnboardingCompleted: false,
				Preferences:         []byte(`{}`),
				CreatedAt: pgtype.Timestamptz{
					Time:  now,
					Valid: true,
				},
				UpdatedAt: pgtype.Timestamptz{
					Time:  now,
					Valid: true,
				},
				Organizations: nil,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FromDBWithOrganizations(tt.dbRow)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, got)
			assert.Equal(t, testID, got.ID)
			assert.Equal(t, testEmail, got.Email)
			assert.NotNil(t, got.Organizations)
		})
	}
}

func TestStringToPgText(t *testing.T) {
	tests := []struct {
		name  string
		input *string
		want  pgtype.Text
	}{
		{
			name:  "nil string",
			input: nil,
			want:  pgtype.Text{Valid: false},
		},
		{
			name:  "empty string",
			input: stringPtr(""),
			want:  pgtype.Text{Valid: false},
		},
		{
			name:  "valid string",
			input: stringPtr("test"),
			want:  pgtype.Text{String: "test", Valid: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := StringToPgText(tt.input)
			assert.Equal(t, tt.want.Valid, got.Valid)
			if tt.want.Valid {
				assert.Equal(t, tt.want.String, got.String)
			}
		})
	}
}

func TestUUIDToPgUUID(t *testing.T) {
	testID := uuid.New()

	result := UUIDToPgUUID(testID)

	assert.True(t, result.Valid)
	assert.Equal(t, [16]byte(testID), result.Bytes)
}

func TestSerializePreferences(t *testing.T) {
	tests := []struct {
		name    string
		prefs   map[string]interface{}
		wantErr bool
	}{
		{
			name: "valid preferences",
			prefs: map[string]interface{}{
				"theme":    "dark",
				"language": "en",
			},
			wantErr: false,
		},
		{
			name:    "nil preferences",
			prefs:   nil,
			wantErr: false,
		},
		{
			name:    "empty preferences",
			prefs:   map[string]interface{}{},
			wantErr: false,
		},
		{
			name: "nested preferences",
			prefs: map[string]interface{}{
				"notifications": map[string]interface{}{
					"email": true,
					"push":  false,
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SerializePreferences(tt.prefs)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, got)

			// Verify it's valid JSON
			var result map[string]interface{}
			err = json.Unmarshal(got, &result)
			require.NoError(t, err)
		})
	}
}

func TestParseOrganizationMembership(t *testing.T) {
	orgID := uuid.New()
	now := time.Now()
	slug := "test-org"

	tests := []struct {
		name  string
		input map[string]interface{}
		want  OrganizationMembership
	}{
		{
			name: "complete membership",
			input: map[string]interface{}{
				"organization_id":   orgID.String(),
				"organization_name": "Test Org",
				"organization_slug": slug,
				"organization_plan": "team",
				"user_role":         "owner",
				"joined_at":         now.Format(time.RFC3339),
			},
			want: OrganizationMembership{
				OrganizationID:   orgID,
				OrganizationName: "Test Org",
				OrganizationSlug: &slug,
				OrganizationPlan: "team",
				Role:             "owner",
				JoinedAt:         now,
			},
		},
		{
			name: "membership without slug",
			input: map[string]interface{}{
				"organization_id":   orgID.String(),
				"organization_name": "Test Org",
				"organization_slug": nil,
				"organization_plan": "free",
				"user_role":         "member",
				"joined_at":         now.Format(time.RFC3339),
			},
			want: OrganizationMembership{
				OrganizationID:   orgID,
				OrganizationName: "Test Org",
				OrganizationSlug: nil,
				OrganizationPlan: "free",
				Role:             "member",
				JoinedAt:         now,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseOrganizationMembership(tt.input)
			assert.Equal(t, tt.want.OrganizationID, got.OrganizationID)
			assert.Equal(t, tt.want.OrganizationName, got.OrganizationName)
			assert.Equal(t, tt.want.OrganizationSlug, got.OrganizationSlug)
			assert.Equal(t, tt.want.OrganizationPlan, got.OrganizationPlan)
			assert.Equal(t, tt.want.Role, got.Role)
			assert.WithinDuration(t, tt.want.JoinedAt, got.JoinedAt, time.Second)
		})
	}
}

// Helper functions

func stringPtr(s string) *string {
	return &s
}
