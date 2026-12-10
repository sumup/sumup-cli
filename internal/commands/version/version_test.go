package version_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sumup/sumup-cli/internal/app"
	"github.com/sumup/sumup-cli/internal/buildinfo"
	versioncmd "github.com/sumup/sumup-cli/internal/commands/version"
)

func TestNewCommand(t *testing.T) {
	originalVersion, originalCommit, originalDate := buildinfo.Version, buildinfo.Commit, buildinfo.Date
	t.Cleanup(func() {
		buildinfo.Version, buildinfo.Commit, buildinfo.Date = originalVersion, originalCommit, originalDate
	})
	buildinfo.Version, buildinfo.Commit, buildinfo.Date = "1.2.3", "abcdef123456", "2026-03-27T00:00:00Z"

	run := func(t *testing.T, jsonOutput bool) string {
		t.Helper()
		var out bytes.Buffer
		cmd := versioncmd.NewCommand()
		cmd.Metadata = map[string]any{
			app.ContextKey: &app.Context{Output: &out, JSONOutput: jsonOutput},
		}
		require.NoError(t, cmd.Run(t.Context(), []string{"version"}))
		return out.String()
	}

	t.Run("writes the build details as text", func(t *testing.T) {
		assert.Equal(t, "Version: 1.2.3\nCommit: abcdef123456\nDate: 2026-03-27T00:00:00Z\n", run(t, false))
	})

	t.Run("writes the build details as JSON", func(t *testing.T) {
		var details buildinfo.Details
		require.NoError(t, json.Unmarshal([]byte(run(t, true)), &details))
		assert.Equal(t, "1.2.3", details.Version)
		assert.Equal(t, "abcdef123456", details.Commit)
		assert.Equal(t, "2026-03-27T00:00:00Z", details.Date)
	})
}
