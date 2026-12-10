package commands_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sumup/sumup-cli/internal/commands"
)

func TestDocsSearch(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	t.Setenv("APPDATA", configDir)

	for _, tc := range []struct {
		name       string
		apiKey     string
		status     int
		body       string
		wantOutput string
		wantError  string
	}{
		{
			name:       "keeps service order and the CLI result shape without sending a configured credential",
			apiKey:     "test-key",
			status:     http.StatusOK,
			body:       `{"results":[{"title":"Testing","url":"https://developer.sumup.com/testing/","excerpt":"Use a sandbox merchant."},{"title":"Checkouts","url":"https://developer.sumup.com/checkouts/","excerpt":"Create a checkout."}]}`,
			wantOutput: `[{"title":"Testing","url":"https://developer.sumup.com/testing/","description":"Use a sandbox merchant."},{"title":"Checkouts","url":"https://developer.sumup.com/checkouts/","description":"Create a checkout."}]`,
		},
		{
			name:       "returns an empty array without a credential",
			status:     http.StatusOK,
			body:       `{"results":[]}`,
			wantOutput: `[]`,
		},
		{
			name:      "reports an unavailable search service",
			status:    http.StatusServiceUnavailable,
			body:      `{"title":"Service Unavailable"}`,
			wantError: "HTTP 503",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/prefix/v0.1/docs/search", req.URL.Path)
				assert.Equal(t, "Can I test € & card payments?", req.URL.Query().Get("q"))
				assert.Equal(t, "2", req.URL.Query().Get("limit"))
				assert.Empty(t, req.Header.Get("Authorization"))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, err := io.WriteString(w, tc.body)
				assert.NoError(t, err)
			}))
			t.Cleanup(server.Close)

			var out, diagnostics bytes.Buffer
			args := []string{"sumup", "--base-url", server.URL + "/prefix", "--api-key=" + tc.apiKey,
				"docs", "search", "--limit", "2", "Can I test", "€ & card payments?"}
			code := commands.Run(t.Context(), args, strings.NewReader(""), &out, &diagnostics)
			if tc.wantError != "" {
				require.NotZero(t, code)
				assert.Empty(t, out.String())
				assert.Contains(t, diagnostics.String(), tc.wantError)
				return
			}

			require.Zero(t, code, diagnostics.String())
			assert.JSONEq(t, tc.wantOutput, out.String())
			assert.Empty(t, diagnostics.String())
		})
	}
}
