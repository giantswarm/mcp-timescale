package server

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCIMDEnvironmentDefaults(t *testing.T) {
	for _, testCase := range []struct {
		name, value             string
		unset, enabled, invalid bool
	}{
		{name: "unset", unset: true, enabled: true},
		{name: "empty", enabled: true},
		{name: "enabled", value: "true", enabled: true},
		{name: "disabled", value: "false"},
		{name: "invalid", value: "invalid", invalid: true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("OAUTH_ISSUER", "https://mcp.example")
			t.Setenv("OAUTH_PROVIDER", "dex")
			t.Setenv("OAUTH_DEX_ISSUER_URL", "https://dex.example")
			t.Setenv("OAUTH_DEX_CLIENT_ID", "mcp")
			t.Setenv("OAUTH_DEX_CLIENT_SECRET", "secret")
			t.Setenv("OAUTH_ENABLE_CLIENT_ID_METADATA_DOCUMENTS", testCase.value)
			if testCase.unset {
				require.NoError(t, os.Unsetenv("OAUTH_ENABLE_CLIENT_ID_METADATA_DOCUMENTS"))
			}
			settings, err := oauthSettingsFromEnv()
			if testCase.invalid {
				require.ErrorContains(t, err, "OAUTH_ENABLE_CLIENT_ID_METADATA_DOCUMENTS")
				return
			}
			require.NoError(t, err)
			require.Equal(t, testCase.enabled, settings.Server.EnableClientIDMetadataDocuments)
		})
	}
}
