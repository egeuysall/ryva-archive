package waitlist

import (
	"testing"
	"time"

	"github.com/egeuysall/ryva/internal/db/waitlist"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFromDB(t *testing.T) {
	t.Run("with all fields valid", func(t *testing.T) {
		now := time.Now()
		name := "Test User"

		// Create a valid UUID bytes
		uuidBytes := [16]byte{0x12, 0x34, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0, 0x12, 0x34, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0}

		dbEntry := &waitlist.Waitlist{
			ID:        pgtype.UUID{Bytes: uuidBytes, Valid: true},
			Email:     "test@example.com",
			Name:      pgtype.Text{String: name, Valid: true},
			CreatedAt: pgtype.Timestamptz{Time: now, Valid: true},
			UpdatedAt: pgtype.Timestamptz{Time: now, Valid: true},
		}

		entry, err := FromDB(dbEntry)
		require.NoError(t, err)
		assert.Equal(t, "test@example.com", entry.Email)
		assert.NotNil(t, entry.Name)
		assert.Equal(t, name, *entry.Name)
		assert.Equal(t, now.Unix(), entry.CreatedAt.Unix())
		assert.Equal(t, now.Unix(), entry.UpdatedAt.Unix())
	})

	t.Run("with nil name", func(t *testing.T) {
		uuidBytes := [16]byte{0x12, 0x34, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0, 0x12, 0x34, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0}

		dbEntry := &waitlist.Waitlist{
			ID:    pgtype.UUID{Bytes: uuidBytes, Valid: true},
			Email: "test@example.com",
			Name:  pgtype.Text{Valid: false},
		}

		entry, err := FromDB(dbEntry)
		require.NoError(t, err)
		assert.Equal(t, "test@example.com", entry.Email)
		assert.Nil(t, entry.Name)
	})

	t.Run("with invalid UUID", func(t *testing.T) {
		dbEntry := &waitlist.Waitlist{
			ID:    pgtype.UUID{Valid: false},
			Email: "test@example.com",
		}

		entry, err := FromDB(dbEntry)
		require.NoError(t, err)
		assert.Equal(t, "test@example.com", entry.Email)
	})

	t.Run("with invalid timestamps", func(t *testing.T) {
		uuidBytes := [16]byte{0x12, 0x34, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0, 0x12, 0x34, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0}

		dbEntry := &waitlist.Waitlist{
			ID:        pgtype.UUID{Bytes: uuidBytes, Valid: true},
			Email:     "test@example.com",
			CreatedAt: pgtype.Timestamptz{Valid: false},
			UpdatedAt: pgtype.Timestamptz{Valid: false},
		}

		entry, err := FromDB(dbEntry)
		require.NoError(t, err)
		assert.True(t, entry.CreatedAt.IsZero())
		assert.True(t, entry.UpdatedAt.IsZero())
	})
}

func TestStringToPgText(t *testing.T) {
	t.Run("with valid string", func(t *testing.T) {
		s := "test"
		result := StringToPgText(&s)
		assert.True(t, result.Valid)
		assert.Equal(t, "test", result.String)
	})

	t.Run("with nil", func(t *testing.T) {
		result := StringToPgText(nil)
		assert.False(t, result.Valid)
	})

	t.Run("with empty string", func(t *testing.T) {
		s := ""
		result := StringToPgText(&s)
		assert.False(t, result.Valid)
	})
}

func TestJoinWaitlistRequest(t *testing.T) {
	t.Run("valid request", func(t *testing.T) {
		req := JoinWaitlistRequest{
			Email: "test@example.com",
			Name:  "Test User",
		}
		assert.Equal(t, "test@example.com", req.Email)
		assert.Equal(t, "Test User", req.Name)
	})
}

func TestDataResponse(t *testing.T) {
	t.Run("valid response", func(t *testing.T) {
		data := Data{
			Message:  "Success",
			Position: 42,
		}
		assert.Equal(t, "Success", data.Message)
		assert.Equal(t, int64(42), data.Position)
	})
}

func TestEntry(t *testing.T) {
	t.Run("entry with all fields", func(t *testing.T) {
		name := "Test User"
		entry := Entry{
			Email: "test@example.com",
			Name:  &name,
		}
		assert.Equal(t, "test@example.com", entry.Email)
		assert.NotNil(t, entry.Name)
		assert.Equal(t, "Test User", *entry.Name)
	})

	t.Run("entry without name", func(t *testing.T) {
		entry := Entry{
			Email: "test@example.com",
			Name:  nil,
		}
		assert.Equal(t, "test@example.com", entry.Email)
		assert.Nil(t, entry.Name)
	})
}
