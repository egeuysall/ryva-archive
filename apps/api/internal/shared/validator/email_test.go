package validator

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEmail_ValidEmails(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple valid email",
			input:    "test@example.com",
			expected: "test@example.com",
		},
		{
			name:     "email with subdomain",
			input:    "user@mail.example.com",
			expected: "user@mail.example.com",
		},
		{
			name:     "email with plus sign",
			input:    "user+tag@example.com",
			expected: "user+tag@example.com",
		},
		{
			name:     "email with dots in local part",
			input:    "first.last@example.com",
			expected: "first.last@example.com",
		},
		{
			name:     "email with numbers",
			input:    "user123@example456.com",
			expected: "user123@example456.com",
		},
		{
			name:     "email with underscore",
			input:    "user_name@example.com",
			expected: "user_name@example.com",
		},
		{
			name:     "email with hyphen in domain",
			input:    "user@my-domain.com",
			expected: "user@my-domain.com",
		},
		{
			name:     "email with percentage",
			input:    "user%test@example.com",
			expected: "user%test@example.com",
		},
		{
			name:     "uppercase email normalized to lowercase",
			input:    "User@EXAMPLE.COM",
			expected: "user@example.com",
		},
		{
			name:     "email with whitespace trimmed",
			input:    "  user@example.com  ",
			expected: "user@example.com",
		},
		{
			name:     "email with tabs trimmed",
			input:    "\tuser@example.com\t",
			expected: "user@example.com",
		},
		{
			name:     "mixed case with whitespace",
			input:    "  UsEr@ExAmPlE.CoM  ",
			expected: "user@example.com",
		},
		{
			name:     "long TLD",
			input:    "user@example.technology",
			expected: "user@example.technology",
		},
		{
			name:     "short TLD",
			input:    "user@example.co",
			expected: "user@example.co",
		},
		{
			name:     "multiple dots in domain",
			input:    "user@mail.corporate.example.com",
			expected: "user@mail.corporate.example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Email(tt.input)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEmail_InvalidEmails(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		errSubstr string
	}{
		{
			name:      "empty string",
			input:     "",
			errSubstr: "Email is required",
		},
		{
			name:      "whitespace only",
			input:     "   ",
			errSubstr: "Email is required",
		},
		{
			name:      "tabs only",
			input:     "\t\t\t",
			errSubstr: "Email is required",
		},
		{
			name:      "missing @ symbol",
			input:     "notanemail",
			errSubstr: "invalid email",
		},
		{
			name:      "missing local part",
			input:     "@example.com",
			errSubstr: "invalid email",
		},
		{
			name:      "missing domain",
			input:     "user@",
			errSubstr: "invalid email",
		},
		{
			name:      "missing TLD",
			input:     "user@example",
			errSubstr: "invalid email",
		},
		{
			name:      "multiple @ symbols",
			input:     "user@@example.com",
			errSubstr: "invalid email",
		},
		{
			name:      "multiple @ symbols v2",
			input:     "user@domain@example.com",
			errSubstr: "invalid email",
		},
		{
			name:      "too short - missing TLD",
			input:     "a@b",
			errSubstr: "Email is too short",
		},
		{
			name:      "too short - barely",
			input:     "a@b.",
			errSubstr: "Email is too short",
		},
		{
			name:      "spaces in email",
			input:     "user name@example.com",
			errSubstr: "invalid email",
		},
		{
			name:      "special chars in local part",
			input:     "user!name@example.com",
			errSubstr: "invalid email",
		},

		{
			name:      "TLD too short",
			input:     "user@example.c",
			errSubstr: "invalid email",
		},

		{
			name:      "missing domain after @",
			input:     "user@.com",
			errSubstr: "invalid email",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Email(tt.input)
			require.Error(t, err)
			assert.Empty(t, result)
			assert.Contains(t, strings.ToLower(err.Error()), strings.ToLower(tt.errSubstr))
		})
	}
}

