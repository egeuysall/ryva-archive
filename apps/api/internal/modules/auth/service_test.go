package auth

import (
	"context"
	"testing"
	"time"

	apperrors "github.com/egeuysall/ryva/internal/shared/errors"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockRepository is a mock implementation of Repository
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) GetUserByID(ctx context.Context, userID uuid.UUID) (*User, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*User), args.Error(1)
}

func (m *MockRepository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*User), args.Error(1)
}

func (m *MockRepository) GetUserWithOrganizations(ctx context.Context, userID uuid.UUID) (*UserWithOrganizations, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*UserWithOrganizations), args.Error(1)
}

func (m *MockRepository) UpdateUserProfile(ctx context.Context, userID uuid.UUID, fullName, avatarURL *string) (*User, error) {
	args := m.Called(ctx, userID, fullName, avatarURL)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*User), args.Error(1)
}

func (m *MockRepository) CompleteOnboarding(ctx context.Context, userID uuid.UUID) (*User, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*User), args.Error(1)
}

func (m *MockRepository) GetUserPreferences(ctx context.Context, userID uuid.UUID) (map[string]interface{}, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockRepository) UpdateUserPreferences(ctx context.Context, userID uuid.UUID, preferences map[string]interface{}) (*User, error) {
	args := m.Called(ctx, userID, preferences)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*User), args.Error(1)
}

func (m *MockRepository) UserExists(ctx context.Context, userID uuid.UUID) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

func (m *MockRepository) UserExistsByEmail(ctx context.Context, email string) (bool, error) {
	args := m.Called(ctx, email)
	return args.Bool(0), args.Error(1)
}

func TestNewService(t *testing.T) {
	repo := &MockRepository{}
	service := NewService(repo)
	assert.NotNil(t, service)
	assert.Equal(t, repo, service.repo)
}

