package organizations

import (
	"time"

	"github.com/google/uuid"
)

// Domain types

// Organization represents an organization entity in the system.
type Organization struct {
	ID        uuid.UUID
	Name      string
	Slug      *string
	Plan      string
	Settings  map[string]any
	CreatedBy uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// OrganizationMember represents a user's membership in an organization.
type OrganizationMember struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	UserID         uuid.UUID
	Role           string
	InvitedBy      uuid.UUID
	JoinedAt       time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// DTOs (Data Transfer Objects)

// CreateOrganizationRequest represents the request payload for creating a new organization.
// Slug is automatically generated from the organization name for paid plans.
type CreateOrganizationRequest struct {
	Name string `json:"name" validate:"required,min=3,max=100"`
	Plan string `json:"plan" validate:"required,oneof=free personal team"`
}

// CreateOrganizationResponse represents the response after successfully creating an organization.
type CreateOrganizationResponse struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Slug      *string `json:"slug"`
	Plan      string  `json:"plan"`
	Role      string  `json:"role"`
	CreatedAt string  `json:"created_at"`
}

// UpdateOrganizationRequest represents the request payload for updating an organization.
// Note: Slug cannot be updated after creation - it is immutable and auto-generated from the organization name.
type UpdateOrganizationRequest struct {
	Name     *string        `json:"name,omitempty" validate:"omitempty,min=3,max=100"`
	Slug     *string        `json:"slug,omitempty" validate:"omitempty,min=3,max=63,slug_format"` // Deprecated: Slug updates are blocked
	Plan     *string        `json:"plan,omitempty" validate:"omitempty,oneof=free personal team"`
	Settings map[string]any `json:"settings,omitempty"`
}

// GetOrganizationResponse represents the response when retrieving organization details.
type GetOrganizationResponse struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Slug      *string        `json:"slug"`
	Plan      string         `json:"plan"`
	Settings  map[string]any `json:"settings"`
	CreatedAt string         `json:"created_at"`
	UpdatedAt string         `json:"updated_at"`
}

// OrganizationMemberDTO represents a member of an organization for data transfer.
type OrganizationMemberDTO struct {
	UserID    string  `json:"user_id"`
	Email     string  `json:"email"`
	FullName  *string `json:"full_name"`
	AvatarURL *string `json:"avatar_url"`
	Role      string  `json:"role"`
	JoinedAt  string  `json:"joined_at"`
}

// ListOrganizationMembersResponse represents the response containing a list of organization members.
type ListOrganizationMembersResponse struct {
	Members []OrganizationMemberDTO `json:"members"`
	Total   int                     `json:"total"`
}

// InviteMemberRequest represents the request payload for inviting a member to an organization.
type InviteMemberRequest struct {
	Email string `json:"email" validate:"required,email"`
	Role  string `json:"role" validate:"required,oneof=owner admin member"`
}

// InviteMemberResponse represents the response after successfully inviting a member.
type InviteMemberResponse struct {
	InvitationID string `json:"invitation_id"`
	Email        string `json:"email"`
	Role         string `json:"role"`
	ExpiresAt    string `json:"expires_at"`
}

// UpdateMemberRoleRequest represents the request payload for updating a member's role.
type UpdateMemberRoleRequest struct {
	Role string `json:"role" validate:"required,oneof=owner admin member"`
}

// PendingInvitationDTO represents a pending invitation for data transfer.
type PendingInvitationDTO struct {
	InvitationID  string  `json:"invitation_id"`
	Email         string  `json:"email"`
	Role          string  `json:"role"`
	InvitedBy     string  `json:"invited_by"`
	InvitedByName *string `json:"invited_by_name"`
	SentAt        string  `json:"sent_at"`
	ExpiresAt     string  `json:"expires_at"`
}

// ListPendingInvitationsResponse represents the response containing pending invitations.
type ListPendingInvitationsResponse struct {
	Invitations []PendingInvitationDTO `json:"invitations"`
	Total       int                    `json:"total"`
}

// UserInvitationDTO represents an invitation received by a user.
type UserInvitationDTO struct {
	InvitationID     string  `json:"invitation_id"`
	OrganizationID   string  `json:"organization_id"`
	OrganizationName string  `json:"organization_name"`
	OrganizationSlug *string `json:"organization_slug"`
	Role             string  `json:"role"`
	InvitedBy        string  `json:"invited_by"`
	InvitedByName    *string `json:"invited_by_name"`
	InvitedByAvatar  *string `json:"invited_by_avatar,omitempty"`
	SentAt           string  `json:"sent_at"`
	ExpiresAt        string  `json:"expires_at"`
}

// ListUserInvitationsResponse represents the response containing user's invitations.
type ListUserInvitationsResponse struct {
	Invitations []UserInvitationDTO `json:"invitations"`
	Total       int                 `json:"total"`
}

// AcceptInvitationResponse represents the response after accepting an invitation.
type AcceptInvitationResponse struct {
	OrganizationID   string `json:"organization_id"`
	OrganizationName string `json:"organization_name"`
	Role             string `json:"role"`
	Message          string `json:"message"`
}
