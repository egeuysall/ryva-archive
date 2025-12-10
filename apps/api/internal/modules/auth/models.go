package auth

import (
	"encoding/json"
	"time"

	"github.com/egeuysall/ryva/internal/db/auth"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// User represents a user with proper Go types
type User struct {
	ID                  uuid.UUID
	Email               string
	FullName            *string
	AvatarURL           *string
	OnboardingCompleted bool
	Preferences         map[string]interface{}
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// UserWithOrganizations represents a user with their organization memberships
type UserWithOrganizations struct {
	User
	Organizations []OrganizationMembership
}

// OrganizationMembership represents a user's membership in an organization
type OrganizationMembership struct {
	OrganizationID   uuid.UUID
	OrganizationName string
	OrganizationSlug *string
	OrganizationPlan string
	Role             string
	JoinedAt         time.Time
}

// FromDB converts a database user model to a domain model
func FromDB(dbUser *auth.User) (*User, error) {
	user := &User{
		Email:               dbUser.Email,
		OnboardingCompleted: dbUser.OnboardingCompleted,
	}

	// Convert UUID
	if dbUser.ID.Valid {
		id, err := uuid.FromBytes(dbUser.ID.Bytes[:])
		if err != nil {
			return nil, err
		}
		user.ID = id
	}

	// Convert optional full name
	if dbUser.FullName.Valid {
		user.FullName = &dbUser.FullName.String
	}

	// Convert optional avatar URL
	if dbUser.AvatarUrl.Valid {
		user.AvatarURL = &dbUser.AvatarUrl.String
	}

	// Parse preferences JSONB
	if len(dbUser.Preferences) > 0 {
		var prefs map[string]interface{}
		if err := json.Unmarshal(dbUser.Preferences, &prefs); err == nil {
			user.Preferences = prefs
		} else {
			user.Preferences = make(map[string]interface{})
		}
	} else {
		user.Preferences = make(map[string]interface{})
	}

	// Convert timestamps
	if dbUser.CreatedAt.Valid {
		user.CreatedAt = dbUser.CreatedAt.Time
	}
	if dbUser.UpdatedAt.Valid {
		user.UpdatedAt = dbUser.UpdatedAt.Time
	}

	return user, nil
}

// FromDBWithOrganizations converts a database user with organizations to domain model
//
//nolint:gocyclo // Complex parsing logic for different organization data formats
func FromDBWithOrganizations(dbRow *auth.GetUserWithOrganizationsRow) (*UserWithOrganizations, error) {
	user := &UserWithOrganizations{
		User: User{
			Email:               dbRow.Email,
			OnboardingCompleted: dbRow.OnboardingCompleted,
		},
	}

	// Convert UUID
	if dbRow.ID.Valid {
		id, err := uuid.FromBytes(dbRow.ID.Bytes[:])
		if err != nil {
			return nil, err
		}
		user.ID = id
	}

	// Convert optional full name
	if dbRow.FullName.Valid {
		user.FullName = &dbRow.FullName.String
	}

	// Convert optional avatar URL
	if dbRow.AvatarUrl.Valid {
		user.AvatarURL = &dbRow.AvatarUrl.String
	}

	// Parse preferences JSONB
	if len(dbRow.Preferences) > 0 {
		var prefs map[string]interface{}
		if err := json.Unmarshal(dbRow.Preferences, &prefs); err == nil {
			user.Preferences = prefs
		} else {
			user.Preferences = make(map[string]interface{})
		}
	} else {
		user.Preferences = make(map[string]interface{})
	}

	// Convert timestamps
	if dbRow.CreatedAt.Valid {
		user.CreatedAt = dbRow.CreatedAt.Time
	}
	if dbRow.UpdatedAt.Valid {
		user.UpdatedAt = dbRow.UpdatedAt.Time
	}

	// Parse organizations JSON
	// SQLc returns this as interface{} which could be []interface{} or []byte depending on the driver
	if dbRow.Organizations != nil {
		switch v := dbRow.Organizations.(type) {
		case []interface{}:
			// Common with pgx
			user.Organizations = make([]OrganizationMembership, 0, len(v))
			for _, item := range v {
				if orgMap, ok := item.(map[string]interface{}); ok {
					membership := parseOrganizationMembership(orgMap)
					user.Organizations = append(user.Organizations, membership)
				}
			}
		case []byte:
			// Fallback to []byte (JSON string)
			var orgs []map[string]interface{}
			if err := json.Unmarshal(v, &orgs); err == nil {
				user.Organizations = make([]OrganizationMembership, 0, len(orgs))
				for _, org := range orgs {
					membership := parseOrganizationMembership(org)
					user.Organizations = append(user.Organizations, membership)
				}
			}
		}
	}

	if user.Organizations == nil {
		user.Organizations = []OrganizationMembership{}
	}

	return user, nil
}

// parseOrganizationMembership converts a map to OrganizationMembership
func parseOrganizationMembership(org map[string]interface{}) OrganizationMembership {
	membership := OrganizationMembership{}

	// Parse organization ID
	if orgID, ok := org["organization_id"].(string); ok {
		id, err := uuid.Parse(orgID)
		if err == nil {
			membership.OrganizationID = id
		}
	}

	// Parse organization name
	if name, ok := org["organization_name"].(string); ok {
		membership.OrganizationName = name
	}

	// Parse optional slug
	if slug, ok := org["organization_slug"].(string); ok && slug != "" {
		membership.OrganizationSlug = &slug
	}

	// Parse plan
	if plan, ok := org["organization_plan"].(string); ok {
		membership.OrganizationPlan = plan
	}

	// Parse role
	if role, ok := org["user_role"].(string); ok {
		membership.Role = role
	}

	// Parse joined_at
	if joinedAtStr, ok := org["joined_at"].(string); ok {
		if t, err := time.Parse(time.RFC3339, joinedAtStr); err == nil {
			membership.JoinedAt = t
		}
	}

	return membership
}

// StringToPgText converts a string pointer to pgtype.Text
func StringToPgText(s *string) pgtype.Text {
	if s == nil || *s == "" {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: *s, Valid: true}
}

// UUIDToPgUUID converts a uuid.UUID to pgtype.UUID
func UUIDToPgUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{
		Bytes: [16]byte(id),
		Valid: true,
	}
}

// SerializePreferences converts preferences map to JSON bytes
func SerializePreferences(prefs map[string]interface{}) ([]byte, error) {
	if prefs == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(prefs)
}
