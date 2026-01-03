package organizations

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	dbauth "github.com/egeuysall/ryva/internal/db/auth"
	"github.com/egeuysall/ryva/internal/db/organizations"
	"github.com/egeuysall/ryva/internal/shared/apperrors"
	"github.com/egeuysall/ryva/internal/shared/email"
	"github.com/egeuysall/ryva/internal/shared/logger"
	"github.com/egeuysall/ryva/internal/shared/stringutil"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// AuthQueries defines the interface for auth-related database operations
type AuthQueries interface {
	GetUserByEmail(ctx context.Context, email string) (dbauth.User, error)
	GetUserByID(ctx context.Context, id pgtype.UUID) (dbauth.User, error)
	GetUserPreferences(ctx context.Context, userID pgtype.UUID) ([]byte, error)
}

// NotificationService defines the interface for sending notifications
type NotificationService interface {
	SendNotification(ctx context.Context, req email.NotificationRequest) error
}

const (
	planFree       = "free"
	planTeam       = "team"
	planEnterprise = "enterprise"
	roleOwner      = "owner"
	roleAdmin      = "admin"
)

// Service handles organization business logic
type Service struct {
	repo             Repository
	authQueries      AuthQueries
	notificationSvc  NotificationService
	templateRenderer *email.TemplateRenderer
}

// NewService creates a new organization service
func NewService(repo Repository, authQueries AuthQueries, notificationSvc NotificationService, templateRenderer *email.TemplateRenderer) *Service {
	return &Service{
		repo:             repo,
		authQueries:      authQueries,
		notificationSvc:  notificationSvc,
		templateRenderer: templateRenderer,
	}
}

// CreateOrganization creates a new organization with the specified parameters.
// It validates the plan, checks user limits, validates slugs, and creates the organization in the database.
//
//nolint:gocyclo // Complex business logic with multiple validation steps
func (s *Service) CreateOrganization(ctx context.Context, userID uuid.UUID, req CreateOrganizationRequest) (*Organization, error) {
	// Validate plan
	if req.Plan != planFree && req.Plan != planTeam && req.Plan != planEnterprise {
		return nil, apperrors.ValidationFailed("Invalid plan: must be one of free, team, enterprise").
			WithDetails("plan", "must be one of: free, team, enterprise")
	}

	// Check total organization limit per user (10 organizations maximum)
	existingOrgs, err := s.repo.ListUserOrganizations(ctx, userID)
	if err != nil {
		logger.Error(ctx, "Failed to check existing organizations", err, map[string]any{
			"user_id": userID.String(),
		})
		return nil, apperrors.Internal("Failed to validate organization limit")
	}
	if len(existingOrgs) >= 10 {
		return nil, apperrors.ValidationFailed("Maximum 10 organizations per user").
			WithDetails("limit", "you have reached the maximum number of organizations allowed per user")
	}

	// Auto-generate slug for paid plans from organization name
	var slugPgtype pgtype.Text
	if req.Plan != planFree {
		// Generate slug from name
		generatedSlug := stringutil.GenerateSlug(req.Name)
		if generatedSlug == "" {
			return nil, apperrors.ValidationFailed("Could not generate a valid subdomain from organization name").
				WithDetails("name", "please use a name with alphanumeric characters")
		}

		// Check if subdomain is reserved
		reserved, reservedErr := s.repo.IsSubdomainReserved(ctx, generatedSlug)
		if reservedErr != nil {
			logger.Error(ctx, "Failed to check if subdomain is reserved", reservedErr, map[string]any{
				"slug": generatedSlug,
			})
			return nil, apperrors.Internal("Failed to validate subdomain")
		}
		if reserved {
			return nil, apperrors.ValidationFailed("Subdomain not available").
				WithDetails("slug", "the generated subdomain is reserved, please use a different organization name")
		}

		// Check if subdomain is available (not already taken)
		available, availErr := s.repo.IsSubdomainAvailable(ctx, generatedSlug)
		if availErr != nil {
			logger.Error(ctx, "Failed to check if subdomain is available", availErr, map[string]any{
				"slug": generatedSlug,
			})
			return nil, apperrors.Internal("Failed to validate subdomain")
		}
		if !available {
			// Try adding a numeric suffix
			baseSlug := generatedSlug
			found := false
			for i := 2; i <= 10; i++ {
				candidateSlug := fmt.Sprintf("%s-%d", baseSlug, i)
				if len(candidateSlug) > 63 {
					break
				}
				available, availErr := s.repo.IsSubdomainAvailable(ctx, candidateSlug)
				if availErr != nil {
					continue
				}
				if available {
					generatedSlug = candidateSlug
					found = true
					break
				}
			}
			if !found {
				return nil, apperrors.ValidationFailed("Subdomain not available").
					WithDetails("slug", "the generated subdomain is already taken, please use a different organization name")
			}
		}

		slugPgtype = pgtype.Text{String: generatedSlug, Valid: true}
		logger.Info(ctx, "Generated slug for organization", map[string]any{
			"name": req.Name,
			"slug": generatedSlug,
		})
	}

	// Explicitly convert plan to OrganizationPlan enum
	var planEnum organizations.OrganizationPlan
	switch req.Plan {
	case "free":
		planEnum = organizations.OrganizationPlanFree
	case "team":
		planEnum = organizations.OrganizationPlanTeam
	case "enterprise":
		planEnum = organizations.OrganizationPlanEnterprise
	default:
		return nil, apperrors.ValidationFailed("Invalid plan").WithDetails("plan", "must be one of: free, team, enterprise")
	}

	params := organizations.CreateOrganizationParams{
		Name:      req.Name,
		Slug:      slugPgtype,
		Plan:      planEnum,
		CreatedBy: pgtype.UUID{Bytes: userID, Valid: true},
	}

	logger.Info(ctx, "Creating organization with params", map[string]any{
		"user_id":    userID.String(),
		"name":       params.Name,
		"plan":       string(params.Plan),
		"slug_valid": slugPgtype.Valid,
		"slug_value": slugPgtype.String,
	})

	org, err := s.repo.CreateOrganization(ctx, params)
	if err != nil {
		logger.Error(ctx, "Failed to create organization", err, map[string]any{
			"user_id":    userID.String(),
			"name":       req.Name,
			"plan":       req.Plan,
			"slug_valid": slugPgtype.Valid,
			"slug_value": slugPgtype.String,
		})
		return nil, apperrors.Internal("Failed to create organization")
	}

	// Note: The creator is automatically added as owner via database trigger
	// See: on_organization_created trigger in organization_members migration

	logger.Info(ctx, "Organization created successfully", map[string]any{
		"organization_id": uuid.UUID(org.ID.Bytes).String(),
		"user_id":         userID.String(),
		"plan":            req.Plan,
	})

	return toDomainOrganization(org), nil
}

