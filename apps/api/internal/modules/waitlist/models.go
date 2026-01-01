package waitlist

import (
	"time"

	"github.com/egeuysall/ryva/internal/db/waitlist"
	"github.com/egeuysall/ryva/internal/shared/apperrors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// Entry represents a waitlist entry with proper Go types
type Entry struct {
	CreatedAt time.Time
	Name      *string
	Email     string
	ID        uuid.UUID
}

// FromDB converts a database waitlist model to a domain model
func FromDB(dbEntry *waitlist.Waitlist) (*Entry, error) {
	entry := &Entry{
		Email: dbEntry.Email,
	}

	// Convert UUID
	id, err := pgUUIDToUUID(dbEntry.ID)
	if err != nil {
		return nil, apperrors.Internal("failed to convert waitlist entry UUID").WithInternal(err)
	}
	entry.ID = id

	// Convert optional name
	if dbEntry.Name.Valid {
		entry.Name = &dbEntry.Name.String
	}

	// Convert timestamps
	if dbEntry.CreatedAt.Valid {
		entry.CreatedAt = dbEntry.CreatedAt.Time
	}

	return entry, nil
}

// Helper functions for type conversions

// StringToPgText converts a string pointer to pgtype.Text
func StringToPgText(s *string) pgtype.Text {
	if s == nil || *s == "" {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: *s, Valid: true}
}

// pgUUIDToUUID converts pgtype.UUID to uuid.UUID
// Returns uuid.Nil for invalid UUIDs to match existing behavior
func pgUUIDToUUID(pgUUID pgtype.UUID) (uuid.UUID, error) {
	if !pgUUID.Valid {
		return uuid.Nil, nil
	}

	id, err := uuid.FromBytes(pgUUID.Bytes[:])
	if err != nil {
		return uuid.Nil, apperrors.Internal("failed to parse UUID bytes").WithInternal(err)
	}

	return id, nil
}
