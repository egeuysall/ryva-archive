package unit

import (
	"testing"

	"github.com/egeuysall/ryva/internal/modules/waitlist"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
)

func TestStringToPgText(t *testing.T) {
	tests := []struct {
		name  string
		input *string
		want  pgtype.Text
	}{
		{
			name:  "nil string returns invalid pgtype.Text",
			input: nil,
			want:  pgtype.Text{Valid: false},
		},
		{
			name:  "non-nil string returns valid pgtype.Text",
			input: stringPtr("test"),
			want:  pgtype.Text{String: "test", Valid: true},
		},
		{
			name:  "empty string returns invalid pgtype.Text",
			input: stringPtr(""),
			want:  pgtype.Text{Valid: false},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := waitlist.StringToPgText(tt.input)
			assert.Equal(t, tt.want.Valid, result.Valid)
			if tt.want.Valid {
				assert.Equal(t, tt.want.String, result.String)
			}
		})
	}
}

func stringPtr(s string) *string {
	return &s
}