// GetOrganization retrieves an organization by ID
func (s *Service) GetOrganization(ctx context.Context, userID, orgID uuid.UUID) (*Organization, error) {
	// Check if user is a member of the organization
	isMember, err := s.repo.IsOrganizationMember(ctx, userID, orgID)
	if err != nil {
		logger.Error(ctx, "Failed to check organization membership", err, map[string]any{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
		})
		return nil, apperrors.Internal("Failed to verify organization access")
	}

	if !isMember {
		return nil, apperrors.Forbidden("You do not have access to this organization")
	}

	org, err := s.repo.GetOrganizationByID(ctx, orgID)
	if err != nil {
		logger.Error(ctx, "Failed to get organization", err, map[string]any{
			"organization_id": orgID.String(),
		})
		return nil, apperrors.NotFound("Organization not found")
	}

	return toDomainOrganization(org), nil
}

// UpdateOrganization updates an organization
//
//nolint:gocyclo // Complex business logic with multiple validation steps
func (s *Service) UpdateOrganization(ctx context.Context, userID, orgID uuid.UUID, req UpdateOrganizationRequest) (*Organization, error) {
	// Check if user has permission (must be owner or admin)
	// Get the member to check their role
	member, err := s.repo.GetOrganizationMember(ctx, organizations.GetOrganizationMemberParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		UserID:         pgtype.UUID{Bytes: userID, Valid: true},
	})
	if err != nil {
		return nil, apperrors.Forbidden("You do not have access to this organization")
	}

	role := string(member.Role)
	if role != roleOwner && role != roleAdmin {
		return nil, apperrors.Forbidden("Only owners and admins can update organizations")
	}

	// Get current organization
	currentOrg, err := s.repo.GetOrganizationByID(ctx, orgID)
	if err != nil {
		return nil, apperrors.Internal("Failed to get organization")
	}

	// Validate and prepare update params
	params := organizations.UpdateOrganizationParams{
		ID: pgtype.UUID{Bytes: orgID, Valid: true},
	}

	// If name is being updated and org has a slug (paid plan), regenerate slug
	if req.Name != nil && *req.Name != currentOrg.Name {
		params.Name = pgtype.Text{String: *req.Name, Valid: true}

		// If organization has a slug (paid plan), regenerate it from new name
		if currentOrg.Slug.Valid && currentOrg.Slug.String != "" {
			logger.Info(ctx, "Regenerating slug for name change", map[string]any{
				"organization_id": orgID.String(),
				"old_name":        currentOrg.Name,
				"new_name":        *req.Name,
				"old_slug":        currentOrg.Slug.String,
			})

			// Generate new slug from new name
			newSlug := stringutil.GenerateSlug(*req.Name)
			if newSlug == "" {
				return nil, apperrors.ValidationFailed("Could not generate a valid subdomain from organization name").
					WithDetails("name", "please use a name with alphanumeric characters")
			}

			// Check if new slug is different from current slug
			if newSlug != currentOrg.Slug.String {
				// Check if reserved
				reserved, reservedErr := s.repo.IsSubdomainReserved(ctx, newSlug)
				if reservedErr != nil {
					logger.Error(ctx, "Failed to check if subdomain is reserved", reservedErr, map[string]any{
						"slug": newSlug,
					})
					return nil, apperrors.Internal("Failed to validate subdomain")
				}
				if reserved {
					return nil, apperrors.ValidationFailed("Cannot use this organization name").
						WithDetails("name", "the generated subdomain is reserved, please use a different name")
				}

				// Check if available
				available, availErr := s.repo.IsSubdomainAvailable(ctx, newSlug)
				if availErr != nil {
					logger.Error(ctx, "Failed to check if subdomain is available", availErr, map[string]any{
						"slug": newSlug,
					})
					return nil, apperrors.Internal("Failed to validate subdomain")
				}

				if !available {
					// Try adding numeric suffix
					baseSlug := newSlug
					found := false
					for i := 2; i <= 10; i++ {
						candidateSlug := fmt.Sprintf("%s-%d", baseSlug, i)
						if len(candidateSlug) > 63 {
							break
						}
						available, availErr := s.repo.IsSubdomainAvailable(ctx, candidateSlug)
						if availErr != nil {
							continue
						}
						if available {
							newSlug = candidateSlug
							found = true
							break
						}
					}
					if !found {
						return nil, apperrors.ValidationFailed("Cannot use this organization name").
							WithDetails("name", "the generated subdomain and all variations are already taken, please use a different name")
					}
				}

				// Set new slug
				params.Slug = pgtype.Text{String: newSlug, Valid: true}

				logger.Info(ctx, "Generated new slug for organization", map[string]any{
					"organization_id": orgID.String(),
					"old_slug":        currentOrg.Slug.String,
					"new_slug":        newSlug,
				})
			} else {
				logger.Info(ctx, "Slug unchanged (same as before)", map[string]any{
					"organization_id": orgID.String(),
					"slug":            newSlug,
				})
			}
		}
	}

	// Block manual slug updates - slugs are auto-generated from name
	if req.Slug != nil {
		return nil, apperrors.ValidationFailed("Subdomain cannot be changed manually").
			WithDetails("slug", "organization subdomain is automatically generated from the name")
	}

	if req.Plan != nil {
		// Only owners can change plans
		if role != "owner" {
			return nil, apperrors.Forbidden("Only organization owners can change plans")
		}
		params.Plan = organizations.NullOrganizationPlan{
			OrganizationPlan: organizations.OrganizationPlan(*req.Plan),
			Valid:            true,
		}
	}

	// Prepare settings as JSONB if provided
	if req.Settings != nil {
		settingsJSON, marshalErr := json.Marshal(req.Settings)
		if marshalErr != nil {
			return nil, apperrors.Internal("Failed to marshal settings")
		}
		params.Settings = settingsJSON
	}

	org, err := s.repo.UpdateOrganization(ctx, params)
	if err != nil {
		logger.Error(ctx, "Failed to update organization", err, map[string]any{
			"organization_id": orgID.String(),
			"user_id":         userID.String(),
		})
		return nil, apperrors.Internal("Failed to update organization")
	}

	logger.Info(ctx, "Organization updated successfully", map[string]any{
		"organization_id": orgID.String(),
		"user_id":         userID.String(),
		"name_changed":    req.Name != nil,
		"slug_updated":    params.Slug.Valid,
	})

	return toDomainOrganization(org), nil
}

