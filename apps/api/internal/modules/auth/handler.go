package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/egeuysall/ryva/internal/shared/errors"
	httputil "github.com/egeuysall/ryva/internal/shared/http"
	"github.com/egeuysall/ryva/internal/shared/logger"
	"github.com/google/uuid"
)

// Handler handles HTTP requests for auth
type Handler struct {
	service *Service
}

// NewHandler creates a new auth handler
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// GetMe handles GET /api/v1/auth/me
func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract user ID from context (set by auth middleware)
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		logger.Warn(ctx, "Failed to extract user ID from context", map[string]interface{}{
			"error": err.Error(),
		})
		httputil.RespondWithError(w, r, errors.Unauthorized("authentication required"))
		return
	}

	logger.Info(ctx, "Get me request", map[string]interface{}{
		"user_id": userID.String(),
	})

	// Get user with organizations
	user, err := h.service.GetMeWithOrganizations(ctx, userID)
	if err != nil {
		logError(ctx, "Failed to get user", err, map[string]interface{}{
			"user_id": userID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	// Convert to response
	resp := toGetMeResponse(user)

	logger.Info(ctx, "Successfully retrieved user profile", map[string]interface{}{
		"user_id": userID.String(),
	})

	httputil.OK(w, r, resp)
}

// UpdateProfile handles PATCH /api/v1/auth/profile
//
//nolint:dupl // HTTP handler pattern - intentionally similar structure
func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, errors.Unauthorized("authentication required"))
		return
	}

	var req UpdateProfileRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		logger.Warn(ctx, "Invalid request body", map[string]interface{}{
			"error":   decodeErr.Error(),
			"user_id": userID.String(),
		})
		httputil.BadRequest(w, r, "Invalid request body")
		return
	}

	logger.Info(ctx, "Update profile request", map[string]interface{}{
		"user_id": userID.String(),
	})

	user, err := h.service.UpdateProfile(ctx, userID, req)
	if err != nil {
		logError(ctx, "Failed to update profile", err, map[string]interface{}{
			"user_id": userID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	resp := toUpdateProfileResponse(user)

	logger.Info(ctx, "Successfully updated user profile", map[string]interface{}{
		"user_id": userID.String(),
	})

	httputil.OK(w, r, resp)
}

// CompleteOnboarding handles POST /api/v1/auth/onboarding/complete
func (h *Handler) CompleteOnboarding(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, errors.Unauthorized("authentication required"))
		return
	}

	logger.Info(ctx, "Complete onboarding request", map[string]interface{}{
		"user_id": userID.String(),
	})

	user, err := h.service.CompleteOnboarding(ctx, userID)
	if err != nil {
		logError(ctx, "Failed to complete onboarding", err, map[string]interface{}{
			"user_id": userID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	resp := toCompleteOnboardingResponse(user)

	logger.Info(ctx, "Successfully completed onboarding", map[string]interface{}{
		"user_id": userID.String(),
	})

	httputil.OK(w, r, resp)
}

// GetPreferences handles GET /api/v1/auth/preferences
func (h *Handler) GetPreferences(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, errors.Unauthorized("authentication required"))
		return
	}

	logger.Info(ctx, "Get preferences request", map[string]interface{}{
		"user_id": userID.String(),
	})

	prefs, err := h.service.GetPreferences(ctx, userID)
	if err != nil {
		logError(ctx, "Failed to get preferences", err, map[string]interface{}{
			"user_id": userID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	resp := GetPreferencesResponse{
		Preferences: prefs,
	}

	logger.Info(ctx, "Successfully retrieved preferences", map[string]interface{}{
		"user_id": userID.String(),
	})

	httputil.OK(w, r, resp)
}

// UpdatePreferences handles PUT /api/v1/auth/preferences
//
//nolint:dupl // HTTP handler pattern - intentionally similar structure
func (h *Handler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, errors.Unauthorized("authentication required"))
		return
	}

	var req UpdatePreferencesRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		logger.Warn(ctx, "Invalid request body", map[string]interface{}{
			"error":   decodeErr.Error(),
			"user_id": userID.String(),
		})
		httputil.BadRequest(w, r, "Invalid request body")
		return
	}

	logger.Info(ctx, "Update preferences request", map[string]interface{}{
		"user_id": userID.String(),
	})

	user, err := h.service.UpdatePreferences(ctx, userID, req)
	if err != nil {
		logError(ctx, "Failed to update preferences", err, map[string]interface{}{
			"user_id": userID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	resp := toUpdatePreferencesResponse(user)

	logger.Info(ctx, "Successfully updated preferences", map[string]interface{}{
		"user_id": userID.String(),
	})

	httputil.OK(w, r, resp)
}

// Helper functions

// getUserIDFromContext extracts the user ID from the request context
func getUserIDFromContext(ctx context.Context) (uuid.UUID, error) {
	userIDStr, ok := ctx.Value("user_id").(string)
	if !ok || userIDStr == "" {
		return uuid.Nil, errors.Unauthorized("user ID not found in context")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, errors.Unauthorized("invalid user ID format")
	}

	return userID, nil
}

// logError logs an error with appropriate level
func logError(ctx context.Context, message string, err error, fields map[string]interface{}) {
	if appErr, ok := errors.AsAppError(err); ok {
		if appErr.StatusCode >= 500 {
			logger.Error(ctx, message, err, fields)
		} else {
			logger.Warn(ctx, message, fields)
		}
	} else {
		logger.Error(ctx, message, err, fields)
	}
}

// Response converters

func toGetMeResponse(user *UserWithOrganizations) *GetMeResponse {
	resp := &GetMeResponse{
		ID:                  user.ID.String(),
		Email:               user.Email,
		FullName:            user.FullName,
		AvatarURL:           user.AvatarURL,
		OnboardingCompleted: user.OnboardingCompleted,
		Preferences:         user.Preferences,
		CreatedAt:           user.CreatedAt.Format(time.RFC3339),
		UpdatedAt:           user.UpdatedAt.Format(time.RFC3339),
		Organizations:       make([]OrganizationMembershipDTO, 0, len(user.Organizations)),
	}

	for _, org := range user.Organizations {
		resp.Organizations = append(resp.Organizations, OrganizationMembershipDTO{
			OrganizationID:   org.OrganizationID.String(),
			OrganizationName: org.OrganizationName,
			OrganizationSlug: org.OrganizationSlug,
			OrganizationPlan: org.OrganizationPlan,
			Role:             org.Role,
			JoinedAt:         org.JoinedAt.Format(time.RFC3339),
		})
	}

	return resp
}

func toUpdateProfileResponse(user *User) *UpdateProfileResponse {
	return &UpdateProfileResponse{
		ID:        user.ID.String(),
		Email:     user.Email,
		FullName:  user.FullName,
		AvatarURL: user.AvatarURL,
		UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
	}
}

func toCompleteOnboardingResponse(user *User) *CompleteOnboardingResponse {
	return &CompleteOnboardingResponse{
		ID:                  user.ID.String(),
		Email:               user.Email,
		OnboardingCompleted: user.OnboardingCompleted,
		UpdatedAt:           user.UpdatedAt.Format(time.RFC3339),
	}
}

func toUpdatePreferencesResponse(user *User) *UpdatePreferencesResponse {
	return &UpdatePreferencesResponse{
		ID:          user.ID.String(),
		Preferences: user.Preferences,
		UpdatedAt:   user.UpdatedAt.Format(time.RFC3339),
	}
}
