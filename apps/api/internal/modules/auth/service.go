package auth

import (
	"context"
	"strings"

	apperrors "github.com/egeuysall/ryva/internal/shared/errors"
	"github.com/google/uuid"
)

// Service handles auth business logic
type Service struct {
	repo RepositoryInterface
}

// NewService creates a new auth service
func NewService(repo RepositoryInterface) *Service {
	return &Service{
		repo: repo,
	}
}

// GetMe retrieves the current user's profile
func (s *Service) GetMe(ctx context.Context, userID uuid.UUID) (*User, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// GetMeWithOrganizations retrieves the current user with their organizations
func (s *Service) GetMeWithOrganizations(ctx context.Context, userID uuid.UUID) (*UserWithOrganizations, error) {
	user, err := s.repo.GetUserWithOrganizations(ctx, userID)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// UpdateProfile updates a user's profile information
func (s *Service) UpdateProfile(ctx context.Context, userID uuid.UUID, req UpdateProfileRequest) (*User, error) {
	// Validate inputs
	if req.FullName != nil {
		trimmed := strings.TrimSpace(*req.FullName)
		if trimmed == "" {
			return nil, apperrors.InvalidInput("full name cannot be empty")
		}
		if len(trimmed) > 255 {
			return nil, apperrors.InvalidInput("full name cannot exceed 255 characters")
		}
		req.FullName = &trimmed
	}

	if req.AvatarURL != nil {
		trimmed := strings.TrimSpace(*req.AvatarURL)
		if trimmed == "" {
			// Empty string means remove avatar
			req.AvatarURL = nil
		} else {
			if len(trimmed) > 500 {
				return nil, apperrors.InvalidInput("avatar URL cannot exceed 500 characters")
			}
			// Basic URL validation
			if !strings.HasPrefix(trimmed, "http://") && !strings.HasPrefix(trimmed, "https://") {
				return nil, apperrors.InvalidInput("avatar URL must be a valid HTTP(S) URL")
			}
			req.AvatarURL = &trimmed
		}
	}

	// Check if at least one field is being updated
	if req.FullName == nil && req.AvatarURL == nil {
		return nil, apperrors.InvalidInput("at least one field must be provided for update")
	}

	// Update the profile
	user, err := s.repo.UpdateUserProfile(ctx, userID, req.FullName, req.AvatarURL)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// CompleteOnboarding marks a user's onboarding as complete
func (s *Service) CompleteOnboarding(ctx context.Context, userID uuid.UUID) (*User, error) {
	// Check if user exists
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Check if onboarding is already completed
	if user.OnboardingCompleted {
		return nil, apperrors.BusinessRuleViolation("onboarding already completed")
	}

	// Mark onboarding as complete
	updatedUser, err := s.repo.CompleteOnboarding(ctx, userID)
	if err != nil {
		return nil, err
	}

	return updatedUser, nil
}

// GetPreferences retrieves a user's preferences
func (s *Service) GetPreferences(ctx context.Context, userID uuid.UUID) (map[string]interface{}, error) {
	prefs, err := s.repo.GetUserPreferences(ctx, userID)
	if err != nil {
		return nil, err
	}

	return prefs, nil
}

// UpdatePreferences updates a user's preferences
func (s *Service) UpdatePreferences(ctx context.Context, userID uuid.UUID, req UpdatePreferencesRequest) (*User, error) {
	// Validate preferences
	if req.Preferences == nil {
		return nil, apperrors.InvalidInput("preferences cannot be null")
	}

	// Validate that preferences is a valid map
	if err := validatePreferences(req.Preferences); err != nil {
		return nil, err
	}

	// Update preferences
	user, err := s.repo.UpdateUserPreferences(ctx, userID, req.Preferences)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// validatePreferences validates the preferences structure
func validatePreferences(prefs map[string]interface{}) error {
	// Check for common preference keys and validate their types
	validKeys := map[string]bool{
		"theme":               true,
		"language":            true,
		"timezone":            true,
		"notifications":       true,
		"email_notifications": true,
		"push_notifications":  true,
	}

	for key, value := range prefs {
		// Allow any string key (validKeys check removed as all keys are allowed)
		_ = validKeys[key]

		// Validate value types (must be JSON-serializable)
		switch v := value.(type) {
		case string, int, int64, float64, bool, nil:
			// Valid primitive types
		case map[string]interface{}:
			// Nested object - recursively validate
			if err := validatePreferences(v); err != nil {
				return err
			}
		case []interface{}:
			// Arrays are allowed
		default:
			return apperrors.InvalidInput("preferences contain invalid data types")
		}
	}

	return nil
}