// DeleteOrganization soft deletes an organization
func (s *Service) DeleteOrganization(ctx context.Context, userID, orgID uuid.UUID) error {
	// Check if user is owner
	member, err := s.repo.GetOrganizationMember(ctx, organizations.GetOrganizationMemberParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		UserID:         pgtype.UUID{Bytes: userID, Valid: true},
	})
	if err != nil {
		return apperrors.NotFound("Organization not found or you are not a member")
	}

	if string(member.Role) != roleOwner {
		return apperrors.Forbidden("Only organization owners can delete organizations")
	}

	// Get organization details before deletion
	org, orgErr := s.repo.GetOrganizationByID(ctx, orgID)

	err = s.repo.SoftDeleteOrganization(ctx, orgID)
	if err != nil {
		logger.Error(ctx, "Failed to delete organization", err, map[string]any{
			"organization_id": orgID.String(),
			"user_id":         userID.String(),
		})
		return apperrors.Internal("Failed to delete organization")
	}

	logger.Info(ctx, "Organization deleted successfully", map[string]any{
		"organization_id": orgID.String(),
		"user_id":         userID.String(),
	})

	// Send confirmation email to owner (only if dependencies are available)
	if orgErr == nil && s.authQueries != nil && s.notificationSvc != nil {
		ownerUUID := pgtype.UUID{Bytes: userID, Valid: true}
		owner, ownerErr := s.authQueries.GetUserByID(ctx, ownerUUID)
		if ownerErr == nil && owner.Email != "" {
			go s.sendOrganizationDeletedEmail(
				context.Background(),
				userID,
				owner.Email,
				org.Name,
			)
		}
	}

	return nil
}

