// Package auth provides data transfer objects for the auth module
package auth

import "encoding/json"

// GetMeResponse represents the current user profile response
type GetMeResponse struct {
	ID                  string                      `json:"id"`
	Email               string                      `json:"email"`
	FullName            *string                     `json:"full_name,omitempty"`
	AvatarURL           *string                     `json:"avatar_url,omitempty"`
	OnboardingCompleted bool                        `json:"onboarding_completed"`
	Preferences         map[string]interface{}      `json:"preferences"`
	CreatedAt           string                      `json:"created_at"`
	UpdatedAt           string                      `json:"updated_at"`
	Organizations       []OrganizationMembershipDTO `json:"organizations,omitempty"`
}

// OrganizationMembershipDTO represents a user's membership in an organization (DTO version)
type OrganizationMembershipDTO struct {
	OrganizationID   string  `json:"organization_id"`
	OrganizationName string  `json:"organization_name"`
	OrganizationSlug *string `json:"organization_slug,omitempty"`
	OrganizationPlan string  `json:"organization_plan"`
	Role             string  `json:"role"`
	JoinedAt         string  `json:"joined_at"`
}

// UpdateProfileRequest represents the request to update user profile
type UpdateProfileRequest struct {
	FullName  *string `json:"full_name,omitempty"`
	AvatarURL *string `json:"avatar_url,omitempty"`
}

// UpdateProfileResponse represents the response after updating profile
type UpdateProfileResponse struct {
	ID        string  `json:"id"`
	Email     string  `json:"email"`
	FullName  *string `json:"full_name,omitempty"`
	AvatarURL *string `json:"avatar_url,omitempty"`
	UpdatedAt string  `json:"updated_at"`
}

// CompleteOnboardingResponse represents the response after completing onboarding
type CompleteOnboardingResponse struct {
	ID                  string `json:"id"`
	Email               string `json:"email"`
	OnboardingCompleted bool   `json:"onboarding_completed"`
	UpdatedAt           string `json:"updated_at"`
}

// UpdatePreferencesRequest represents the request to update user preferences
type UpdatePreferencesRequest struct {
	Preferences map[string]interface{} `json:"preferences"`
}

// GetPreferencesResponse represents the user preferences response
type GetPreferencesResponse struct {
	Preferences map[string]interface{} `json:"preferences"`
}

// UpdatePreferencesResponse represents the response after updating preferences
type UpdatePreferencesResponse struct {
	ID          string                 `json:"id"`
	Preferences map[string]interface{} `json:"preferences"`
	UpdatedAt   string                 `json:"updated_at"`
}

// MessageResponse represents a simple message response
type MessageResponse struct {
	Message string `json:"message"`
}

// ParsePreferences safely parses JSONB preferences
func ParsePreferences(prefsBytes []byte) map[string]interface{} {
	if len(prefsBytes) == 0 {
		return make(map[string]interface{})
	}

	var prefs map[string]interface{}
	if err := json.Unmarshal(prefsBytes, &prefs); err != nil {
		return make(map[string]interface{})
	}

	return prefs
}
