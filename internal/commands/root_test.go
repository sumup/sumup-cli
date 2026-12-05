package commands_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	sumup "github.com/sumup/sumup-go"
	sumupclient "github.com/sumup/sumup-go/client"
	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/app"
	"github.com/sumup/sumup-cli/internal/commands"
	"github.com/sumup/sumup-cli/internal/config"
)

func TestNewRoot(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)

	t.Run("discovers commands from the running tree", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		root := commands.NewRoot(strings.NewReader(""), &stdout, &stderr)

		require.NoError(t, root.Run(t.Context(), []string{"sumup", "--json", "api", "list", "readers settings get"}))
		assert.Contains(t, stdout.String(), `"command": "sumup readers settings get"`)
		assert.NotContains(t, stdout.String(), `"command": "sumup checkouts get"`)
		assert.Empty(t, stderr.String())

		stdout.Reset()
		root = commands.NewRoot(strings.NewReader(""), &stdout, &stderr)
		require.NoError(t, root.Run(t.Context(), []string{"sumup", "api", "describe", "GetCheckout"}))
		assert.Contains(t, stdout.String(), "GET /v0.1/checkouts/{checkout_id}")
		assert.Contains(t, stdout.String(), "sumup checkouts get --help")
		assert.Contains(t, stdout.String(), "checkout_id (path, string, required)")
		assert.Empty(t, stderr.String())
	})

	t.Run("reports command status to the injected error stream", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		input := strings.NewReader("")
		root := commands.NewRoot(input, &stdout, &stderr)

		require.NoError(t, root.Run(t.Context(), []string{"sumup", "context", "set", "--merchant-code", "MSAVED"}))
		assert.Same(t, input, root.Reader)
		assert.Empty(t, stdout.String())
		assert.Contains(t, stderr.String(), "MSAVED")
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
				before := root.Before
				root.Before = func(ctx context.Context, cmd *cli.Command) (context.Context, error) {
					ctx, err := before(ctx, cmd)
					if err != nil {
						return ctx, err
					}
					appCtx, err := app.GetAppContext(cmd)
					if err != nil {
						return ctx, err
					}
					appCtx.Client = sumup.NewClient(
						sumupclient.WithBaseURL("https://api.test"),
						sumupclient.WithClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
							assert.Equal(t, "/v1/merchants/"+scenario.code, request.URL.Path)
							return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("{}"))}, nil
						})}),
					)
					return ctx, nil
				}
				resourceArgs := append([]string{"sumup", "--json", "merchants", "get"}, scenario.flags...)
				require.NoError(t, root.Run(t.Context(), resourceArgs))
				assert.NotEmpty(t, stdout.String())
				assert.Empty(t, stderr.String())
			})
		}
	})
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}