// ListUserOrganizations lists all organizations for a user
func (s *Service) ListUserOrganizations(ctx context.Context, userID uuid.UUID) ([]Organization, error) {
	orgs, err := s.repo.ListUserOrganizations(ctx, userID)
	if err != nil {
		logger.Error(ctx, "Failed to list user organizations", err, map[string]any{
			"user_id": userID.String(),
		})
		return nil, apperrors.Internal("Failed to list organizations")
	}

	result := make([]Organization, len(orgs))
	for i := range orgs {
		result[i] = *toDomainOrganization(&orgs[i])
	}

	return result, nil
}

// InviteMember creates an invitation for a user to join an organization.
//
//nolint:gocyclo // Complex validation logic with multiple checks
func (s *Service) InviteMember(ctx context.Context, userID, orgID uuid.UUID, req InviteMemberRequest) (*InviteMemberResponse, error) {
	// Validate email format
	if req.Email == "" {
		return nil, apperrors.ValidationFailed("Email is required").
			WithDetails("email", "email address is required")
	}

	// Basic email validation
	emailPattern := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailPattern.MatchString(req.Email) {
		return nil, apperrors.ValidationFailed("Invalid email format").
			WithDetails("email", "please provide a valid email address")
	}

	// Validate role
	if req.Role != roleOwner && req.Role != roleAdmin && req.Role != "member" {
		return nil, apperrors.ValidationFailed("Invalid role").
			WithDetails("role", "must be one of: owner, admin, member")
	}

	// Check if user has permission (must be owner or admin)
	member, err := s.repo.GetOrganizationMember(ctx, organizations.GetOrganizationMemberParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		UserID:         pgtype.UUID{Bytes: userID, Valid: true},
	})
	if err != nil {
		return nil, apperrors.Forbidden("You do not have access to this organization")
	}

	role := string(member.Role)
	if role != roleOwner && role != roleAdmin {
		return nil, apperrors.Forbidden("Only owners and admins can invite members")
	}

	// Check if invitation already exists for this email
	existingInvitation, err := s.repo.GetPendingInvitationByEmail(ctx, orgID, req.Email)
	if err == nil && existingInvitation != nil && existingInvitation.Status == organizations.InvitationStatusPending {
		return nil, apperrors.ValidationFailed("Invitation already sent").
			WithDetails("email", "an invitation has already been sent to this email address")
	}

	// Convert role to enum
	var roleEnum organizations.OrganizationRole
	switch req.Role {
	case roleOwner:
		roleEnum = organizations.OrganizationRoleOwner
	case roleAdmin:
		roleEnum = organizations.OrganizationRoleAdmin
	case "member":
		roleEnum = organizations.OrganizationRoleMember
	default:
		return nil, apperrors.ValidationFailed("Invalid role").
			WithDetails("role", "must be one of: owner, admin, member")
	}

	// Create invitation (expires in 7 days)
	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	invitation, err := s.repo.CreateInvitation(ctx, organizations.CreateInvitationParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		Email:          req.Email,
		Role:           roleEnum,
		InvitedBy:      pgtype.UUID{Bytes: userID, Valid: true},
		ExpiresAt:      pgtype.Timestamptz{Time: expiresAt, Valid: true},
	})
	if err != nil {
		logger.Error(ctx, "Failed to create invitation", err, map[string]any{
			"organization_id": orgID.String(),
			"email":           req.Email,
			"role":            req.Role,
		})
		return nil, apperrors.Internal("Failed to create invitation")
	}

	logger.Info(ctx, "Invitation created successfully", map[string]any{
		"invitation_id":   uuid.UUID(invitation.ID.Bytes).String(),
		"organization_id": orgID.String(),
		"email":           req.Email,
		"role":            req.Role,
		"invited_by":      userID.String(),
	})

	// Get organization details for email
	// Send invitation email if services are available
	invitationID := uuid.UUID(invitation.ID.Bytes)
	s.sendInvitationEmailAsync(ctx, userID, orgID, invitationID, invitation.Email, string(invitation.Role), invitation.ExpiresAt.Time)

	return &InviteMemberResponse{
		InvitationID: uuid.UUID(invitation.ID.Bytes).String(),
		Email:        invitation.Email,
		Role:         string(invitation.Role),
		ExpiresAt:    invitation.ExpiresAt.Time.Format(time.RFC3339),
	}, nil
}

