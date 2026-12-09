package commands_test

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sumup/sumup-cli/internal/commands"
	"github.com/sumup/sumup-cli/internal/config"
)

func TestAuthProfiles(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	t.Setenv("SUMUP_SANDBOX_API_KEY", "fake-sandbox-key")
	t.Setenv("SUMUP_LIVE_API_KEY", "fake-live-key")
	for _, name := range []string{"SUMUP_API_KEY", "SUMUP_MERCHANT_CODE"} {
		t.Setenv(name, "")
		require.NoError(t, os.Unsetenv(name))
	}

	run := func(t *testing.T, args ...string) string {
		t.Helper()
		var stdout, stderr bytes.Buffer
		require.Zero(t, commands.Run(t.Context(), append([]string{"sumup"}, args...), nil, &stdout, &stderr), stderr.String())
		return stdout.String()
	}

	require.NoError(t, config.SetCurrentMerchantCode("MDEFAULT"))
	assert.Empty(t, run(t, "auth", "set", "sandbox", "--merchant-code", "MTEST", "--api-key-env", "SUMUP_SANDBOX_API_KEY"))
	assert.Empty(t, run(t, "auth", "set", "live", "--merchant-code", "MLIVE", "--api-key-env", "SUMUP_LIVE_API_KEY"))
	assert.Empty(t, run(t, "auth", "use", "sandbox"))
	configFile, err := os.ReadFile(filepath.Join(dir, "sumup", "sumup.json"))
	require.NoError(t, err)
	assert.NotContains(t, string(configFile), "fake-sandbox-key")
	assert.NotContains(t, string(configFile), "fake-live-key")

	t.Run("shows the effective credential and merchant offline", func(t *testing.T) {
		assert.JSONEq(t, `{"profile":"sandbox","credential_source":"SUMUP_SANDBOX_API_KEY","credential_configured":true,"merchant_code":"MTEST","merchant_source":"profile"}`, run(t, "auth", "status"))
		assert.JSONEq(t, `{"profile":"live","credential_source":"SUMUP_LIVE_API_KEY","credential_configured":true,"merchant_code":"MCMD","merchant_source":"--merchant-code"}`, run(t, "--profile", "live", "auth", "status", "--merchant-code", "MCMD"))
		assert.JSONEq(t, `[{"name":"live","active":false,"merchant_code":"MLIVE","api_key_env":"SUMUP_LIVE_API_KEY"},{"name":"sandbox","active":true,"merchant_code":"MTEST","api_key_env":"SUMUP_SANDBOX_API_KEY"}]`, run(t, "auth", "list"))
	})

	t.Run("reports an unavailable profile credential offline", func(t *testing.T) {
		t.Setenv("SUMUP_SANDBOX_API_KEY", "")
		assert.JSONEq(t, `{"profile":"sandbox","credential_source":"SUMUP_SANDBOX_API_KEY","credential_configured":false,"merchant_code":"MTEST","merchant_source":"profile"}`, run(t, "auth", "status"))
	})

	t.Run("uses the credential and merchant chosen for an API request", func(t *testing.T) {
		var request *http.Request
		previous := http.DefaultClient
		http.DefaultClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			request = r
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("{}"))}, nil
		})}
		t.Cleanup(func() { http.DefaultClient = previous })

		run(t, "--profile", "live", "--json", "merchants", "get")
		require.NotNil(t, request)
		assert.Equal(t, "Bearer fake-live-key", request.Header.Get("Authorization"))
		assert.Equal(t, "/v1/merchants/MLIVE", request.URL.Path)

		t.Setenv("SUMUP_API_KEY", "fake-env-key")
		request = nil
		run(t, "--json", "merchants", "get")
		require.NotNil(t, request)
		assert.Equal(t, "Bearer fake-env-key", request.Header.Get("Authorization"))
		assert.Equal(t, "/v1/merchants/MDEFAULT", request.URL.Path)

		request = nil
		run(t, "--api-key", "fake-flag-key", "--json", "merchants", "get", "--merchant-code", "MCMD")
		require.NotNil(t, request)
		assert.Equal(t, "Bearer fake-flag-key", request.Header.Get("Authorization"))
		assert.Equal(t, "/v1/merchants/MCMD", request.URL.Path)
	})

	t.Run("clears the active profile when it is deleted", func(t *testing.T) {
		assert.Empty(t, run(t, "auth", "delete", "sandbox"))
		assert.JSONEq(t, `{"profile":"","credential_source":"none","credential_configured":false,"merchant_code":"MDEFAULT","merchant_source":"config"}`, run(t, "auth", "status"))
	})
}
