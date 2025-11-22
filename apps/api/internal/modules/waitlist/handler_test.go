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
		name  string
		email string
		valid bool
	}{
		{"valid email", "test@example.com", true},
		{"valid email with subdomain", "user@mail.domain.co", true},
		{"valid email with plus", "test+tag@example.com", true},
		{"valid email with dots", "first.last@example.com", true},
		{"valid email with numbers", "test123@example.com", true},
		{"empty string", "", false},
		{"whitespace only", "   ", false},
		{"no at symbol", "notanemail", false},
		{"no domain", "test@", false},
		{"no local part", "@example.com", false},
		{"no TLD", "test@example", false},
		{"multiple at symbols", "test@@example.com", false},
		{"leading space trimmed", " test@example.com", true},
		{"trailing space trimmed", "test@example.com ", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidEmail(tt.email)
			assert.Equal(t, tt.valid, result)
		})
	}
}

func TestNewHandler(t *testing.T) {
	handler := NewHandler(nil)
	assert.NotNil(t, handler)
}

func TestNewService(t *testing.T) {
	service := NewService(nil, nil)
	assert.NotNil(t, service)
}