func TestEmail_TooLong(t *testing.T) {
	// Create an email that exceeds MaxEmailLength (254 chars)
	// Total length: 244 (local) + 1 (@) + 11 (domain) = 256 chars which exceeds limit
	localPart := strings.Repeat("a", 244)
	domain := "example.com"
	longEmail := localPart + "@" + domain

	result, err := Email(longEmail)
	require.Error(t, err)
	assert.Empty(t, result)
	assert.Contains(t, err.Error(), "Email is too long")
}

func TestEmail_TooShort(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "4 chars",
			input: "a@bc",
		},
		{
			name:  "3 chars",
			input: "a@b",
		},
		{
			name:  "2 chars",
			input: "ab",
		},
		{
			name:  "1 char",
			input: "a",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Email(tt.input)
			require.Error(t, err)
			assert.Empty(t, result)
			assert.Contains(t, err.Error(), "Email is too short")
		})
	}
}

func TestEmail_EdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		wantErr  bool
	}{
		{
			name:     "minimum valid length",
			input:    "a@b.co",
			expected: "a@b.co",
			wantErr:  false,
		},
		{
			name:     "maximum local part length",
			input:    strings.Repeat("a", 64) + "@example.com",
			expected: strings.Repeat("a", 64) + "@example.com",
			wantErr:  false,
		},
		{
			name:    "just under max length",
			input:   strings.Repeat("a", 240) + "@example.com",
			wantErr: false,
		},
		{
			name:    "exactly max length",
			input:   strings.Repeat("a", 242) + "@example.com", // 242 + 1(@) + 11(example.com) = 254
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Email(tt.input)
			if tt.wantErr {
				require.Error(t, err)
				assert.Empty(t, result)
			} else {
				require.NoError(t, err)
				if tt.expected != "" {
					assert.Equal(t, tt.expected, result)
				} else {
					assert.NotEmpty(t, result)
				}
			}
		})
	}
}

func TestIsValidEmail(t *testing.T) {
	tests := []struct {
		name  string
		input string
		valid bool
	}{
		{
			name:  "valid email",
			input: "test@example.com",
			valid: true,
		},
		{
			name:  "invalid email - no @",
			input: "notanemail",
			valid: false,
		},
		{
			name:  "invalid email - no domain",
			input: "user@",
			valid: false,
		},
		{
			name:  "empty string",
			input: "",
			valid: false,
		},
		{
			name:  "valid with uppercase",
			input: "User@EXAMPLE.COM",
			valid: true,
		},
		{
			name:  "valid with whitespace",
			input: "  user@example.com  ",
			valid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidEmail(tt.input)
			assert.Equal(t, tt.valid, result)
		})
	}
}

func TestEmail_Normalization(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "all uppercase",
			input:    "USER@EXAMPLE.COM",
			expected: "user@example.com",
		},
		{
			name:     "mixed case",
			input:    "UsEr@ExAmPlE.cOm",
			expected: "user@example.com",
		},
		{
			name:     "leading whitespace",
			input:    "   user@example.com",
			expected: "user@example.com",
		},
		{
			name:     "trailing whitespace",
			input:    "user@example.com   ",
			expected: "user@example.com",
		},
		{
			name:     "both leading and trailing whitespace",
			input:    "  user@example.com  ",
			expected: "user@example.com",
		},
		{
			name:     "newline chars",
			input:    "\nuser@example.com\n",
			expected: "user@example.com",
		},
		{
			name:     "mixed whitespace and case",
			input:    "  UsEr@EXAMPLE.com  ",
			expected: "user@example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Email(tt.input)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func BenchmarkEmail_Valid(b *testing.B) {
	email := "user@example.com"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = Email(email)
	}
}

func BenchmarkEmail_Invalid(b *testing.B) {
	email := "invalid-email"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = Email(email)
	}
}

func BenchmarkIsValidEmail(b *testing.B) {
	email := "user@example.com"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = IsValidEmail(email)
	}
}
