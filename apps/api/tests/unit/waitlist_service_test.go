package unit

import (
	"testing"

	"github.com/egeuysall/ryva/internal/modules/waitlist"
	"github.com/stretchr/testify/assert"
)

func TestJoinWaitlistRequest(t *testing.T) {
	tests := []struct {
		name    string
		request waitlist.JoinWaitlistRequest
	}{
		{
			name: "valid request with name",
			request: waitlist.JoinWaitlistRequest{
				Email: "test@example.com",
				Name:  "Test User",
			},
		},
		{
			name: "valid request without name",
			request: waitlist.JoinWaitlistRequest{
				Email: "test@example.com",
				Name:  "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotEmpty(t, tt.request.Email)
		})
	}
}

func TestDataResponse(t *testing.T) {
	tests := []struct {
		name string
		data waitlist.Data
	}{
		{
			name: "valid response",
			data: waitlist.Data{
				Message:  "Successfully joined the waitlist!",
				Position: 42,
			},
		},
		{
			name: "valid response with zero position",
			data: waitlist.Data{
				Message:  "Successfully joined the waitlist!",
				Position: 0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotEmpty(t, tt.data.Message)
			assert.GreaterOrEqual(t, tt.data.Position, int64(0))
		})
	}
}
