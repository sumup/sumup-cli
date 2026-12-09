package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJSONOutput(t *testing.T) {
	if os.Getenv("SUMUP_CLI_TEST_PROCESS") == "1" {
		os.Args = append([]string{"sumup"}, os.Args[3:]...)
		main()
		os.Exit(0)
	}

	t.Parallel()
	executable, err := os.Executable()
	require.NoError(t, err)

	for _, test := range []struct {
		name      string
		args      []string
		exitCode  int
		wantError string
	}{
		{
			name:      "invalid flag",
			args:      []string{"context", "get", "--unknown-flag"},
			exitCode:  1,
			wantError: "flag provided but not defined",
		},
		{
			name:      "required flag",
			args:      []string{"checkouts", "create"},
			exitCode:  1,
			wantError: "provide individual body flags or use --body",
		},
		{
			name:      "unknown command",
			args:      []string{"context", "unknown-command"},
			exitCode:  3,
			wantError: "No help topic",
		},
		{
			name:      "interactive selection",
			args:      []string{"context", "set"},
			exitCode:  1,
			wantError: "provide --merchant-code when using --json",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			stdout, stderr, exitCode := runJSONCommand(t, executable, test.args...)
			assert.Equal(t, test.exitCode, exitCode)
			assert.Empty(t, stdout)
			assert.Contains(t, stderr, test.wantError)
		})
	}

	t.Run("result is a single JSON value", func(t *testing.T) {
		t.Parallel()
		stdout, stderr, exitCode := runJSONCommand(t, executable, "version")
		require.Zero(t, exitCode, stderr)
		var result struct{ Version string }
		require.NoError(t, json.Unmarshal([]byte(stdout), &result))
		assert.NotEmpty(t, result.Version)
		assert.Empty(t, stderr)
	})

	t.Run("resultless success reports status on stderr", func(t *testing.T) {
		t.Parallel()
		stdout, stderr, exitCode := runJSONCommand(t, executable, "context", "set", "--merchant-code", "M123")
		require.Zero(t, exitCode, stderr)
		assert.Empty(t, stdout)
		assert.Contains(t, stderr, "Merchant context set to: M123")
	})

	t.Run("manpages writes files and reports the location on stderr", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		stdout, stderr, exitCode := runJSONCommand(t, executable, "manpages", "--output", dir)
		require.Zero(t, exitCode, stderr)
		assert.Empty(t, stdout)
		assert.Contains(t, stderr, "Wrote man pages to "+dir)
		assert.FileExists(t, filepath.Join(dir, "man1", "sumup.1.gz"))
	})

	t.Run("explicit help stays on stdout", func(t *testing.T) {
		t.Parallel()
		stdout, stderr, exitCode := runJSONCommand(t, executable, "context", "get", "--help")
		require.Zero(t, exitCode, stderr)
		assert.Contains(t, stdout, "Show the effective merchant")
		assert.Empty(t, stderr)
	})
}

func runJSONCommand(t *testing.T, executable string, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), executable, append([]string{"-test.run=^TestJSONOutput$", "--", "--json", "--base-url", "http://127.0.0.1:1"}, args...)...)
	configDir := t.TempDir()
	cmd.Env = append(cmd.Environ(), "SUMUP_CLI_TEST_PROCESS=1", "SUMUP_API_KEY=test-key", "XDG_CONFIG_HOME="+configDir, "APPDATA="+configDir)
	var out, diagnostics bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &diagnostics
	if err := cmd.Run(); err != nil {
		exitErr, ok := errors.AsType[*exec.ExitError](err)
		require.True(t, ok, "run CLI: %v", err)
		exitCode = exitErr.ExitCode()
	}
	return out.String(), diagnostics.String(), exitCode
}
