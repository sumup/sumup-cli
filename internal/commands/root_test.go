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
	t.Run("reports command status to the injected error stream", func(t *testing.T) {
		isolateCommandConfig(t)
		var stdout, stderr bytes.Buffer
		input := strings.NewReader("")
		root := commands.NewRoot(input, &stdout, &stderr)

		require.NoError(t, root.Run(t.Context(), []string{"sumup", "context", "set", "--merchant-code", "MSAVED"}))
		assert.Same(t, input, root.Reader)
		assert.Empty(t, stdout.String())
		assert.Contains(t, stderr.String(), "MSAVED")
	})

	t.Run("quiet suppresses acknowledgements and preserves results", func(t *testing.T) {
		isolateCommandConfig(t)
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
		isolateCommandConfig(t)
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
	t.Run("installs completion scripts when requested", func(t *testing.T) {
		for _, tc := range []struct {
			shell   string
			folder  string
			marker  string
			message string
		}{
			{shell: "zsh", folder: "sumup", marker: "#compdef sumup", message: "after compinit"},
			{shell: "fish", folder: "fish", marker: "function __sumup_perform_completion", message: "Fish loads it automatically"},
		} {
			t.Run(tc.shell, func(t *testing.T) {
				dir := filepath.Join(isolateCommandConfig(t), "shell config")
				t.Setenv("XDG_CONFIG_HOME", dir)
				t.Setenv("APPDATA", dir)
				path := filepath.Join(dir, tc.folder, "completions", "sumup."+tc.shell)
				var stdout, stderr bytes.Buffer
				run := func(args ...string) string {
					stdout.Reset()
					stderr.Reset()
					require.Zero(t, commands.Run(t.Context(), append([]string{"sumup", "completion", tc.shell}, args...), nil, &stdout, &stderr), stderr.String())
					assert.Empty(t, stderr.String())
					return stdout.String()
				}

				script := run()
				require.Contains(t, script, tc.marker)
				assert.NoFileExists(t, path)

				for range 2 {
					instructions := run("--install")
					assert.Contains(t, instructions, path)
					assert.Contains(t, instructions, tc.message)
					installed, err := os.ReadFile(path)
					require.NoError(t, err)
					assert.Equal(t, script, string(installed))
				}
			})
		}
	})

	t.Run("shows a quick start and keeps detailed help available", func(t *testing.T) {
		isolateCommandConfig(t)
		var stdout, stderr bytes.Buffer
		run := func(args ...string) string {
			stdout.Reset()
			stderr.Reset()
			require.Zero(t, commands.Run(t.Context(), append([]string{"sumup"}, args...), nil, &stdout, &stderr), stderr.String())
			assert.Empty(t, stderr.String())
			return stdout.String()
		}
		quickStart := run()
		assert.Contains(t, quickStart, "sumup auth status")
		assert.Contains(t, quickStart, "https://developer.sumup.com/")
		assert.NotContains(t, quickStart, "GLOBAL OPTIONS:")

		index := run("--help")
		assert.Contains(t, index, "API resources:")
		assert.Contains(t, index, "Webhooks:")
		assert.Contains(t, index, "GLOBAL OPTIONS:")

		operation := run("checkouts", "create", "--help")
		assert.Contains(t, operation, "POST /v0.1/checkouts")
		assert.Contains(t, operation, "EXAMPLE (BASH):\n   sumup checkouts create")
		assert.Contains(t, operation, "     --dry-run\n\nOPTIONS:")
	})

	t.Run("keeps local commands available despite a malformed merchant config", func(t *testing.T) {
		dir := isolateCommandConfig(t)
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
		isolateCommandConfig(t)
		var stdout, stderr bytes.Buffer
		run := func(args ...string) int {
			stdout.Reset()
			stderr.Reset()
			return commands.Run(t.Context(), append([]string{"sumup", "--json"}, args...), strings.NewReader(""), &stdout, &stderr)
		}
		require.Equal(t, 1, run("context", "get", "--unknown"))
		assert.Empty(t, stdout.String())
		assert.Equal(t, 1, strings.Count(stderr.String(), "flag provided but not defined"))
		assert.Contains(t, stderr.String(), "Run 'sumup context get --help' for usage")
		assert.NotContains(t, stderr.String(), "Did you mean")
		assert.NotContains(t, stderr.String(), "GLOBAL OPTIONS:")

		require.Equal(t, 1, run("checkouts", "create", "--curreny", "EUR"))
		assert.Empty(t, stdout.String())
		assert.Contains(t, stderr.String(), "Did you mean --currency?")
		assert.Contains(t, stderr.String(), "Run 'sumup checkouts create --help' for usage")

		require.Equal(t, 3, run("membres"))
		assert.Empty(t, stdout.String())
		assert.Contains(t, stderr.String(), `No help topic for 'membres'. Did you mean "members"?`)

		require.Equal(t, 3, run("members", "lsit"))
		assert.Empty(t, stdout.String())
		assert.Contains(t, stderr.String(), `No help topic for 'lsit'. Did you mean "list"?`)
	})
}

func isolateCommandConfig(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	return dir
}

func useHTTPTransport(t *testing.T, transport http.RoundTripper) {
	t.Helper()
	original := http.DefaultClient
	client := *original
	client.Transport = transport
	http.DefaultClient = &client
	t.Cleanup(func() { http.DefaultClient = original })
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}