func TestService_GetMe(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now()

	tests := []struct {
		name    string
		userID  uuid.UUID
		setup   func(*MockRepository)
		wantErr bool
		errType error
	}{
		{
			name:   "success",
			userID: userID,
			setup: func(m *MockRepository) {
				m.On("GetUserByID", ctx, userID).Return(&User{
					ID:                  userID,
					Email:               "test@example.com",
					OnboardingCompleted: true,
					Preferences:         map[string]interface{}{},
					CreatedAt:           now,
					UpdatedAt:           now,
				}, nil)
			},
			wantErr: false,
		},
		{
			name:   "user not found",
			userID: userID,
			setup: func(m *MockRepository) {
				m.On("GetUserByID", ctx, userID).Return(nil, apperrors.NotFound("User not found"))
			},
			wantErr: true,
			errType: apperrors.NotFound(""),
		},
		{
			name:   "database error",
			userID: userID,
			setup: func(m *MockRepository) {
				m.On("GetUserByID", ctx, userID).Return(nil, apperrors.DatabaseError("db error"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockRepository{}
			tt.setup(repo)
			service := NewService(repo)

			got, err := service.GetMe(ctx, tt.userID)
			if tt.wantErr {
				require.Error(t, err)
				if tt.errType != nil {
					assert.IsType(t, tt.errType, err)
				}
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, got)
			assert.Equal(t, userID, got.ID)
			repo.AssertExpectations(t)
		})
	}
}

func TestService_GetMeWithOrganizations(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now()

	tests := []struct {
		name    string
		userID  uuid.UUID
		setup   func(*MockRepository)
		wantErr bool
	}{
		{
			name:   "success",
			userID: userID,
			setup: func(m *MockRepository) {
				m.On("GetUserWithOrganizations", ctx, userID).Return(&UserWithOrganizations{
					User: User{
						ID:                  userID,
						Email:               "test@example.com",
						OnboardingCompleted: true,
						Preferences:         map[string]interface{}{},
						CreatedAt:           now,
						UpdatedAt:           now,
					},
					Organizations: []OrganizationMembership{},
				}, nil)
			},
			wantErr: false,
		},
		{
			name:   "user not found",
			userID: userID,
			setup: func(m *MockRepository) {
				m.On("GetUserWithOrganizations", ctx, userID).Return(nil, apperrors.NotFound("User not found"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockRepository{}
			tt.setup(repo)
			service := NewService(repo)

			got, err := service.GetMeWithOrganizations(ctx, tt.userID)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, got)
			assert.Equal(t, userID, got.ID)
			repo.AssertExpectations(t)
		})
	}
}

func TestService_UpdateProfile(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now()

	validName := "John Doe"
	emptyName := ""
	longName := string(make([]byte, 256))
	validAvatar := "https://example.com/avatar.jpg"
	invalidAvatar := "not-a-url"
	longAvatar := "https://example.com/" + string(make([]byte, 500))

	tests := []struct {
		name    string
		userID  uuid.UUID
		req     UpdateProfileRequest
		setup   func(*MockRepository)
		wantErr bool
		errMsg  string
	}{
		{
			name:   "success - update both fields",
			userID: userID,
			req: UpdateProfileRequest{
				FullName:  &validName,
				AvatarURL: &validAvatar,
			},
			setup: func(m *MockRepository) {
				m.On("UpdateUserProfile", ctx, userID, &validName, &validAvatar).Return(&User{
					ID:        userID,
					Email:     "test@example.com",
					FullName:  &validName,
					AvatarURL: &validAvatar,
					UpdatedAt: now,
				}, nil)
			},
			wantErr: false,
		},
		{
			name:   "success - update only name",
			userID: userID,
			req: UpdateProfileRequest{
				FullName: &validName,
			},
			setup: func(m *MockRepository) {
				m.On("UpdateUserProfile", ctx, userID, &validName, (*string)(nil)).Return(&User{
					ID:        userID,
					Email:     "test@example.com",
					FullName:  &validName,
					UpdatedAt: now,
				}, nil)
			},
			wantErr: false,
		},
		{
			name:   "success - update only avatar",
			userID: userID,
			req: UpdateProfileRequest{
				AvatarURL: &validAvatar,
			},
			setup: func(m *MockRepository) {
				m.On("UpdateUserProfile", ctx, userID, (*string)(nil), &validAvatar).Return(&User{
					ID:        userID,
					Email:     "test@example.com",
					AvatarURL: &validAvatar,
					UpdatedAt: now,
				}, nil)
			},
			wantErr: false,
		},
		{
			name:   "error - empty name",
			userID: userID,
			req: UpdateProfileRequest{
				FullName: &emptyName,
			},
			setup:   func(_ *MockRepository) {},
			wantErr: true,
			errMsg:  "full name cannot be empty",
		},
		{
			name:   "error - name too long",
			userID: userID,
			req: UpdateProfileRequest{
				FullName: &longName,
			},
			setup:   func(_ *MockRepository) {},
			wantErr: true,
			errMsg:  "full name cannot exceed 255 characters",
		},
		{
			name:   "error - invalid avatar URL",
			userID: userID,
			req: UpdateProfileRequest{
				AvatarURL: &invalidAvatar,
			},
			setup:   func(_ *MockRepository) {},
			wantErr: true,
			errMsg:  "avatar URL must be a valid HTTP(S) URL",
		},
		{
			name:   "error - avatar URL too long",
			userID: userID,
			req: UpdateProfileRequest{
				AvatarURL: &longAvatar,
			},
			setup:   func(_ *MockRepository) {},
			wantErr: true,
			errMsg:  "avatar URL cannot exceed 500 characters",
		},
		{
			name:    "error - no fields provided",
			userID:  userID,
			req:     UpdateProfileRequest{},
			setup:   func(_ *MockRepository) {},
			wantErr: true,
			errMsg:  "at least one field must be provided for update",
		},
		{
			name:   "error - user not found",
			userID: userID,
			req: UpdateProfileRequest{
				FullName: &validName,
			},
			setup: func(m *MockRepository) {
				m.On("UpdateUserProfile", ctx, userID, &validName, (*string)(nil)).Return(nil, apperrors.NotFound("User not found"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockRepository{}
			tt.setup(repo)
			service := NewService(repo)

			got, err := service.UpdateProfile(ctx, tt.userID, tt.req)
			if tt.wantErr {
				require.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, got)
			repo.AssertExpectations(t)
		})
	}
}

func TestService_CompleteOnboarding(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now()

	tests := []struct {
		name    string
		userID  uuid.UUID
		setup   func(*MockRepository)
		wantErr bool
		errMsg  string
	}{
		{
			name:   "success",
			userID: userID,
			setup: func(m *MockRepository) {
				m.On("GetUserByID", ctx, userID).Return(&User{
					ID:                  userID,
					Email:               "test@example.com",
					OnboardingCompleted: false,
					CreatedAt:           now,
					UpdatedAt:           now,
				}, nil)
				m.On("CompleteOnboarding", ctx, userID).Return(&User{
					ID:                  userID,
					Email:               "test@example.com",
					OnboardingCompleted: true,
					CreatedAt:           now,
					UpdatedAt:           now,
				}, nil)
			},
			wantErr: false,
		},
		{
			name:   "error - already completed",
			userID: userID,
			setup: func(m *MockRepository) {
				m.On("GetUserByID", ctx, userID).Return(&User{
					ID:                  userID,
					Email:               "test@example.com",
					OnboardingCompleted: true,
					CreatedAt:           now,
					UpdatedAt:           now,
				}, nil)
			},
			wantErr: true,
			errMsg:  "onboarding already completed",
		},
		{
			name:   "error - user not found",
			userID: userID,
			setup: func(m *MockRepository) {
				m.On("GetUserByID", ctx, userID).Return(nil, apperrors.NotFound("User not found"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockRepository{}
			tt.setup(repo)
			service := NewService(repo)

			got, err := service.CompleteOnboarding(ctx, tt.userID)
			if tt.wantErr {
				require.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, got)
			assert.True(t, got.OnboardingCompleted)
			repo.AssertExpectations(t)
		})
	}
}

func TestService_GetPreferences(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()

	tests := []struct {
		name    string
		userID  uuid.UUID
		setup   func(*MockRepository)
		wantErr bool
	}{
		{
			name:   "success",
			userID: userID,
			setup: func(m *MockRepository) {
				m.On("GetUserPreferences", ctx, userID).Return(map[string]interface{}{
					"theme": "dark",
				}, nil)
			},
			wantErr: false,
		},
		{
			name:   "error - user not found",
			userID: userID,
			setup: func(m *MockRepository) {
				m.On("GetUserPreferences", ctx, userID).Return(nil, apperrors.NotFound("User not found"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockRepository{}
			tt.setup(repo)
			service := NewService(repo)

			got, err := service.GetPreferences(ctx, tt.userID)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, got)
			repo.AssertExpectations(t)
		})
	}
}

func TestService_UpdatePreferences(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now()

	validPrefs := map[string]interface{}{
		"theme":    "dark",
		"language": "en",
	}

	nestedPrefs := map[string]interface{}{
		"notifications": map[string]interface{}{
			"email": true,
			"push":  false,
		},
	}

	tests := []struct {
		name    string
		userID  uuid.UUID
		req     UpdatePreferencesRequest
		setup   func(*MockRepository)
		wantErr bool
		errMsg  string
	}{
		{
			name:   "success - simple preferences",
			userID: userID,
			req: UpdatePreferencesRequest{
				Preferences: validPrefs,
			},
			setup: func(m *MockRepository) {
				m.On("UpdateUserPreferences", ctx, userID, validPrefs).Return(&User{
					ID:          userID,
					Email:       "test@example.com",
					Preferences: validPrefs,
					UpdatedAt:   now,
				}, nil)
			},
			wantErr: false,
		},
		{
			name:   "success - nested preferences",
			userID: userID,
			req: UpdatePreferencesRequest{
				Preferences: nestedPrefs,
			},
			setup: func(m *MockRepository) {
				m.On("UpdateUserPreferences", ctx, userID, nestedPrefs).Return(&User{
					ID:          userID,
					Email:       "test@example.com",
					Preferences: nestedPrefs,
					UpdatedAt:   now,
				}, nil)
			},
			wantErr: false,
		},
		{
			name:   "success - empty preferences",
			userID: userID,
			req: UpdatePreferencesRequest{
				Preferences: map[string]interface{}{},
			},
			setup: func(m *MockRepository) {
				m.On("UpdateUserPreferences", ctx, userID, map[string]interface{}{}).Return(&User{
					ID:          userID,
					Email:       "test@example.com",
					Preferences: map[string]interface{}{},
					UpdatedAt:   now,
				}, nil)
			},
			wantErr: false,
		},
		{
			name:   "error - nil preferences",
			userID: userID,
			req: UpdatePreferencesRequest{
				Preferences: nil,
			},
			setup:   func(_ *MockRepository) {},
			wantErr: true,
			errMsg:  "preferences cannot be null",
		},
		{
			name:   "error - user not found",
			userID: userID,
			req: UpdatePreferencesRequest{
				Preferences: validPrefs,
			},
			setup: func(m *MockRepository) {
				m.On("UpdateUserPreferences", ctx, userID, validPrefs).Return(nil, apperrors.NotFound("User not found"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockRepository{}
			tt.setup(repo)
			service := NewService(repo)

			got, err := service.UpdatePreferences(ctx, tt.userID, tt.req)
			if tt.wantErr {
				require.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, got)
			repo.AssertExpectations(t)
		})
	}
}

func TestValidatePreferences(t *testing.T) {
	tests := []struct {
		name    string
		prefs   map[string]interface{}
		wantErr bool
	}{
		{
			name: "valid - simple types",
			prefs: map[string]interface{}{
				"theme":    "dark",
				"language": "en",
				"fontSize": 14,
				"enabled":  true,
			},
			wantErr: false,
		},
		{
			name: "valid - nested object",
			prefs: map[string]interface{}{
				"notifications": map[string]interface{}{
					"email": true,
					"push":  false,
				},
			},
			wantErr: false,
		},
		{
			name: "valid - array",
			prefs: map[string]interface{}{
				"tags": []interface{}{"tag1", "tag2"},
			},
			wantErr: false,
		},
		{
			name: "valid - null value",
			prefs: map[string]interface{}{
				"theme": nil,
			},
			wantErr: false,
		},
		{
			name: "valid - numbers",
			prefs: map[string]interface{}{
				"int":   42,
				"float": 3.14,
			},
			wantErr: false,
		},
		{
			name:    "valid - empty map",
			prefs:   map[string]interface{}{},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePreferences(tt.prefs)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
