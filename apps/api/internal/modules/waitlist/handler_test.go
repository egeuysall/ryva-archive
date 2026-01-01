package waitlist

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	httputil "github.com/egeuysall/ryva/internal/shared/httputil"
	"github.com/egeuysall/ryva/internal/shared/validator"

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

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name      string
		email     string
		wantError bool
	}{
		{"valid email", "test@example.com", false},
		{"valid email with subdomain", "user@mail.domain.co", false},
		{"valid email with plus", "test+tag@example.com", false},
		{"valid email with dots", "first.last@example.com", false},
		{"valid email with numbers", "test123@example.com", false},
		{"empty string", "", true},
		{"whitespace only", "   ", true},
		{"no at symbol", "notanemail", true},
		{"no domain", "test@", true},
		{"no local part", "@example.com", true},
		{"no TLD", "test@example", true},
		{"multiple at symbols", "test@@example.com", true},
		{"too short", "a@b", true},
		{"too long", "verylongemailaddress" + string(make([]byte, 250)) + "@example.com", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validator.Email(tt.email)
			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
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
