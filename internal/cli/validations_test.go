package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestValidateRootFlags_APIKey verifies that the API key is trimmed and that
// keys containing control characters are rejected.
func TestValidateRootFlags_APIKey(t *testing.T) {
	testCases := []struct {
		name        string
		apiKey      string
		expectedKey string
		expectErr   bool
	}{
		{name: "Empty key", apiKey: "", expectedKey: ""},
		{name: "Whitespace-only key", apiKey: "  \n", expectedKey: ""},
		{name: "Valid key", apiKey: "sk-test-123", expectedKey: "sk-test-123"},
		{name: "Trailing CRLF is trimmed", apiKey: "sk-test-123\r\n", expectedKey: "sk-test-123"},
		{name: "Surrounding spaces are trimmed", apiKey: "  sk-test-123 ", expectedKey: "sk-test-123"},
		{name: "Embedded newline is rejected", apiKey: "sk-test\n123", expectErr: true},
		{name: "Embedded NUL is rejected", apiKey: "sk-test\x00123", expectErr: true},
	}

	// Restore package-level flag values after the test.
	origBaseURL, origModel, origAPIKey := rootBaseURL, rootModel, rootAPIKey
	t.Cleanup(func() { rootBaseURL, rootModel, rootAPIKey = origBaseURL, origModel, origAPIKey })

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			rootBaseURL, rootModel, rootAPIKey = "http://localhost:8080", "test-model", tc.apiKey

			err := validateRootFlags()
			if tc.expectErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "API key")
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.expectedKey, rootAPIKey)
		})
	}
}
