package display_test

import (
	"bytes"
	"errors"
	"io"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sumup/sumup-cli/internal/display"
	"github.com/sumup/sumup-cli/internal/display/attribute"
)

func TestPrintJSON(t *testing.T) {
	t.Run("renders pretty json", func(t *testing.T) {
		var out bytes.Buffer

		err := display.PrintJSON(&out, map[string]string{"status": "ok"})

		require.NoError(t, err)
		assert.Equal(t, normalizeOutput("{\n  \"status\": \"ok\"\n}\n"), normalizeOutput(out.String()))
	})
}

func TestDataList(t *testing.T) {
	t.Run("renders key value rows without ANSI in a buffer", func(t *testing.T) {
		var out bytes.Buffer

		err := display.DataList(&out, []attribute.KeyValue{
			attribute.ID("rdr_123"),
			attribute.Attribute("Status", attribute.ValueOf("ok")),
		})

		require.NoError(t, err)
		assert.Equal(t, "ID: rdr_123\nStatus: ok\n", out.String())
	})
}

func TestDetailsBuilder(t *testing.T) {
	t.Run("collects and renders details", func(t *testing.T) {
		var out bytes.Buffer
		empty := ""

		builder := display.NewDetailsBuilder().
			AddID("123").
			Add("Status", attribute.ValueOf("ok")).
			AddOptionalString("Reference", &empty).
			AddWhen(true, attribute.Attribute("Mode", attribute.ValueOf("live")))

		require.NoError(t, builder.Render(&out))
		assert.Equal(t, normalizeOutput("ID: 123\nStatus: ok\nReference: -\nMode: live\n"), normalizeOutput(out.String()))
	})

	t.Run("returns a copy of pairs", func(t *testing.T) {
		builder := display.NewDetailsBuilder().Add("Status", attribute.ValueOf("ok"))

		pairs := builder.Pairs()
		pairs[0] = attribute.Attribute("Status", attribute.ValueOf("changed"))

		rendered := builder.Pairs()
		require.Len(t, rendered, 1)
		assert.Equal(t, "ok", rendered[0].Value.Text)
	})
}

func TestRenderMutation(t *testing.T) {
	t.Run("renders json output when requested", func(t *testing.T) {
		var out bytes.Buffer
		var status bytes.Buffer

		err := display.RenderMutation(&out, &status, true, display.MutationResult{
			JSONValue:      map[string]string{"status": "ok"},
			SuccessMessage: "Created",
			Details: []attribute.KeyValue{
				attribute.Attribute("Status", attribute.ValueOf("ok")),
			},
		})

		require.NoError(t, err)
		assert.Equal(t, normalizeOutput("{\n  \"status\": \"ok\"\n}\n"), normalizeOutput(out.String()))
		assert.Empty(t, status.String())
	})

	t.Run("renders success message and details in human mode", func(t *testing.T) {
		var out bytes.Buffer
		var status bytes.Buffer

		err := display.RenderMutation(&out, &status, false, display.MutationResult{
			SuccessMessage: "Created",
			Details: []attribute.KeyValue{
				attribute.Attribute("Status", attribute.ValueOf("ok")),
			},
		})

		require.NoError(t, err)
		assert.Contains(t, normalizeOutput(status.String()), "Created")
		assert.Equal(t, normalizeOutput("Status: ok\n"), normalizeOutput(out.String()))
	})

	t.Run("prefers custom human renderer when provided", func(t *testing.T) {
		var out bytes.Buffer
		var status bytes.Buffer

		err := display.RenderMutation(&out, &status, false, display.MutationResult{
			SuccessMessage: "Updated",
			Details: []attribute.KeyValue{
				attribute.Attribute("Status", attribute.ValueOf("stale")),
			},
			RenderHuman: func(w io.Writer) error {
				_, writeErr := w.Write([]byte("custom\n"))
				return writeErr
			},
		})

		require.NoError(t, err)
		assert.Contains(t, normalizeOutput(status.String()), "Updated")
		assert.Equal(t, "custom\n", out.String())
	})

	t.Run("returns status writer errors", func(t *testing.T) {
		out := &bytes.Buffer{}
		status := failWriter{}

		err := display.RenderMutation(out, status, false, display.MutationResult{
			SuccessMessage: "Created",
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, errWriteFailed)
	})
}

func TestRenderTable(t *testing.T) {
	t.Run("renders title and row content", func(t *testing.T) {
		var out bytes.Buffer

		err := display.RenderTable(&out, "Items", []string{"ID"}, [][]attribute.Value{
			{attribute.ValueOf("123")},
		})

		require.NoError(t, err)
		assert.Equal(t, normalizeOutput("Items\nID\n123"), normalizeOutput(out.String()))
	})
}

func TestRenderTableWithOptionsSupportsEmptyTextWithoutTitle(t *testing.T) {
	t.Run("renders custom empty text without a title", func(t *testing.T) {
		var out bytes.Buffer

		err := display.RenderTableWithOptions(&out, []string{"ID"}, nil, display.TableOptions{
			EmptyText: "Nothing here",
		})

		require.NoError(t, err)
		assert.Equal(t, "Nothing here", strings.TrimSpace(out.String()))
	})
}

func TestRenderTableWithOptions(t *testing.T) {
	t.Run("renders identifier columns without ANSI in a buffer", func(t *testing.T) {
		var out bytes.Buffer

		err := display.RenderTableWithOptions(&out, []string{"Token"}, [][]attribute.Value{
			{attribute.ValueOf("tok_123")},
		}, display.TableOptions{
			Title:             "Tokens",
			IdentifierColumns: []int{0},
		})

		require.NoError(t, err)
		assert.NotContains(t, out.String(), "\x1b")
		assert.Equal(t, normalizeOutput("Tokens\nToken\ntok_123"), normalizeOutput(out.String()))
	})
}

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

var errWriteFailed = errors.New("write failed")

type failWriter struct{}

func (failWriter) Write(_ []byte) (int, error) {
	return 0, errWriteFailed
}

func normalizeOutput(value string) string {
	value = ansiPattern.ReplaceAllString(value, "")
	lines := strings.Split(strings.ReplaceAll(value, "\r\n", "\n"), "\n")
	normalized := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		normalized = append(normalized, line)
	}
	return strings.Join(normalized, "\n")
}

func TestRenderSections(t *testing.T) {
	t.Run("renders section titles and lines", func(t *testing.T) {
		var out bytes.Buffer

		err := display.RenderSections(&out, []display.Section{
			{
				Title: "Transaction",
				Pairs: []attribute.KeyValue{
					attribute.Attribute("Status", attribute.ValueOf("ok")),
				},
			},
			{
				Title: "Events",
				Lines: []string{"- created"},
			},
		})

		require.NoError(t, err)
		rendered := out.String()
		assert.Contains(t, rendered, "Transaction")
		assert.Contains(t, rendered, "Events")
		assert.Contains(t, rendered, "- created")
	})
}
