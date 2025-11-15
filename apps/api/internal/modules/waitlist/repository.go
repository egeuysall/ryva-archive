package waitlist

import (
	"context"
	"errors"
	"strings"

	"github.com/egeuysall/ryva/internal/db/waitlist"
	apperrors "github.com/egeuysall/ryva/internal/shared/errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository handles database operations for waitlist
type Repository struct {
	pool    *pgxpool.Pool
	queries *waitlist.Queries
}

// NewRepository creates a new waitlist repository
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		pool:    pool,
		queries: waitlist.New(pool),
	}
}

// Create creates a new waitlist entry
func (r *Repository) Create(ctx context.Context, email string, name *string) (*Entry, error) {
	// Check if waitlist is full
	isFull, err := r.queries.IsWaitlistFull(ctx)
	if err != nil {
		return nil, apperrors.DatabaseError("failed to check waitlist capacity").WithInternal(err)
	}
	if isFull {
		return nil, apperrors.QuotaExceeded("Waitlist is full - maximum 500 users reached")
	}

	params := waitlist.CreateWaitlistEntryParams{
		Email: email,
		Name:  StringToPgText(name),
	}

	dbEntry, err := r.queries.CreateWaitlistEntry(ctx, params)
	if err != nil {
		if isPgDuplicateError(err) {
			return nil, apperrors.DuplicateKey("Email already exists in waitlist")
		}
		return nil, apperrors.DatabaseError("failed to create waitlist entry").WithInternal(err)
	}

	return FromDB(&dbEntry)
}

// GetByEmail retrieves a waitlist entry by email
func (r *Repository) GetByEmail(ctx context.Context, email string) (*Entry, error) {
	dbEntry, err := r.queries.GetWaitlistEntryByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("Waitlist entry not found")
		}
		return nil, apperrors.DatabaseError("failed to get waitlist entry by email").WithInternal(err)
	}

	return FromDB(&dbEntry)
}

// Count returns the total number of waitlist entries
func (r *Repository) Count(ctx context.Context) (int64, error) {
	count, err := r.queries.CountWaitlistEntries(ctx)
	if err != nil {
		return 0, apperrors.DatabaseError("failed to count waitlist entries").WithInternal(err)
	}
	return count, nil
}

// isPgDuplicateError checks if error is a PostgreSQL duplicate key error
func isPgDuplicateError(err error) bool {
	if err == nil {
		return false
	}
	errMsg := err.Error()
	return strings.Contains(errMsg, "duplicate key") || strings.Contains(errMsg, "23505")
}