// ListPendingInvitations retrieves all pending invitations for an organization.
func (s *Service) ListPendingInvitations(ctx context.Context, userID, orgID uuid.UUID) (*ListPendingInvitationsResponse, error) {
	// Check if user has permission (must be member of the organization)
	isMember, err := s.repo.IsOrganizationMember(ctx, userID, orgID)
	if err != nil {
		logger.Error(ctx, "Failed to check organization membership", err, map[string]any{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
		})
		return nil, apperrors.Internal("Failed to verify organization access")
	}

	if !isMember {
		return nil, apperrors.Forbidden("You do not have access to this organization")
	}

	// Get pending invitations with details
	invitations, err := s.repo.ListPendingInvitationsDetailed(ctx, orgID)
	if err != nil {
		logger.Error(ctx, "Failed to list pending invitations", err, map[string]any{
			"organization_id": orgID.String(),
		})
		return nil, apperrors.Internal("Failed to retrieve invitations")
	}

	// Convert to DTOs
	result := make([]PendingInvitationDTO, len(invitations))
	for i := range invitations {
		var invitedByName *string
		if invitations[i].InvitedByName.Valid {
			invitedByName = &invitations[i].InvitedByName.String
		}

		result[i] = PendingInvitationDTO{
			InvitationID:  uuid.UUID(invitations[i].ID.Bytes).String(),
			Email:         invitations[i].Email,
			Role:          string(invitations[i].Role),
			InvitedBy:     invitations[i].InvitedByEmail,
			InvitedByName: invitedByName,
			SentAt:        invitations[i].CreatedAt.Time.Format(time.RFC3339),
			ExpiresAt:     invitations[i].ExpiresAt.Time.Format(time.RFC3339),
		}
	}

	logger.Info(ctx, "Successfully listed pending invitations", map[string]any{
		"organization_id": orgID.String(),
		"count":           len(result),
	})

	return &ListPendingInvitationsResponse{
		Invitations: result,
		Total:       len(result),
	}, nil
}

// CancelInvitation revokes a pending invitation.
func (s *Service) CancelInvitation(ctx context.Context, userID, orgID, invitationID uuid.UUID) error {
	// Check if user has permission (must be owner or admin)
	member, err := s.repo.GetOrganizationMember(ctx, organizations.GetOrganizationMemberParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		UserID:         pgtype.UUID{Bytes: userID, Valid: true},
	})
	if err != nil {
		return apperrors.Forbidden("You do not have access to this organization")
	}

	role := string(member.Role)
	if role != roleOwner && role != roleAdmin {
		return apperrors.Forbidden("Only owners and admins can cancel invitations")
	}

	// Get the invitation to verify it belongs to this organization
	invitation, err := s.repo.GetInvitationByID(ctx, invitationID)
	if err != nil {
		logger.Error(ctx, "Failed to get invitation", err, map[string]any{
			"invitation_id": invitationID.String(),
		})
		return apperrors.NotFound("Invitation not found")
	}

	// Verify invitation belongs to this organization
	invOrgID := uuid.UUID(invitation.OrganizationID.Bytes)
	if invOrgID != orgID {
		return apperrors.Forbidden("Invitation does not belong to this organization")
	}

	// Check if invitation is pending
	if invitation.Status != organizations.InvitationStatusPending {
		return apperrors.ValidationFailed("Can only cancel pending invitations").
			WithDetails("status", "invitation is "+string(invitation.Status))
	}

	// Revoke the invitation
	_, err = s.repo.RevokeInvitation(ctx, invitationID)
	if err != nil {
		logger.Error(ctx, "Failed to revoke invitation", err, map[string]any{
			"invitation_id":   invitationID.String(),
			"organization_id": orgID.String(),
		})
		return apperrors.Internal("Failed to cancel invitation")
	}

	logger.Info(ctx, "Invitation canceled successfully", map[string]any{
		"invitation_id":   invitationID.String(),
		"organization_id": orgID.String(),
		"canceled_by":     userID.String(),
	})

	return nil
}

