// Package organizations provides HTTP handlers for organization management endpoints.
package organizations

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	appcontext "github.com/egeuysall/ryva/internal/shared/context"
	"github.com/egeuysall/ryva/internal/shared/errors"
	httputil "github.com/egeuysall/ryva/internal/shared/http"
	"github.com/egeuysall/ryva/internal/shared/logger"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// Handler handles HTTP requests for organizations
type Handler struct {
	service *Service
}

// NewHandler creates a new organization handler
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// CreateOrganization handles POST /api/v1/organizations
func (h *Handler) CreateOrganization(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := appcontext.GetUserID(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, err)
		return
	}

	var req CreateOrganizationRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		logger.Warn(ctx, "Invalid request body", map[string]interface{}{
			"error":   decodeErr.Error(),
			"user_id": userID.String(),
		})
		httputil.BadRequest(w, r, "Invalid request body")
		return
	}

	logger.Info(ctx, "Create organization request", map[string]interface{}{
		"user_id": userID.String(),
		"name":    req.Name,
		"plan":    req.Plan,
	})

	org, err := h.service.CreateOrganization(ctx, userID, req)
	if err != nil {
		logError(ctx, "Failed to create organization", err, map[string]interface{}{
			"user_id": userID.String(),
			"name":    req.Name,
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	resp := toCreateOrganizationResponse(org)

	logger.Info(ctx, "Successfully created organization", map[string]interface{}{
		"organization_id": org.ID.String(),
		"user_id":         userID.String(),
	})

	httputil.Created(w, r, resp)
}

// GetOrganization handles GET /api/v1/organizations/:id
func (h *Handler) GetOrganization(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := appcontext.GetUserID(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, err)
		return
	}

	orgIDStr := chi.URLParam(r, "id")
	orgID, err := uuid.Parse(orgIDStr)
	if err != nil {
		httputil.BadRequest(w, r, "Invalid organization ID")
		return
	}

	logger.Info(ctx, "Get organization request", map[string]interface{}{
		"user_id":         userID.String(),
		"organization_id": orgID.String(),
	})

	org, err := h.service.GetOrganization(ctx, userID, orgID)
	if err != nil {
		logError(ctx, "Failed to get organization", err, map[string]interface{}{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	resp := toGetOrganizationResponse(org)

	logger.Info(ctx, "Successfully retrieved organization", map[string]interface{}{
		"organization_id": orgID.String(),
		"user_id":         userID.String(),
	})

	httputil.OK(w, r, resp)
}

// UpdateOrganization handles PATCH /api/v1/organizations/:id
func (h *Handler) UpdateOrganization(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := appcontext.GetUserID(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, err)
		return
	}

	orgIDStr := chi.URLParam(r, "id")
	orgID, err := uuid.Parse(orgIDStr)
	if err != nil {
		httputil.BadRequest(w, r, "Invalid organization ID")
		return
	}

	var req UpdateOrganizationRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		logger.Warn(ctx, "Invalid request body", map[string]interface{}{
			"error":           decodeErr.Error(),
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
		})
		httputil.BadRequest(w, r, "Invalid request body")
		return
	}

	logger.Info(ctx, "Update organization request", map[string]interface{}{
		"user_id":         userID.String(),
		"organization_id": orgID.String(),
	})

	org, err := h.service.UpdateOrganization(ctx, userID, orgID, req)
	if err != nil {
		logError(ctx, "Failed to update organization", err, map[string]interface{}{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	resp := toGetOrganizationResponse(org)

	logger.Info(ctx, "Successfully updated organization", map[string]interface{}{
		"organization_id": orgID.String(),
		"user_id":         userID.String(),
	})

	httputil.OK(w, r, resp)
}

// DeleteOrganization handles DELETE /api/v1/organizations/:id
func (h *Handler) DeleteOrganization(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := appcontext.GetUserID(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, err)
		return
	}

	orgIDStr := chi.URLParam(r, "id")
	orgID, err := uuid.Parse(orgIDStr)
	if err != nil {
		httputil.BadRequest(w, r, "Invalid organization ID")
		return
	}

	logger.Info(ctx, "Delete organization request", map[string]interface{}{
		"user_id":         userID.String(),
		"organization_id": orgID.String(),
	})

	err = h.service.DeleteOrganization(ctx, userID, orgID)
	if err != nil {
		logError(ctx, "Failed to delete organization", err, map[string]interface{}{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	logger.Info(ctx, "Successfully deleted organization", map[string]interface{}{
		"organization_id": orgID.String(),
		"user_id":         userID.String(),
	})

	httputil.NoContent(w)
}

// ListUserOrganizations handles GET /api/v1/organizations
func (h *Handler) ListUserOrganizations(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := appcontext.GetUserID(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, err)
		return
	}

	logger.Info(ctx, "List user organizations request", map[string]interface{}{
		"user_id": userID.String(),
	})

	orgs, err := h.service.ListUserOrganizations(ctx, userID)
	if err != nil {
		logError(ctx, "Failed to list organizations", err, map[string]interface{}{
			"user_id": userID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	resp := make([]GetOrganizationResponse, len(orgs))
	for i := range orgs {
		resp[i] = *toGetOrganizationResponse(&orgs[i])
	}

	logger.Info(ctx, "Successfully listed organizations", map[string]interface{}{
		"user_id": userID.String(),
		"count":   len(orgs),
	})

	httputil.OK(w, r, resp)
}

// Helper functions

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

func toCreateOrganizationResponse(org *Organization) *CreateOrganizationResponse {
	return &CreateOrganizationResponse{
		ID:        org.ID.String(),
		Name:      org.Name,
		Slug:      org.Slug,
		Plan:      org.Plan,
		Role:      "owner",
		CreatedAt: org.CreatedAt.Format(time.RFC3339),
	}
}

func toGetOrganizationResponse(org *Organization) *GetOrganizationResponse {
	return &GetOrganizationResponse{
		ID:        org.ID.String(),
		Name:      org.Name,
		Slug:      org.Slug,
		Plan:      org.Plan,
		Settings:  org.Settings,
		CreatedAt: org.CreatedAt.Format(time.RFC3339),
		UpdatedAt: org.UpdatedAt.Format(time.RFC3339),
	}
}
