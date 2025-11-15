package waitlist

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	httputil "github.com/egeuysall/ryva/internal/shared/http"

	"github.com/stretchr/testify/assert"
)

func TestHandler_Join_InvalidRequest(t *testing.T) {
	handler := &Handler{}

	httpReq := httptest.NewRequest(http.MethodPost, "/api/waitlist", bytes.NewReader([]byte("invalid json")))
	w := httptest.NewRecorder()

	handler.Join(w, httpReq)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var errResp httputil.APIResponse
	err := json.NewDecoder(w.Body).Decode(&errResp)
	assert.NoError(t, err)
	assert.False(t, errResp.Success)
	assert.NotNil(t, errResp.Error)
	assert.Contains(t, errResp.Error.Message, "Invalid request body")
}

func TestIsValidEmail(t *testing.T) {
	tests := []struct {
		email string
		valid bool
	}{
		{"test@example.com", true},
		{"user@domain.co", true},
		{"", false},
		{"notanemail", false},
		{"test@", false},
		{"@example.com", false},
		{"test@example", false},
	}

	for _, tt := range tests {
		t.Run(tt.email, func(t *testing.T) {
			result := isValidEmail(tt.email)
			assert.Equal(t, tt.valid, result)
		})
	}
}