// ResendInvitation creates a new invitation for the same email/role, effectively resending.
func (s *Service) ResendInvitation(ctx context.Context, userID, orgID, invitationID uuid.UUID) (*InviteMemberResponse, error) {
	// Check if user has permission (must be owner or admin)
	member, err := s.repo.GetOrganizationMember(ctx, organizations.GetOrganizationMemberParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		UserID:         pgtype.UUID{Bytes: userID, Valid: true},
	})
	if err != nil {
		return nil, apperrors.Forbidden("You do not have access to this organization")
	}

	role := string(member.Role)
	if role != roleOwner && role != roleAdmin {
		return nil, apperrors.Forbidden("Only owners and admins can resend invitations")
	}

	// Get the existing invitation
	invitation, err := s.repo.GetInvitationByID(ctx, invitationID)
	if err != nil {
		logger.Error(ctx, "Failed to get invitation", err, map[string]any{
			"invitation_id": invitationID.String(),
		})
		return nil, apperrors.NotFound("Invitation not found")
	}

	// Verify invitation belongs to this organization
	invOrgID := uuid.UUID(invitation.OrganizationID.Bytes)
	if invOrgID != orgID {
		return nil, apperrors.Forbidden("Invitation does not belong to this organization")
	}

	// Check if invitation is pending
	if invitation.Status != organizations.InvitationStatusPending {
		return nil, apperrors.ValidationFailed("Can only resend pending invitations").
			WithDetails("status", "invitation is "+string(invitation.Status))
	}

	// Revoke the old invitation
	_, err = s.repo.RevokeInvitation(ctx, invitationID)
	if err != nil {
		logger.Error(ctx, "Failed to revoke old invitation", err, map[string]any{
			"invitation_id": invitationID.String(),
		})
		return nil, apperrors.Internal("Failed to resend invitation")
	}

	// Create new invitation with same email/role
	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	newInvitation, err := s.repo.CreateInvitation(ctx, organizations.CreateInvitationParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		Email:          invitation.Email,
		Role:           invitation.Role,
		InvitedBy:      pgtype.UUID{Bytes: userID, Valid: true},
		ExpiresAt:      pgtype.Timestamptz{Time: expiresAt, Valid: true},
	})
	if err != nil {
		logger.Error(ctx, "Failed to create new invitation", err, map[string]any{
			"organization_id": orgID.String(),
			"email":           invitation.Email,
		})
		return nil, apperrors.Internal("Failed to resend invitation")
	}

	logger.Info(ctx, "Invitation resent successfully", map[string]any{
		"old_invitation_id": invitationID.String(),
		"new_invitation_id": uuid.UUID(newInvitation.ID.Bytes).String(),
		"organization_id":   orgID.String(),
		"email":             invitation.Email,
		"resent_by":         userID.String(),
	})

	// Get organization details for email
	// Send invitation email if services are available
	newInvitationID := uuid.UUID(newInvitation.ID.Bytes)
	s.sendInvitationEmailAsync(ctx, userID, orgID, newInvitationID, newInvitation.Email, string(newInvitation.Role), newInvitation.ExpiresAt.Time)

	return &InviteMemberResponse{
		InvitationID: uuid.UUID(newInvitation.ID.Bytes).String(),
		Email:        newInvitation.Email,
		Role:         string(newInvitation.Role),
		ExpiresAt:    newInvitation.ExpiresAt.Time.Format(time.RFC3339),
	}, nil
}

// ListUserInvitations retrieves all pending invitations for the current user.
func (s *Service) ListUserInvitations(ctx context.Context, userID uuid.UUID, userEmail string) (*ListUserInvitationsResponse, error) {
	// Get user's pending invitations with details
	invitations, err := s.repo.ListUserInvitationsDetailed(ctx, userEmail)
	if err != nil {
		logger.Error(ctx, "Failed to list user invitations", err, map[string]any{
			"user_id": userID.String(),
			"email":   userEmail,
		})
		return nil, apperrors.Internal("Failed to retrieve invitations")
	}

	// Convert to DTOs
	result := make([]UserInvitationDTO, len(invitations))
	for i := range invitations {
		var orgSlug *string
		if invitations[i].OrganizationSlug.Valid {
			orgSlug = &invitations[i].OrganizationSlug.String
		}

		var invitedByName *string
		if invitations[i].InvitedByName.Valid {
			invitedByName = &invitations[i].InvitedByName.String
		}

		var invitedByAvatar *string
		if invitations[i].InvitedByAvatar.Valid {
			invitedByAvatar = &invitations[i].InvitedByAvatar.String
		}

		result[i] = UserInvitationDTO{
			InvitationID:     uuid.UUID(invitations[i].ID.Bytes).String(),
			OrganizationID:   uuid.UUID(invitations[i].OrganizationID.Bytes).String(),
			OrganizationName: invitations[i].OrganizationName,
			OrganizationSlug: orgSlug,
			Role:             string(invitations[i].Role),
			InvitedBy:        invitations[i].InvitedByEmail,
			InvitedByName:    invitedByName,
			InvitedByAvatar:  invitedByAvatar,
			SentAt:           invitations[i].CreatedAt.Time.Format(time.RFC3339),
			ExpiresAt:        invitations[i].ExpiresAt.Time.Format(time.RFC3339),
		}
	}

	logger.Info(ctx, "Successfully listed user invitations", map[string]any{
		"user_id": userID.String(),
		"count":   len(result),
	})

	return &ListUserInvitationsResponse{
		Invitations: result,
		Total:       len(result),
	}, nil
}

