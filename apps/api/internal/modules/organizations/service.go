package organizations

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/egeuysall/ryva/internal/db/organizations"
	"github.com/egeuysall/ryva/internal/shared/apperrors"
	"github.com/egeuysall/ryva/internal/shared/logger"
	"github.com/egeuysall/ryva/internal/shared/stringutil"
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
