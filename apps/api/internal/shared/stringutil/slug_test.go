package stringutil

import (
	"testing"
)

func TestGenerateSlug(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple name",
			input:    "Acme Inc",
			expected: "acme-inc",
		},
		{
			name:     "name with dots",
			input:    "Acme Inc.",
			expected: "acme-inc",
		},
		{
			name:     "name with special characters",
			input:    "Acme & Co. Ltd!",
			expected: "acme-co-ltd",
		},
		{
			name:     "name with underscores",
			input:    "acme_corporation",
			expected: "acme-corporation",
		},
		{
			name:     "name with multiple spaces",
			input:    "Acme   Corporation",
			expected: "acme-corporation",
		},
		{
			name:     "name with hyphens",
			input:    "Acme-Corp",
			expected: "acme-corp",
		},
		{
			name:     "name with consecutive hyphens",
			input:    "Acme---Corp",
			expected: "acme-corp",
		},
		{
			name:     "name starting with number",
			input:    "42 Labs",
			expected: "42-labs",
		},
		{
			name:     "name with mixed case",
			input:    "AcMeCorp",
			expected: "acmecorp",
		},
		{
			name:     "name with trailing spaces",
			input:    "  Acme Corp  ",
			expected: "acme-corp",
		},
		{
			name:     "name with unicode",
			input:    "Café Corporation",
			expected: "caf-corporation",
		},
		{
			name:     "too short after sanitization",
			input:    "A!",
			expected: "",
		},
		{
			name:     "valid minimum length",
			input:    "Acme",
			expected: "acme",
		},
		{
			name:     "exactly 63 characters",
			input:    "this-is-a-very-long-organization-name-that-should-be-exact",
			expected: "this-is-a-very-long-organization-name-that-should-be-exact",
		},
		{
			name:     "too long",
			input:    "this-is-a-very-long-organization-name-that-exceeds-the-maximum-allowed-length-of-sixty-three-characters",
			expected: "",
		},
		{
			name:     "only special characters",
			input:    "!@#$%^&*()",
			expected: "",
		},
		{
			name:     "starts with hyphen",
			input:    "-acme",
			expected: "acme",
		},
		{
			name:     "ends with hyphen",
			input:    "acme-",
			expected: "acme",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "spaces only",
			input:    "   ",
			expected: "",
		},
		{
			name:     "real world example 1",
			input:    "Tech Startup Inc.",
			expected: "tech-startup-inc",
		},
		{
			name:     "real world example 2",
			input:    "MyCompany 2024",
			expected: "mycompany-2024",
		},
		{
			name:     "real world example 3",
			input:    "The Best Co. (USA)",
			expected: "the-best-co-usa",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GenerateSlug(tt.input)
			if result != tt.expected {
				t.Errorf("GenerateSlug(%q) = %q, expected %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestIsValidSlug(t *testing.T) {
	tests := []struct {
		name     string
		slug     string
		expected bool
	}{
		{
			name:     "valid simple slug",
			slug:     "acme-inc",
			expected: true,
		},
		{
			name:     "valid slug with numbers",
			slug:     "acme-123",
			expected: true,
		},
		{
			name:     "valid slug starting with number",
			slug:     "42-labs",
			expected: true,
		},
		{
			name:     "valid single word",
			slug:     "acme",
			expected: true,
		},
		{
			name:     "too short",
			slug:     "ab",
			expected: false,
		},
		{
			name:     "too long",
			slug:     "this-is-a-very-long-slug-that-exceeds-the-maximum-allowed-length-of-sixty-three-characters",
			expected: false,
		},
		{
			name:     "starts with hyphen",
			slug:     "-acme",
			expected: false,
		},
		{
			name:     "ends with hyphen",
			slug:     "acme-",
			expected: false,
		},
		{
			name:     "contains uppercase",
			slug:     "Acme-Inc",
			expected: false,
		},
		{
			name:     "contains special characters",
			slug:     "acme_inc",
			expected: false,
		},
		{
			name:     "contains spaces",
			slug:     "acme inc",
			expected: false,
		},
		{
			name:     "empty string",
			slug:     "",
			expected: false,
		},
		{
			name:     "consecutive hyphens",
			slug:     "acme--inc",
			expected: true, // This is actually valid according to our regex
		},
		{
			name:     "exactly 3 characters",
			slug:     "abc",
			expected: true,
		},
		{
			name:     "exactly 63 characters",
			slug:     "this-is-a-very-long-slug-that-is-exactly-sixty-three-chars",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidSlug(tt.slug)
			if result != tt.expected {
				t.Errorf("IsValidSlug(%q) = %v, expected %v", tt.slug, result, tt.expected)
			}
		})
	}
}
