package auth

import (
	"context"
	"errors"

	"github.com/egeuysall/ryva/internal/db/auth"
	"github.com/egeuysall/ryva/internal/shared/apperrors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RepositoryInterface defines the contract for auth repository operations
type RepositoryInterface interface {
	GetUserByID(ctx context.Context, userID uuid.UUID) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	GetUserWithOrganizations(ctx context.Context, userID uuid.UUID) (*UserWithOrganizations, error)
	UpdateUserProfile(ctx context.Context, userID uuid.UUID, fullName, avatarURL *string) (*User, error)
	CompleteOnboarding(ctx context.Context, userID uuid.UUID) (*User, error)
	GetUserPreferences(ctx context.Context, userID uuid.UUID) (map[string]any, error)
	UpdateUserPreferences(ctx context.Context, userID uuid.UUID, preferences map[string]any) (*User, error)
	UserExists(ctx context.Context, userID uuid.UUID) (bool, error)
	UserExistsByEmail(ctx context.Context, email string) (bool, error)
}

// Repository handles database operations for auth
type Repository struct {
	pool    *pgxpool.Pool
	queries *auth.Queries
}

// NewRepository creates a new auth repository
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		pool:    pool,
		queries: auth.New(pool),
	}
}

// GetUserByID retrieves a user by ID
func (r *Repository) GetUserByID(ctx context.Context, userID uuid.UUID) (*User, error) {
	dbUser, err := r.queries.GetUserByID(ctx, UUIDToPgUUID(userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("User not found")
		}
		return nil, apperrors.DatabaseError("failed to get user by ID").WithInternal(err)
	}

	return FromDB(&dbUser)
}

// GetUserByEmail retrieves a user by email
func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	dbUser, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("User not found")
		}
		return nil, apperrors.DatabaseError("failed to get user by email").WithInternal(err)
	}

	return FromDB(&dbUser)
}

// GetUserWithOrganizations retrieves a user with their organization memberships
func (r *Repository) GetUserWithOrganizations(ctx context.Context, userID uuid.UUID) (*UserWithOrganizations, error) {
	dbRow, err := r.queries.GetUserWithOrganizations(ctx, UUIDToPgUUID(userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("User not found")
		}
		return nil, apperrors.DatabaseError("failed to get user with organizations").WithInternal(err)
	}

	return FromDBWithOrganizations(&dbRow)
}

// UpdateUserProfile updates a user's profile (name and avatar)
func (r *Repository) UpdateUserProfile(ctx context.Context, userID uuid.UUID, fullName, avatarURL *string) (*User, error) {
	params := auth.UpdateUserProfileParams{
		ID:        UUIDToPgUUID(userID),
		FullName:  StringToPgText(fullName),
		AvatarUrl: StringToPgText(avatarURL),
	}

	dbUser, err := r.queries.UpdateUserProfile(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("User not found")
		}
		return nil, apperrors.DatabaseError("failed to update user profile").WithInternal(err)
	}

	return FromDB(&dbUser)
}

// CompleteOnboarding marks a user's onboarding as complete
func (r *Repository) CompleteOnboarding(ctx context.Context, userID uuid.UUID) (*User, error) {
	dbUser, err := r.queries.CompleteOnboarding(ctx, UUIDToPgUUID(userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("User not found")
		}
		return nil, apperrors.DatabaseError("failed to complete onboarding").WithInternal(err)
	}

	return FromDB(&dbUser)
}

// GetUserPreferences retrieves a user's preferences
func (r *Repository) GetUserPreferences(ctx context.Context, userID uuid.UUID) (map[string]any, error) {
	prefsBytes, err := r.queries.GetUserPreferences(ctx, UUIDToPgUUID(userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("User not found")
		}
		return nil, apperrors.DatabaseError("failed to get user preferences").WithInternal(err)
	}

	return ParsePreferences(prefsBytes), nil
}

// UpdateUserPreferences updates a user's preferences
func (r *Repository) UpdateUserPreferences(ctx context.Context, userID uuid.UUID, preferences map[string]any) (*User, error) {
	prefsBytes, err := SerializePreferences(preferences)
	if err != nil {
		return nil, apperrors.InvalidInput("invalid preferences format").WithInternal(err)
	}

	// Execute raw SQL to properly handle JSONB
	// The issue is that sqlc-generated code passes []byte which pgx interprets as binary,
	// but PostgreSQL JSONB columns expect text that will be parsed as JSON
	query := `UPDATE public.users SET preferences = $1::jsonb, updated_at = NOW() WHERE id = $2 RETURNING *`

	var dbUser auth.User
	err = r.pool.QueryRow(ctx, query, string(prefsBytes), UUIDToPgUUID(userID)).Scan(
		&dbUser.ID,
		&dbUser.Email,
		&dbUser.FullName,
		&dbUser.AvatarUrl,
		&dbUser.CreatedAt,
		&dbUser.UpdatedAt,
		&dbUser.OnboardingCompleted,
		&dbUser.Preferences,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("User not found")
		}
		return nil, apperrors.DatabaseError("failed to update user preferences").WithInternal(err)
	}

	return FromDB(&dbUser)
}

// UserExists checks if a user exists by ID
func (r *Repository) UserExists(ctx context.Context, userID uuid.UUID) (bool, error) {
	exists, err := r.queries.UserExists(ctx, UUIDToPgUUID(userID))
	if err != nil {
		return false, apperrors.DatabaseError("failed to check user existence").WithInternal(err)
	}
	return exists, nil
}

// UserExistsByEmail checks if a user exists by email
func (r *Repository) UserExistsByEmail(ctx context.Context, email string) (bool, error) {
	exists, err := r.queries.UserExistsByEmail(ctx, email)
	if err != nil {
		return false, apperrors.DatabaseError("failed to check user existence by email").WithInternal(err)
	}
	return exists, nil
}
