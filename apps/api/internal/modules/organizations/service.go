package organizations

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/egeuysall/ryva/internal/db/organizations"
	"github.com/egeuysall/ryva/internal/shared/errors"
	"github.com/egeuysall/ryva/internal/shared/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	planFree       = "free"
	planTeam       = "team"
	planEnterprise = "enterprise"
	roleOwner      = "owner"
	roleAdmin      = "admin"
)

// Service handles organization business logic
type Service struct {
	repo Repository
}

// NewService creates a new organization service
func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

// CreateOrganization creates a new organization with the specified parameters.
// It validates the plan, checks user limits, validates slugs, and creates the organization in the database.
//
//nolint:gocyclo // Complex business logic with multiple validation steps
func (s *Service) CreateOrganization(ctx context.Context, userID uuid.UUID, req CreateOrganizationRequest) (*Organization, error) {
	// Validate plan
	if req.Plan != planFree && req.Plan != planTeam && req.Plan != planEnterprise {
		return nil, errors.ValidationFailed("Invalid plan: must be one of free, team, enterprise").
			WithDetails("plan", "must be one of: free, team, enterprise")
	}

	// Validate slug requirements based on plan
	if req.Plan == planFree {
		existingOrgs, err := s.repo.ListUserOrganizations(ctx, userID)
		if err != nil {
			logger.Error(ctx, "Failed to check existing organizations", err, map[string]interface{}{
				"user_id": userID.String(),
			})
			return nil, errors.Internal("Failed to validate organization limit")
		}
		if len(existingOrgs) > 0 {
			return nil, errors.ValidationFailed("Free plan users can only create one organization").
				WithDetails("plan", "upgrade to a paid plan to create more organizations")
		}
	}

	// Validate slug requirements based on plan
	if req.Plan == "free" {
		// Free plan cannot have a slug
		if req.Slug != nil && *req.Slug != "" {
			return nil, errors.ValidationFailed("Free plan cannot have a subdomain").
				WithDetails("slug", "subdomain is only available for team and enterprise plans")
		}
	} else {
		// Team and Enterprise plans require a slug
		if req.Slug == nil || *req.Slug == "" {
			return nil, errors.ValidationFailed("Subdomain required").
				WithDetails("slug", "subdomain is required for team and enterprise plans")
		}

		// Validate slug format
		if err := validateSlug(*req.Slug); err != nil {
			return nil, err
		}

		// Check if subdomain is reserved
		reserved, err := s.repo.IsSubdomainReserved(ctx, *req.Slug)
		if err != nil {
			logger.Error(ctx, "Failed to check if subdomain is reserved", err, map[string]interface{}{
				"slug": *req.Slug,
			})
			return nil, errors.Internal("Failed to validate subdomain")
		}
		if reserved {
			return nil, errors.ValidationFailed("Subdomain not available").
				WithDetails("slug", "this subdomain is reserved")
		}

		// Check if subdomain is available (not already taken)
		available, err := s.repo.IsSubdomainAvailable(ctx, *req.Slug)
		if err != nil {
			logger.Error(ctx, "Failed to check if subdomain is available", err, map[string]interface{}{
				"slug": *req.Slug,
			})
			return nil, errors.Internal("Failed to validate subdomain")
		}
		if !available {
			return nil, errors.ValidationFailed("Subdomain not available").
				WithDetails("slug", "this subdomain is already taken")
		}
	}

	// Create organization
	var slugPgtype pgtype.Text
	if req.Slug != nil && *req.Slug != "" {
		slugPgtype = pgtype.Text{String: *req.Slug, Valid: true}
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
		return nil, errors.ValidationFailed("Invalid plan").WithDetails("plan", "must be one of: free, team, enterprise")
	}

	params := organizations.CreateOrganizationParams{
		Name:      req.Name,
		Slug:      slugPgtype,
		Plan:      planEnum,
		CreatedBy: pgtype.UUID{Bytes: userID, Valid: true},
	}

	logger.Info(ctx, "Creating organization with params", map[string]interface{}{
		"user_id":    userID.String(),
		"name":       params.Name,
		"plan":       string(params.Plan),
		"slug_valid": slugPgtype.Valid,
		"slug_value": slugPgtype.String,
	})

	org, err := s.repo.CreateOrganization(ctx, params)
	if err != nil {
		logger.Error(ctx, "Failed to create organization", err, map[string]interface{}{
			"user_id": userID.String(),
			"name":    req.Name,
			"plan":    req.Plan,
			"slug":    req.Slug,
		})
		return nil, errors.Internal("Failed to create organization")
	}

	// Note: The creator is automatically added as owner via database trigger
	// See: on_organization_created trigger in organization_members migration

	logger.Info(ctx, "Organization created successfully", map[string]interface{}{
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
		logger.Error(ctx, "Failed to check organization membership", err, map[string]interface{}{
			"user_id":         userID.String(),
			"organization_id": orgID.String(),
		})
		return nil, errors.Internal("Failed to verify organization access")
	}

	if !isMember {
		return nil, errors.Forbidden("You do not have access to this organization")
	}

	org, err := s.repo.GetOrganizationByID(ctx, orgID)
	if err != nil {
		logger.Error(ctx, "Failed to get organization", err, map[string]interface{}{
			"organization_id": orgID.String(),
		})
		return nil, errors.NotFound("Organization not found")
	}

	return toDomainOrganization(org), nil
}

// UpdateOrganization updates an organization
func (s *Service) UpdateOrganization(ctx context.Context, userID, orgID uuid.UUID, req UpdateOrganizationRequest) (*Organization, error) {
	// Check if user has permission (must be owner or admin)
	// Get the member to check their role
	member, err := s.repo.GetOrganizationMember(ctx, organizations.GetOrganizationMemberParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		UserID:         pgtype.UUID{Bytes: userID, Valid: true},
	})
	if err != nil {
		return nil, errors.Forbidden("You do not have access to this organization")
	}

	role := string(member.Role)
	if role != roleOwner && role != roleAdmin {
		return nil, errors.Forbidden("Only owners and admins can update organizations")
	}

	// Validate and prepare update params
	params := organizations.UpdateOrganizationParams{
		ID: pgtype.UUID{Bytes: orgID, Valid: true},
	}

	if req.Name != nil {
		params.Name = pgtype.Text{String: *req.Name, Valid: true}
	}

	// Validate slug if being updated
	if req.Slug != nil {
		if validationErr := validateSlug(*req.Slug); validationErr != nil {
			return nil, validationErr
		}

		available, availErr := s.repo.IsSubdomainAvailable(ctx, *req.Slug)
		if availErr != nil {
			return nil, errors.Internal("Failed to validate subdomain")
		}
		if !available {
			return nil, errors.ValidationFailed("Subdomain not available").
				WithDetails("slug", "this subdomain is already taken")
		}

		params.Slug = pgtype.Text{String: *req.Slug, Valid: true}
	}

	if req.Plan != nil {
		// Only owners can change plans
		if role != "owner" {
			return nil, errors.Forbidden("Only organization owners can change plans")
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
			return nil, errors.Internal("Failed to marshal settings")
		}
		params.Settings = settingsJSON
	}

	org, err := s.repo.UpdateOrganization(ctx, params)
	if err != nil {
		logger.Error(ctx, "Failed to update organization", err, map[string]interface{}{
			"organization_id": orgID.String(),
			"user_id":         userID.String(),
		})
		return nil, errors.Internal("Failed to update organization")
	}

	logger.Info(ctx, "Organization updated successfully", map[string]interface{}{
		"organization_id": orgID.String(),
		"user_id":         userID.String(),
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
		return errors.NotFound("Organization not found or you are not a member")
	}

	if string(member.Role) != roleOwner {
		return errors.Forbidden("Only organization owners can delete organizations")
	}

	err = s.repo.SoftDeleteOrganization(ctx, orgID)
	if err != nil {
		logger.Error(ctx, "Failed to delete organization", err, map[string]interface{}{
			"organization_id": orgID.String(),
			"user_id":         userID.String(),
		})
		return errors.Internal("Failed to delete organization")
	}

	logger.Info(ctx, "Organization deleted successfully", map[string]interface{}{
		"organization_id": orgID.String(),
		"user_id":         userID.String(),
	})

	return nil
}

// ListUserOrganizations lists all organizations for a user
func (s *Service) ListUserOrganizations(ctx context.Context, userID uuid.UUID) ([]Organization, error) {
	orgs, err := s.repo.ListUserOrganizations(ctx, userID)
	if err != nil {
		logger.Error(ctx, "Failed to list user organizations", err, map[string]interface{}{
			"user_id": userID.String(),
		})
		return nil, errors.Internal("Failed to list organizations")
	}

	result := make([]Organization, len(orgs))
	for i := range orgs {
		result[i] = *toDomainOrganization(&orgs[i])
	}

	return result, nil
}

// Helper functions

func validateSlug(slug string) error {
	// Slug must be 3-63 characters
	if len(slug) < 3 || len(slug) > 63 {
		return errors.ValidationFailed("Invalid subdomain").
			WithDetails("slug", "must be between 3 and 63 characters")
	}

	// Slug must match pattern: ^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$
	slugPattern := regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`)
	if !slugPattern.MatchString(slug) {
		return errors.ValidationFailed("Invalid subdomain").
			WithDetails("slug", "must start and end with alphanumeric characters, and contain only lowercase letters, numbers, and hyphens")
	}

	// Must not start or end with hyphen (already validated by regex, but explicit check)
	if strings.HasPrefix(slug, "-") || strings.HasSuffix(slug, "-") {
		return errors.ValidationFailed("Invalid subdomain").
			WithDetails("slug", "cannot start or end with a hyphen")
	}

	return nil
}

func toDomainOrganization(org *organizations.Organization) *Organization {
	var slug *string
	if org.Slug.Valid {
		slug = &org.Slug.String
	}

	var settings map[string]interface{}
	if len(org.Settings) > 0 {
		if err := json.Unmarshal(org.Settings, &settings); err != nil {
			settings = make(map[string]interface{})
		}
	}
	if settings == nil {
		settings = make(map[string]interface{})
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
