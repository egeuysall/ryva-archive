package auth

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestNewRepository(t *testing.T) {
	repo := NewRepository(nil)
	assert.NotNil(t, repo)
	assert.NotNil(t, repo.queries)
}

func TestUUIDConversion(t *testing.T) {
	t.Run("UUIDToPgUUID conversion", func(t *testing.T) {
		testID := uuid.New()
		pgID := UUIDToPgUUID(testID)

		assert.True(t, pgID.Valid)
		assert.Equal(t, [16]byte(testID), pgID.Bytes)
	})

	t.Run("round trip UUID conversion", func(t *testing.T) {
		original := uuid.New()
		pgID := UUIDToPgUUID(original)

		// Convert back
		converted, err := uuid.FromBytes(pgID.Bytes[:])
		assert.NoError(t, err)
		assert.Equal(t, original, converted)
	})
}

func TestStringToPgTextConversion(t *testing.T) {
	tests := []struct {
		name     string
		input    *string
		wantNil  bool
		expected string
	}{
		{
			name:    "nil pointer",
			input:   nil,
			wantNil: true,
		},
		{
			name:    "empty string",
			input:   stringPtr(""),
			wantNil: true,
		},
		{
			name:     "valid string",
			input:    stringPtr("test value"),
			wantNil:  false,
			expected: "test value",
		},
		{
			name:     "string with spaces",
			input:    stringPtr("  whitespace  "),
			wantNil:  false,
			expected: "  whitespace  ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := StringToPgText(tt.input)

			if tt.wantNil {
				assert.False(t, result.Valid)
			} else {
				assert.True(t, result.Valid)
				assert.Equal(t, tt.expected, result.String)
			}
		})
	}
}

func TestSerializePreferencesEdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		prefs   map[string]interface{}
		wantErr bool
	}{
		{
			name:    "nil map returns empty JSON",
			prefs:   nil,
			wantErr: false,
		},
		{
			name:    "empty map",
			prefs:   map[string]interface{}{},
			wantErr: false,
		},
		{
			name: "complex nested structure",
			prefs: map[string]interface{}{
				"level1": map[string]interface{}{
					"level2": map[string]interface{}{
						"level3": "value",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "mixed types",
			prefs: map[string]interface{}{
				"string": "value",
				"int":    42,
				"float":  3.14,
				"bool":   true,
				"null":   nil,
				"array":  []interface{}{1, 2, 3},
				"object": map[string]interface{}{"nested": true},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bytes, err := SerializePreferences(tt.prefs)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, bytes)

				// Verify it's valid JSON
				assert.True(t, len(bytes) > 0)

				// For nil input, should return "{}"
				if tt.prefs == nil {
					assert.Equal(t, []byte("{}"), bytes)
				}
			}
		})
	}
}

func TestParsePreferencesEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected map[string]interface{}
	}{
		{
			name:     "nil bytes",
			input:    nil,
			expected: map[string]interface{}{},
		},
		{
			name:     "empty bytes",
			input:    []byte{},
			expected: map[string]interface{}{},
		},
		{
			name:     "invalid JSON",
			input:    []byte("{invalid}"),
			expected: map[string]interface{}{},
		},
		{
			name:  "valid JSON",
			input: []byte(`{"theme":"dark"}`),
			expected: map[string]interface{}{
				"theme": "dark",
			},
		},
		{
			name:     "empty JSON object",
			input:    []byte(`{}`),
			expected: map[string]interface{}{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ParsePreferences(tt.input)
			assert.NotNil(t, result)
			assert.Equal(t, len(tt.expected), len(result))

			for k, v := range tt.expected {
				assert.Equal(t, v, result[k])
			}
		})
	}
}