// AcceptInvitation accepts an invitation and adds the user to the organization.
//
//nolint:gocyclo // Complex invitation flow with many validation steps
func (s *Service) AcceptInvitation(ctx context.Context, userID, invitationID uuid.UUID, userEmail string) (*AcceptInvitationResponse, error) {
	// Get the invitation to verify it
	invitation, err := s.repo.GetInvitationByID(ctx, invitationID)
	if err != nil {
		logger.Error(ctx, "Failed to get invitation", err, map[string]any{
			"invitation_id": invitationID.String(),
		})
		return nil, apperrors.NotFound("Invitation not found")
	}

	// Verify invitation belongs to this user's email
	if invitation.Email != userEmail {
		return nil, apperrors.Forbidden("This invitation is for a different email address")
	}

	// Check if invitation is pending
	if invitation.Status != organizations.InvitationStatusPending {
		return nil, apperrors.ValidationFailed("This invitation is no longer valid").
			WithDetails("status", "invitation is "+string(invitation.Status))
	}

	// Check if invitation has expired
	if invitation.ExpiresAt.Time.Before(time.Now()) {
		return nil, apperrors.ValidationFailed("This invitation has expired")
	}

	// Get organization details
	orgID := uuid.UUID(invitation.OrganizationID.Bytes)
	org, err := s.repo.GetOrganizationByID(ctx, orgID)
	if err != nil {
		logger.Error(ctx, "Failed to get organization", err, map[string]any{
			"organization_id": orgID.String(),
		})
		return nil, apperrors.NotFound("Organization not found")
	}

	// Check if user is already a member
	isMember, err := s.repo.IsOrganizationMember(ctx, userID, orgID)
	if err != nil {
		logger.Error(ctx, "Failed to check membership", err, map[string]any{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
		})
		return nil, apperrors.Internal("Failed to verify membership")
	}

	if isMember {
		return nil, apperrors.ValidationFailed("You are already a member of this organization")
	}

	// Accept the invitation (updates status and sets accepted_by)
	_, err = s.repo.AcceptInvitation(ctx, invitationID, userID)
	if err != nil {
		logger.Error(ctx, "Failed to accept invitation", err, map[string]any{
			"invitation_id": invitationID.String(),
		})
		return nil, apperrors.Internal("Failed to accept invitation")
	}

	// Add user to organization members
	invitedByUUID := uuid.UUID(invitation.InvitedBy.Bytes)
	_, err = s.repo.CreateOrganizationMember(ctx, organizations.CreateOrganizationMemberParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		UserID:         pgtype.UUID{Bytes: userID, Valid: true},
		Role:           invitation.Role,
		InvitedBy:      pgtype.UUID{Bytes: invitedByUUID, Valid: true},
	})
	if err != nil {
		logger.Error(ctx, "Failed to add user to organization", err, map[string]any{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
		})
		return nil, apperrors.Internal("Failed to join organization")
	}

	logger.Info(ctx, "Invitation accepted successfully", map[string]any{
		"invitation_id":   invitationID.String(),
		"user_id":         userID.String(),
		"organization_id": orgID.String(),
		"role":            string(invitation.Role),
	})

	// Notify organization owner about new member
	// Send acceptance notification to organization owner
	if org.CreatedBy.Valid {
		// Send email notification to organization owner (only if dependencies are available)
		if s.authQueries != nil && s.notificationSvc != nil {
			ownerUUID := pgtype.UUID{Bytes: org.CreatedBy.Bytes, Valid: true}
			owner, ownerErr := s.authQueries.GetUserByID(ctx, ownerUUID)
			if ownerErr == nil && owner.Email != "" {
				// Get new member details
				newMemberUUID := pgtype.UUID{Bytes: userID, Valid: true}
				newMember, newMemberErr := s.authQueries.GetUserByID(ctx, newMemberUUID)
				newMemberName := userEmail
				if newMemberErr == nil && newMember.FullName.Valid && newMember.FullName.String != "" {
					newMemberName = newMember.FullName.String
				}

				// Send email asynchronously
				go s.sendInvitationAcceptedEmail(
					context.Background(),
					uuid.UUID(org.CreatedBy.Bytes),
					owner.Email,
					newMemberName,
					userEmail,
					org.Name,
					string(invitation.Role),
				)
			}
		}
	}

	return &AcceptInvitationResponse{
		OrganizationID:   orgID.String(),
		OrganizationName: org.Name,
		Role:             string(invitation.Role),
		Message:          fmt.Sprintf("You have joined %s as %s", org.Name, invitation.Role),
	}, nil
}

