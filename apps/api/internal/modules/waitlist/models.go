package waitlist

import (
	"time"

	"github.com/egeuysall/ryva/internal/db/waitlist"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// Entry represents a waitlist entry with proper Go types
type Entry struct {
	CreatedAt time.Time
	UpdatedAt time.Time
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
	if dbEntry.ID.Valid {
		id, err := uuid.FromBytes(dbEntry.ID.Bytes[:])
		if err != nil {
			return nil, err
		}
		entry.ID = id
	}

	// Convert optional name
	if dbEntry.Name.Valid {
		entry.Name = &dbEntry.Name.String
	}

	// Convert timestamps
	if dbEntry.CreatedAt.Valid {
		entry.CreatedAt = dbEntry.CreatedAt.Time
	}
	if dbEntry.UpdatedAt.Valid {
		entry.UpdatedAt = dbEntry.UpdatedAt.Time
	}

	return entry, nil
}

// StringToPgText converts a string pointer to pgtype.Text
func StringToPgText(s *string) pgtype.Text {
	if s == nil || *s == "" {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: *s, Valid: true}
}
