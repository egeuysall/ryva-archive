// Package stringutil provides utility functions for string manipulation,
// including slug generation and validation for URL-safe identifiers.
package stringutil

import (
	"regexp"
	"strings"
)

// GenerateSlug converts a string into a URL-safe slug
// Rules:
// - Converts to lowercase
// - Replaces spaces and underscores with hyphens
// - Removes special characters except hyphens
// - Removes consecutive hyphens
// - Trims leading and trailing hyphens
// - Returns empty string if result is invalid
func GenerateSlug(s string) string {
	// Convert to lowercase
	slug := strings.ToLower(s)

	// Replace spaces and underscores with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "_", "-")

	// Remove all non-ASCII alphanumeric characters except hyphens
	var builder strings.Builder
	for _, r := range slug {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			builder.WriteRune(r)
		}
	}
	slug = builder.String()

	// Remove consecutive hyphens
	consecutiveHyphens := regexp.MustCompile(`-+`)
	slug = consecutiveHyphens.ReplaceAllString(slug, "-")

	// Trim leading and trailing hyphens
	slug = strings.Trim(slug, "-")

	// If slug is too short or too long, return empty
	if len(slug) < 3 || len(slug) > 63 {
		return ""
	}

	// Validate final format: must start and end with alphanumeric
	validSlug := regexp.MustCompile(`^[a-z0-9][a-z0-9-]*[a-z0-9]$`)
	if !validSlug.MatchString(slug) {
		return ""
	}

	return slug
}

// IsValidSlug checks if a string is a valid slug format
func IsValidSlug(slug string) bool {
	if len(slug) < 3 || len(slug) > 63 {
		return false
	}

	// Must match pattern: ^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$
	slugPattern := regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`)
	return slugPattern.MatchString(slug)
}