// DeclineInvitation declines an invitation by updating its status.
func (s *Service) DeclineInvitation(ctx context.Context, userID, invitationID uuid.UUID, userEmail string) error {
	// Get the invitation to verify it
	invitation, err := s.repo.GetInvitationByID(ctx, invitationID)
	if err != nil {
		logger.Error(ctx, "Failed to get invitation", err, map[string]any{
			"invitation_id": invitationID.String(),
		})
		return apperrors.NotFound("Invitation not found")
	}

	// Verify invitation belongs to this user's email
	if invitation.Email != userEmail {
		return apperrors.Forbidden("This invitation is for a different email address")
	}

	// Check if invitation is pending
	if invitation.Status != organizations.InvitationStatusPending {
		return apperrors.ValidationFailed("This invitation is no longer valid").
			WithDetails("status", "invitation is "+string(invitation.Status))
	}

	// Update invitation status to revoked (we use revoked instead of creating a new "declined" status)
	_, err = s.repo.RevokeInvitation(ctx, invitationID)
	if err != nil {
		logger.Error(ctx, "Failed to decline invitation", err, map[string]any{
			"invitation_id": invitationID.String(),
		})
		return apperrors.Internal("Failed to decline invitation")
	}

	logger.Info(ctx, "Invitation declined successfully", map[string]any{
		"invitation_id": invitationID.String(),
		"user_id":       userID.String(),
	})

	return nil
}

// Helper functions

func validateSlug(slug string) error {
	// Slug must be 3-63 characters
	if len(slug) < 3 || len(slug) > 63 {
		return apperrors.ValidationFailed("Invalid subdomain").
			WithDetails("slug", "must be between 3 and 63 characters")
	}

	// Slug must match pattern: ^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$
	slugPattern := regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`)
	if !slugPattern.MatchString(slug) {
		return apperrors.ValidationFailed("Invalid subdomain").
			WithDetails("slug", "must start and end with alphanumeric characters, and contain only lowercase letters, numbers, and hyphens")
	}

	// Must not start or end with hyphen (already validated by regex, but explicit check)
	if strings.HasPrefix(slug, "-") || strings.HasSuffix(slug, "-") {
		return apperrors.ValidationFailed("Invalid subdomain").
			WithDetails("slug", "cannot start or end with a hyphen")
	}

	return nil
}

// sendInvitationEmailAsync sends an invitation email asynchronously (helper to avoid duplication)
func (s *Service) sendInvitationEmailAsync(ctx context.Context, inviterID, orgID, invitationID uuid.UUID, inviteeEmail, role string, expiresAt time.Time) {
	org, err := s.repo.GetOrganizationByID(ctx, orgID)
	if err != nil {
		logger.Error(ctx, "Failed to get organization for invitation email", err, map[string]any{
			"organization_id": orgID.String(),
		})
		return
	}

	if s.authQueries == nil || s.notificationSvc == nil {
		return
	}

	// Get inviter details
	inviterUUID := pgtype.UUID{Bytes: inviterID, Valid: true}
	inviter, inviterErr := s.authQueries.GetUserByID(ctx, inviterUUID)
	inviterName := "A team member"
	if inviterErr == nil && inviter.FullName.Valid && inviter.FullName.String != "" {
		inviterName = inviter.FullName.String
	}

	// Send invitation email asynchronously
	go s.sendInvitationEmail(
		context.Background(),
		invitationID,
		inviteeEmail,
		org.Name,
		role,
		inviterName,
		expiresAt,
	)
}

func toDomainOrganization(org *organizations.Organization) *Organization {
	var slug *string
	if org.Slug.Valid {
		slug = &org.Slug.String
	}

	var settings map[string]any
	if len(org.Settings) > 0 {
		if err := json.Unmarshal(org.Settings, &settings); err != nil {
			settings = make(map[string]any)
		}
	}
	if settings == nil {
		settings = make(map[string]any)
	}

	var deletedAt *time.Time
	if org.DeletedAt.Valid {
		t := org.DeletedAt.Time
		deletedAt = &t
	}

	return &Organization{
		ID:        org.ID.Bytes,
		Name:      org.Name,
		Slug:      slug,
		Plan:      string(org.Plan),
		Settings:  settings,
		CreatedBy: org.CreatedBy.Bytes,
		CreatedAt: org.CreatedAt.Time,
		UpdatedAt: org.UpdatedAt.Time,
		DeletedAt: deletedAt,
	}
}
