package commands_test

import (
	"bytes"
	"fmt"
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

func TestNewRoot(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)

	t.Run("reports command status to the injected error stream", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		input := strings.NewReader("")
		root := commands.NewRoot(input, &stdout, &stderr)

		require.NoError(t, root.Run(t.Context(), []string{"sumup", "context", "set", "--merchant-code", "MSAVED"}))
		assert.Same(t, input, root.Reader)
		assert.Empty(t, stdout.String())
		assert.Contains(t, stderr.String(), "MSAVED")
	})

	t.Run("quiet suppresses acknowledgements and preserves results", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		root := commands.NewRoot(strings.NewReader(""), &stdout, &stderr)

		require.NoError(t, root.Run(t.Context(), []string{"sumup", "--quiet", "context", "set", "--merchant-code", "MQUIET"}))
		assert.Empty(t, stdout.String())
		assert.Empty(t, stderr.String())
		saved, err := config.GetCurrentMerchantCode()
		require.NoError(t, err)
		assert.Equal(t, "MQUIET", saved)

		root = commands.NewRoot(strings.NewReader(""), &stdout, &stderr)
		require.NoError(t, root.Run(t.Context(), []string{"sumup", "context", "get", "--quiet", "--merchant-code", "MQUIET"}))
		assert.Contains(t, stderr.String(), "Current merchant context: MQUIET")
	})

	t.Run("uses the same merchant for context and resource commands", func(t *testing.T) {
		t.Setenv("SUMUP_MERCHANT_CODE", " MENV ")
		require.NoError(t, config.SetCurrentMerchantCode("MSAVED"))
		for _, scenario := range []struct {
			name   string
			flags  []string
			code   string
			source string
		}{
			{name: "environment override", code: "MENV", source: "SUMUP_MERCHANT_CODE"},
			{name: "explicit override", flags: []string{"--merchant-code", " MFLAG "}, code: "MFLAG", source: "--merchant-code"},
		} {
			t.Run(scenario.name, func(t *testing.T) {
				var stdout, stderr bytes.Buffer
				root := commands.NewRoot(strings.NewReader(""), &stdout, &stderr)
				getArgs := append([]string{"sumup", "--json", "context", "get"}, scenario.flags...)
				require.NoError(t, root.Run(t.Context(), getArgs))
				assert.JSONEq(t, fmt.Sprintf(`{"merchant_code":%q,"source":%q,"sandbox":null}`, scenario.code, scenario.source), stdout.String())

				stdout.Reset()
				root = commands.NewRoot(strings.NewReader(""), &stdout, &stderr)
				resourceArgs := append([]string{"sumup", "merchants", "get", "--dry-run"}, scenario.flags...)
				require.NoError(t, root.Run(t.Context(), resourceArgs))
				assert.Contains(t, stdout.String(), "/v1/merchants/"+scenario.code)
				assert.Empty(t, stderr.String())
			})
		}
	})
}

func TestRun(t *testing.T) {
	t.Run("keeps local commands available despite a malformed merchant config", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", dir)
		t.Setenv("APPDATA", dir)
		t.Setenv("SUMUP_MERCHANT_CODE", "")
		require.NoError(t, os.Unsetenv("SUMUP_MERCHANT_CODE"))
		require.NoError(t, os.Mkdir(filepath.Join(dir, "sumup"), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "sumup", "sumup.json"), []byte("{broken"), 0o600))

		var stdout, stderr bytes.Buffer
		run := func(args ...string) int {
			stdout.Reset()
			stderr.Reset()
			return commands.Run(t.Context(), append([]string{"sumup", "--json"}, args...), strings.NewReader(""), &stdout, &stderr)
		}

		require.Zero(t, run("version"), stderr.String())
		assert.Contains(t, stdout.String(), `"version"`)
		require.Equal(t, 1, run("context", "get"))
		assert.Empty(t, stdout.String())
		assert.Contains(t, stderr.String(), "failed to load merchant context")
		require.Zero(t, run("context", "get", "--merchant-code", "M123"), stderr.String())
		assert.JSONEq(t, `{"merchant_code":"M123","source":"--merchant-code","sandbox":null}`, stdout.String())
	})

	t.Run("routes usage errors and framework exit codes through injected streams", func(t *testing.T) {
		t.Parallel()
		var stdout, stderr bytes.Buffer
		run := func(args ...string) int {
			stdout.Reset()
			stderr.Reset()
			return commands.Run(t.Context(), append([]string{"sumup", "--json"}, args...), strings.NewReader(""), &stdout, &stderr)
		}
		require.Equal(t, 1, run("context", "get", "--unknown"))
		assert.Empty(t, stdout.String())
		assert.Equal(t, 1, strings.Count(stderr.String(), "flag provided but not defined"))
		assert.Contains(t, stderr.String(), "Show the effective merchant")

		require.Equal(t, 3, run("membres"))
		assert.Empty(t, stdout.String())
		assert.Contains(t, stderr.String(), "No help topic for 'membres'. members")

		require.Equal(t, 3, run("members", "lsit"))
		assert.Empty(t, stdout.String())
		assert.Contains(t, stderr.String(), "No help topic for 'lsit'. list")
	})
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}
