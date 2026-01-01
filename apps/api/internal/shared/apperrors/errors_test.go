package apperrors

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppError_Error(t *testing.T) {
	tests := []struct {
		name     string
		err      *AppError
		expected string
	}{
		{
			name: "error without internal",
			err: &AppError{
				Code:    CodeNotFound,
				Message: "Resource not found",
			},
			expected: "NOT_FOUND: Resource not found",
		},
		{
			name: "error with internal",
			err: &AppError{
				Code:     CodeInternal,
				Message:  "Something went wrong",
				Internal: errors.New("db connection failed"),
			},
			expected: "INTERNAL_ERROR: Something went wrong (internal: db connection failed)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.err.Error())
		})
	}
}

func TestAppError_Unwrap(t *testing.T) {
	internalErr := errors.New("internal error")
	appErr := &AppError{
		Code:     CodeInternal,
		Message:  "wrapper",
		Internal: internalErr,
	}

	assert.Equal(t, internalErr, appErr.Unwrap())
	assert.True(t, errors.Is(appErr, internalErr))
}

func TestAppError_WithDetails(t *testing.T) {
	err := New(CodeInvalidInput, "Invalid input", http.StatusBadRequest)

	err.WithDetails("field", "email")
	assert.Equal(t, "email", err.Details["field"])

	err.WithDetails("reason", "format")
	assert.Equal(t, "format", err.Details["reason"])
	assert.Len(t, err.Details, 2)
}

func TestAppError_WithInternal(t *testing.T) {
	internalErr := errors.New("db error")
	err := New(CodeDatabaseError, "Database failed", http.StatusInternalServerError)

	result := err.WithInternal(internalErr)

	assert.Equal(t, internalErr, result.Internal)
	assert.Same(t, err, result)
}

func TestNew(t *testing.T) {
	err := New(CodeNotFound, "Not found", http.StatusNotFound)

	assert.Equal(t, CodeNotFound, err.Code)
	assert.Equal(t, "Not found", err.Message)
	assert.Equal(t, http.StatusNotFound, err.StatusCode)
	assert.Nil(t, err.Internal)
	assert.Nil(t, err.Details)
}

func TestNotFound(t *testing.T) {
	t.Run("with message", func(t *testing.T) {
		err := NotFound("User not found")
		assert.Equal(t, CodeNotFound, err.Code)
		assert.Equal(t, "User not found", err.Message)
		assert.Equal(t, http.StatusNotFound, err.StatusCode)
	})

	t.Run("without message", func(t *testing.T) {
		err := NotFound("")
		assert.Equal(t, "Resource not found", err.Message)
	})
}

func TestAlreadyExists(t *testing.T) {
	t.Run("with message", func(t *testing.T) {
		err := AlreadyExists("Email already registered")
		assert.Equal(t, CodeAlreadyExists, err.Code)
		assert.Equal(t, "Email already registered", err.Message)
		assert.Equal(t, http.StatusConflict, err.StatusCode)
	})

	t.Run("without message", func(t *testing.T) {
		err := AlreadyExists("")
		assert.Equal(t, "Resource already exists", err.Message)
	})
}

func TestInvalidInput(t *testing.T) {
	t.Run("with message", func(t *testing.T) {
		err := InvalidInput("Missing required field")
		assert.Equal(t, CodeInvalidInput, err.Code)
		assert.Equal(t, "Missing required field", err.Message)
		assert.Equal(t, http.StatusBadRequest, err.StatusCode)
	})

	t.Run("without message", func(t *testing.T) {
		err := InvalidInput("")
		assert.Equal(t, "Invalid input", err.Message)
	})
}

func TestInvalidEmail(t *testing.T) {
	err := InvalidEmail("bad-email")
	assert.Equal(t, CodeInvalidEmail, err.Code)
	assert.Equal(t, "Invalid email address", err.Message)
	assert.Equal(t, http.StatusBadRequest, err.StatusCode)
	assert.Equal(t, "bad-email", err.Details["email"])
}

func TestValidationFailed(t *testing.T) {
	t.Run("with message", func(t *testing.T) {
		err := ValidationFailed("Field validation failed")
		assert.Equal(t, CodeValidationFailed, err.Code)
		assert.Equal(t, "Field validation failed", err.Message)
		assert.Equal(t, http.StatusUnprocessableEntity, err.StatusCode)
	})

	t.Run("without message", func(t *testing.T) {
		err := ValidationFailed("")
		assert.Equal(t, "Validation failed", err.Message)
	})
}

func TestUnauthorized(t *testing.T) {
	t.Run("with message", func(t *testing.T) {
		err := Unauthorized("Token expired")
		assert.Equal(t, CodeUnauthorized, err.Code)
		assert.Equal(t, "Token expired", err.Message)
		assert.Equal(t, http.StatusUnauthorized, err.StatusCode)
	})

	t.Run("without message", func(t *testing.T) {
		err := Unauthorized("")
		assert.Equal(t, "Unauthorized", err.Message)
	})
}

func TestForbidden(t *testing.T) {
	t.Run("with message", func(t *testing.T) {
		err := Forbidden("Access denied")
		assert.Equal(t, CodeForbidden, err.Code)
		assert.Equal(t, "Access denied", err.Message)
		assert.Equal(t, http.StatusForbidden, err.StatusCode)
	})

	t.Run("without message", func(t *testing.T) {
		err := Forbidden("")
		assert.Equal(t, "Forbidden", err.Message)
	})
}

