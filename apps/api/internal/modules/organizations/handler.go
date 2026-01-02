// Package organizations provides HTTP handlers for organization management endpoints.
package organizations

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	appcontext "github.com/egeuysall/ryva/internal/shared/appcontext"
	"github.com/egeuysall/ryva/internal/shared/apperrors"
	httputil "github.com/egeuysall/ryva/internal/shared/httputil"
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
		logger.Warn(ctx, "Invalid request body", map[string]any{
			"error":   decodeErr.Error(),
			"user_id": userID.String(),
		})
		httputil.BadRequest(w, r, "Invalid request body")
		return
	}

	logger.Info(ctx, "Create organization request", map[string]any{
		"user_id": userID.String(),
		"name":    req.Name,
		"plan":    req.Plan,
	})

	org, err := h.service.CreateOrganization(ctx, userID, req)
	if err != nil {
		logError(ctx, "Failed to create organization", err, map[string]any{
			"user_id": userID.String(),
			"name":    req.Name,
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	resp := toCreateOrganizationResponse(org)

	logger.Info(ctx, "Successfully created organization", map[string]any{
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

	logger.Info(ctx, "Get organization request", map[string]any{
		"user_id":         userID.String(),
		"organization_id": orgID.String(),
	})

	org, err := h.service.GetOrganization(ctx, userID, orgID)
	if err != nil {
		logError(ctx, "Failed to get organization", err, map[string]any{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	resp := toGetOrganizationResponse(org)

	logger.Info(ctx, "Successfully retrieved organization", map[string]any{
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
		logger.Warn(ctx, "Invalid request body", map[string]any{
			"error":           decodeErr.Error(),
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
		})
		httputil.BadRequest(w, r, "Invalid request body")
		return
	}

	logger.Info(ctx, "Update organization request", map[string]any{
		"user_id":         userID.String(),
		"organization_id": orgID.String(),
	})

	org, err := h.service.UpdateOrganization(ctx, userID, orgID, req)
	if err != nil {
		logError(ctx, "Failed to update organization", err, map[string]any{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	resp := toGetOrganizationResponse(org)

	logger.Info(ctx, "Successfully updated organization", map[string]any{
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

	logger.Info(ctx, "Delete organization request", map[string]any{
		"user_id":         userID.String(),
		"organization_id": orgID.String(),
	})

	err = h.service.DeleteOrganization(ctx, userID, orgID)
	if err != nil {
		logError(ctx, "Failed to delete organization", err, map[string]any{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	logger.Info(ctx, "Successfully deleted organization", map[string]any{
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

	logger.Info(ctx, "List user organizations request", map[string]any{
		"user_id": userID.String(),
	})

	orgs, err := h.service.ListUserOrganizations(ctx, userID)
	if err != nil {
		logError(ctx, "Failed to list organizations", err, map[string]any{
			"user_id": userID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	resp := make([]GetOrganizationResponse, len(orgs))
	for i := range orgs {
		resp[i] = *toGetOrganizationResponse(&orgs[i])
	}

	logger.Info(ctx, "Successfully listed organizations", map[string]any{
		"user_id": userID.String(),
		"count":   len(orgs),
	})

	httputil.OK(w, r, resp)
}

// InviteMember handles POST /api/v1/organizations/:id/invitations
func (h *Handler) InviteMember(w http.ResponseWriter, r *http.Request) {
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

	var req InviteMemberRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		logger.Warn(ctx, "Invalid request body", map[string]any{
			"error":           decodeErr.Error(),
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
		})
		httputil.BadRequest(w, r, "Invalid request body")
		return
	}

	logger.Info(ctx, "Invite member request", map[string]any{
		"user_id":         userID.String(),
		"organization_id": orgID.String(),
		"email":           req.Email,
		"role":            req.Role,
	})

	invitation, err := h.service.InviteMember(ctx, userID, orgID, req)
	if err != nil {
		logError(ctx, "Failed to invite member", err, map[string]any{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
			"email":           req.Email,
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	logger.Info(ctx, "Successfully invited member", map[string]any{
		"invitation_id":   invitation.InvitationID,
		"organization_id": orgID.String(),
		"user_id":         userID.String(),
		"email":           invitation.Email,
	})

	httputil.Created(w, r, invitation)
}

// ListPendingInvitations handles GET /api/v1/organizations/:id/invitations
func (h *Handler) ListPendingInvitations(w http.ResponseWriter, r *http.Request) {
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

	logger.Info(ctx, "List pending invitations request", map[string]any{
		"user_id":         userID.String(),
		"organization_id": orgID.String(),
	})

	invitations, err := h.service.ListPendingInvitations(ctx, userID, orgID)
	if err != nil {
		logError(ctx, "Failed to list pending invitations", err, map[string]any{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	logger.Info(ctx, "Successfully listed pending invitations", map[string]any{
		"organization_id": orgID.String(),
		"user_id":         userID.String(),
		"count":           invitations.Total,
	})

	httputil.OK(w, r, invitations)
}

// CancelInvitation handles DELETE /api/v1/organizations/:id/invitations/:invitationId
func (h *Handler) CancelInvitation(w http.ResponseWriter, r *http.Request) {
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

	invitationIDStr := chi.URLParam(r, "invitationId")
	invitationID, err := uuid.Parse(invitationIDStr)
	if err != nil {
		httputil.BadRequest(w, r, "Invalid invitation ID")
		return
	}

	logger.Info(ctx, "Cancel invitation request", map[string]any{
		"user_id":         userID.String(),
		"organization_id": orgID.String(),
		"invitation_id":   invitationID.String(),
	})

	err = h.service.CancelInvitation(ctx, userID, orgID, invitationID)
	if err != nil {
		logError(ctx, "Failed to cancel invitation", err, map[string]any{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
			"invitation_id":   invitationID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	logger.Info(ctx, "Successfully canceled invitation", map[string]any{
		"invitation_id":   invitationID.String(),
		"organization_id": orgID.String(),
		"user_id":         userID.String(),
	})

	httputil.NoContent(w)
}

// ResendInvitation handles POST /api/v1/organizations/:id/invitations/:invitationId/resend
func (h *Handler) ResendInvitation(w http.ResponseWriter, r *http.Request) {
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

	invitationIDStr := chi.URLParam(r, "invitationId")
	invitationID, err := uuid.Parse(invitationIDStr)
	if err != nil {
		httputil.BadRequest(w, r, "Invalid invitation ID")
		return
	}

	logger.Info(ctx, "Resend invitation request", map[string]any{
		"user_id":         userID.String(),
		"organization_id": orgID.String(),
		"invitation_id":   invitationID.String(),
	})

	invitation, err := h.service.ResendInvitation(ctx, userID, orgID, invitationID)
	if err != nil {
		logError(ctx, "Failed to resend invitation", err, map[string]any{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
			"invitation_id":   invitationID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	logger.Info(ctx, "Successfully resent invitation", map[string]any{
		"old_invitation_id": invitationID.String(),
		"new_invitation_id": invitation.InvitationID,
		"organization_id":   orgID.String(),
		"user_id":           userID.String(),
	})

	httputil.OK(w, r, invitation)
}

// ListUserInvitations handles GET /api/v1/invitations
func (h *Handler) ListUserInvitations(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := appcontext.GetUserID(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, err)
		return
	}

	// Get user email from context (set by auth middleware)
	userEmail, err := appcontext.GetUserEmail(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, err)
		return
	}

	logger.Info(ctx, "List user invitations request", map[string]any{
		"user_id": userID.String(),
		"email":   userEmail,
	})

	invitations, err := h.service.ListUserInvitations(ctx, userID, userEmail)
	if err != nil {
		logError(ctx, "Failed to list user invitations", err, map[string]any{
			"user_id": userID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	logger.Info(ctx, "Successfully listed user invitations", map[string]any{
		"user_id": userID.String(),
		"count":   invitations.Total,
	})

	httputil.OK(w, r, invitations)
}

// AcceptInvitation handles POST /api/v1/invitations/:id/accept
func (h *Handler) AcceptInvitation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := appcontext.GetUserID(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, err)
		return
	}

	userEmail, err := appcontext.GetUserEmail(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, err)
		return
	}

	invitationIDStr := chi.URLParam(r, "id")
	invitationID, err := uuid.Parse(invitationIDStr)
	if err != nil {
		httputil.BadRequest(w, r, "Invalid invitation ID")
		return
	}

	logger.Info(ctx, "Accept invitation request", map[string]any{
		"user_id":       userID.String(),
		"invitation_id": invitationID.String(),
	})

	response, err := h.service.AcceptInvitation(ctx, userID, invitationID, userEmail)
	if err != nil {
		logError(ctx, "Failed to accept invitation", err, map[string]any{
			"user_id":       userID.String(),
			"invitation_id": invitationID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	logger.Info(ctx, "Successfully accepted invitation", map[string]any{
		"invitation_id":   invitationID.String(),
		"user_id":         userID.String(),
		"organization_id": response.OrganizationID,
	})

	httputil.OK(w, r, response)
}

// DeclineInvitation handles POST /api/v1/invitations/:id/decline
func (h *Handler) DeclineInvitation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := appcontext.GetUserID(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, err)
		return
	}

	userEmail, err := appcontext.GetUserEmail(ctx)
	if err != nil {
		httputil.RespondWithError(w, r, err)
		return
	}

	invitationIDStr := chi.URLParam(r, "id")
	invitationID, err := uuid.Parse(invitationIDStr)
	if err != nil {
		httputil.BadRequest(w, r, "Invalid invitation ID")
		return
	}

	logger.Info(ctx, "Decline invitation request", map[string]any{
		"user_id":       userID.String(),
		"invitation_id": invitationID.String(),
	})

	err = h.service.DeclineInvitation(ctx, userID, invitationID, userEmail)
	if err != nil {
		logError(ctx, "Failed to decline invitation", err, map[string]any{
			"user_id":       userID.String(),
			"invitation_id": invitationID.String(),
		})
		httputil.RespondWithError(w, r, err)
		return
	}

	logger.Info(ctx, "Successfully declined invitation", map[string]any{
		"invitation_id": invitationID.String(),
		"user_id":       userID.String(),
	})

	httputil.NoContent(w)
}

// Helper functions

func logError(ctx context.Context, message string, err error, fields map[string]any) {
	if appErr, ok := apperrors.AsAppError(err); ok {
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
