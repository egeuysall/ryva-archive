// Package validator provides common validation utilities for the API.
package validator

import (
	"regexp"
	"strings"

	"github.com/egeuysall/ryva/internal/shared/apperrors"
)

const (
	// MaxEmailLength is the maximum allowed length for email addresses per RFC 5321
	MaxEmailLength = 254
	// MinEmailLength is the minimum practical length for an email (a@b.c)
	MinEmailLength = 5
)

// emailRegex is a robust email validation pattern
// Covers most common email formats while being strict enough to prevent obvious errors
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// Email validates and normalizes an email address
// Returns the normalized email and an error if validation fails
func Email(email string) (string, error) {
	// Normalize: trim whitespace and convert to lowercase
	normalized := strings.ToLower(strings.TrimSpace(email))

	// Check if empty
	if normalized == "" {
		return "", apperrors.InvalidInput("Email is required")
	}

	// Check length constraints
	if len(normalized) < MinEmailLength {
		return "", apperrors.InvalidInput("Email is too short")
	}
	if len(normalized) > MaxEmailLength {
		return "", apperrors.InvalidInput("Email is too long")
	}

	// Validate format using regex
	if !emailRegex.MatchString(normalized) {
		return "", apperrors.InvalidEmail(normalized)
	}

	return normalized, nil
}

// IsValidEmail checks if an email is valid without normalizing
func IsValidEmail(email string) bool {
	_, err := Email(email)
	return err == nil
}