func TestConflict(t *testing.T) {
	t.Run("with message", func(t *testing.T) {
		err := Conflict("Version mismatch")
		assert.Equal(t, CodeConflict, err.Code)
		assert.Equal(t, "Version mismatch", err.Message)
		assert.Equal(t, http.StatusConflict, err.StatusCode)
	})

	t.Run("without message", func(t *testing.T) {
		err := Conflict("")
		assert.Equal(t, "Resource conflict", err.Message)
	})
}

func TestInternal(t *testing.T) {
	t.Run("with message", func(t *testing.T) {
		err := Internal("Server crashed")
		assert.Equal(t, CodeInternal, err.Code)
		assert.Equal(t, "Server crashed", err.Message)
		assert.Equal(t, http.StatusInternalServerError, err.StatusCode)
	})

	t.Run("without message", func(t *testing.T) {
		err := Internal("")
		assert.Equal(t, "An internal error occurred", err.Message)
	})
}

func TestServiceUnavailable(t *testing.T) {
	t.Run("with message", func(t *testing.T) {
		err := ServiceUnavailable("Database down")
		assert.Equal(t, CodeServiceUnavail, err.Code)
		assert.Equal(t, "Database down", err.Message)
		assert.Equal(t, http.StatusServiceUnavailable, err.StatusCode)
	})

	t.Run("without message", func(t *testing.T) {
		err := ServiceUnavailable("")
		assert.Equal(t, "Service temporarily unavailable", err.Message)
	})
}

func TestTooManyRequests(t *testing.T) {
	t.Run("with message", func(t *testing.T) {
		err := TooManyRequests("Rate limit exceeded")
		assert.Equal(t, CodeTooManyReqs, err.Code)
		assert.Equal(t, "Rate limit exceeded", err.Message)
		assert.Equal(t, http.StatusTooManyRequests, err.StatusCode)
	})

	t.Run("without message", func(t *testing.T) {
		err := TooManyRequests("")
		assert.Equal(t, "Too many requests", err.Message)
	})
}

func TestQuotaExceeded(t *testing.T) {
	t.Run("with message", func(t *testing.T) {
		err := QuotaExceeded("Storage limit reached")
		assert.Equal(t, CodeQuotaExceeded, err.Code)
		assert.Equal(t, "Storage limit reached", err.Message)
		assert.Equal(t, http.StatusServiceUnavailable, err.StatusCode)
	})

	t.Run("without message", func(t *testing.T) {
		err := QuotaExceeded("")
		assert.Equal(t, "Quota exceeded", err.Message)
	})
}

func TestDuplicateKey(t *testing.T) {
	t.Run("with message", func(t *testing.T) {
		err := DuplicateKey("Email already exists")
		assert.Equal(t, CodeDuplicateKey, err.Code)
		assert.Equal(t, "Email already exists", err.Message)
		assert.Equal(t, http.StatusConflict, err.StatusCode)
	})

	t.Run("without message", func(t *testing.T) {
		err := DuplicateKey("")
		assert.Equal(t, "Duplicate entry", err.Message)
	})
}

func TestDatabaseError(t *testing.T) {
	t.Run("with message", func(t *testing.T) {
		err := DatabaseError("Connection timeout")
		assert.Equal(t, CodeDatabaseError, err.Code)
		assert.Equal(t, "Connection timeout", err.Message)
		assert.Equal(t, http.StatusInternalServerError, err.StatusCode)
	})

	t.Run("without message", func(t *testing.T) {
		err := DatabaseError("")
		assert.Equal(t, "Database operation failed", err.Message)
	})
}

func TestBusinessRuleViolation(t *testing.T) {
	t.Run("with message", func(t *testing.T) {
		err := BusinessRuleViolation("Cannot delete active user")
		assert.Equal(t, CodeBusinessRule, err.Code)
		assert.Equal(t, "Cannot delete active user", err.Message)
		assert.Equal(t, http.StatusBadRequest, err.StatusCode)
	})

	t.Run("without message", func(t *testing.T) {
		err := BusinessRuleViolation("")
		assert.Equal(t, "Business rule violation", err.Message)
	})
}

func TestIsAppError(t *testing.T) {
	t.Run("with AppError", func(t *testing.T) {
		err := NotFound("test")
		assert.True(t, IsAppError(err))
	})

	t.Run("with standard error", func(t *testing.T) {
		err := errors.New("standard error")
		assert.False(t, IsAppError(err))
	})

	t.Run("with wrapped AppError", func(t *testing.T) {
		appErr := NotFound("test")
		wrapped := appErr.WithInternal(errors.New("internal"))
		assert.True(t, IsAppError(wrapped))
	})
}

func TestAsAppError(t *testing.T) {
	t.Run("with AppError", func(t *testing.T) {
		err := NotFound("test")
		appErr, ok := AsAppError(err)
		require.True(t, ok)
		assert.Equal(t, CodeNotFound, appErr.Code)
	})

	t.Run("with standard error", func(t *testing.T) {
		err := errors.New("standard error")
		appErr, ok := AsAppError(err)
		assert.False(t, ok)
		assert.Nil(t, appErr)
	})
}

func TestGetStatusCode(t *testing.T) {
	t.Run("with AppError", func(t *testing.T) {
		err := NotFound("test")
		assert.Equal(t, http.StatusNotFound, GetStatusCode(err))
	})

	t.Run("with standard error", func(t *testing.T) {
		err := errors.New("standard error")
		assert.Equal(t, http.StatusInternalServerError, GetStatusCode(err))
	})
}
