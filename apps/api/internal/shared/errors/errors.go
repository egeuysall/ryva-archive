// Package errors provides custom error types and error handling utilities.
package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// ErrorCode represents a domain-specific error code
type ErrorCode string

const (
	// CodeInternal represents an internal server error
	CodeInternal ErrorCode = "INTERNAL_ERROR"
	// CodeNotFound represents a resource not found error
	CodeNotFound ErrorCode = "NOT_FOUND"
	// CodeAlreadyExists represents a resource already exists error
	CodeAlreadyExists ErrorCode = "ALREADY_EXISTS"
	// CodeInvalidInput represents an invalid input error
	CodeInvalidInput ErrorCode = "INVALID_INPUT"
	// CodeUnauthorized represents an unauthorized access error
	CodeUnauthorized ErrorCode = "UNAUTHORIZED"
	// CodeForbidden represents a forbidden access error
	CodeForbidden ErrorCode = "FORBIDDEN"
	// CodeConflict represents a resource conflict error
	CodeConflict ErrorCode = "CONFLICT"
	// CodeServiceUnavail represents a service unavailable error
	CodeServiceUnavail ErrorCode = "SERVICE_UNAVAILABLE"
	// CodeTooManyReqs represents a too many requests error
	CodeTooManyReqs ErrorCode = "TOO_MANY_REQUESTS"

	// CodeValidationFailed represents a validation failure error
	CodeValidationFailed ErrorCode = "VALIDATION_FAILED"
	// CodeInvalidEmail represents an invalid email error
	CodeInvalidEmail ErrorCode = "INVALID_EMAIL"
	// CodeInvalidFormat represents an invalid format error
	CodeInvalidFormat ErrorCode = "INVALID_FORMAT"
	// CodeMissingField represents a missing field error
	CodeMissingField ErrorCode = "MISSING_FIELD"

	// CodeDatabaseError represents a database operation error
	CodeDatabaseError ErrorCode = "DATABASE_ERROR"
	// CodeDuplicateKey represents a duplicate key error
	CodeDuplicateKey ErrorCode = "DUPLICATE_KEY"
	// CodeForeignKey represents a foreign key violation error
	CodeForeignKey ErrorCode = "FOREIGN_KEY_VIOLATION"

	// CodeBusinessRule represents a business rule violation error
	CodeBusinessRule ErrorCode = "BUSINESS_RULE_VIOLATION"
	// CodeQuotaExceeded represents a quota exceeded error
	CodeQuotaExceeded ErrorCode = "QUOTA_EXCEEDED"
)

// AppError represents a structured application error
type AppError struct {
	Internal   error
	Details    map[string]interface{}
	Code       ErrorCode
	Message    string
	StatusCode int
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Internal != nil {
		return fmt.Sprintf("%s: %s (internal: %v)", e.Code, e.Message, e.Internal)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap returns the internal error for errors.Is and errors.As
func (e *AppError) Unwrap() error {
	return e.Internal
}

// WithDetails adds additional context to the error
func (e *AppError) WithDetails(key string, value interface{}) *AppError {
	if e.Details == nil {
		e.Details = make(map[string]interface{})
	}
	e.Details[key] = value
	return e
}

// WithInternal sets the internal error
func (e *AppError) WithInternal(err error) *AppError {
	e.Internal = err
	return e
}

// New creates a new AppError
func New(code ErrorCode, message string, statusCode int) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
	}
}

// Predefined error constructors

// NotFound creates a not found error
func NotFound(message string) *AppError {
	if message == "" {
		message = "Resource not found"
	}
	return New(CodeNotFound, message, http.StatusNotFound)
}

// AlreadyExists creates an already exists error
func AlreadyExists(message string) *AppError {
	if message == "" {
		message = "Resource already exists"
	}
	return New(CodeAlreadyExists, message, http.StatusConflict)
}

// InvalidInput creates an invalid input error
func InvalidInput(message string) *AppError {
	if message == "" {
		message = "Invalid input"
	}
	return New(CodeInvalidInput, message, http.StatusBadRequest)
}

// InvalidEmail creates an invalid email error
func InvalidEmail(email string) *AppError {
	return New(CodeInvalidEmail, "Invalid email address", http.StatusBadRequest).
		WithDetails("email", email)
}

// ValidationFailed creates a validation failed error
func ValidationFailed(message string) *AppError {
	if message == "" {
		message = "Validation failed"
	}
	return New(CodeValidationFailed, message, http.StatusUnprocessableEntity)
}

// Unauthorized creates an unauthorized error
func Unauthorized(message string) *AppError {
	if message == "" {
		message = "Unauthorized"
	}
	return New(CodeUnauthorized, message, http.StatusUnauthorized)
}

// Forbidden creates a forbidden error
func Forbidden(message string) *AppError {
	if message == "" {
		message = "Forbidden"
	}
	return New(CodeForbidden, message, http.StatusForbidden)
}

// Conflict creates a conflict error
func Conflict(message string) *AppError {
	if message == "" {
		message = "Resource conflict"
	}
	return New(CodeConflict, message, http.StatusConflict)
}

// Internal creates an internal server error
func Internal(message string) *AppError {
	if message == "" {
		message = "An internal error occurred"
	}
	return New(CodeInternal, message, http.StatusInternalServerError)
}

// ServiceUnavailable creates a service unavailable error
func ServiceUnavailable(message string) *AppError {
	if message == "" {
		message = "Service temporarily unavailable"
	}
	return New(CodeServiceUnavail, message, http.StatusServiceUnavailable)
}

// TooManyRequests creates a too many requests error
func TooManyRequests(message string) *AppError {
	if message == "" {
		message = "Too many requests"
	}
	return New(CodeTooManyReqs, message, http.StatusTooManyRequests)
}

// QuotaExceeded creates a quota exceeded error
func QuotaExceeded(message string) *AppError {
	if message == "" {
		message = "Quota exceeded"
	}
	return New(CodeQuotaExceeded, message, http.StatusServiceUnavailable)
}

// DuplicateKey creates a duplicate key error
func DuplicateKey(message string) *AppError {
	if message == "" {
		message = "Duplicate entry"
	}
	return New(CodeDuplicateKey, message, http.StatusConflict)
}

// DatabaseError creates a database error
func DatabaseError(message string) *AppError {
	if message == "" {
		message = "Database operation failed"
	}
	return New(CodeDatabaseError, message, http.StatusInternalServerError)
}

// BusinessRuleViolation creates a business rule violation error
func BusinessRuleViolation(message string) *AppError {
	if message == "" {
		message = "Business rule violation"
	}
	return New(CodeBusinessRule, message, http.StatusBadRequest)
}

// IsAppError checks if an error is an AppError
func IsAppError(err error) bool {
	var appErr *AppError
	return errors.As(err, &appErr)
}

// AsAppError attempts to convert an error to AppError
func AsAppError(err error) (*AppError, bool) {
	var appErr *AppError
	ok := errors.As(err, &appErr)
	return appErr, ok
}

// GetStatusCode extracts HTTP status code from error
func GetStatusCode(err error) int {
	if appErr, ok := AsAppError(err); ok {
		return appErr.StatusCode
	}
	return http.StatusInternalServerError
}
