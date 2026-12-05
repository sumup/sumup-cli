package context_test

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	sumup "github.com/sumup/sumup-go"
	sumupclient "github.com/sumup/sumup-go/client"
	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/app"
	contextcmd "github.com/sumup/sumup-cli/internal/commands/context"
)

func TestNewCommand(t *testing.T) {
	t.Run("requires a code without a terminal before contacting the API", func(t *testing.T) {
		isolateContextConfig(t)
		cmd, _ := newContextCommand(t, nil)
		cmd.Metadata[app.ContextKey].(*app.Context).JSONOutput = false
		cmd.Reader = strings.NewReader("")
		require.ErrorContains(t, cmd.Run(t.Context(), []string{"context", "set"}), "provide --merchant-code")
	})

	t.Run("save and clear a merchant without calling the API", func(t *testing.T) {
		isolateContextConfig(t)
		cmd, _ := newContextCommand(t, nil)
		require.NoError(t, cmd.Run(t.Context(), []string{"context", "set", "--merchant-code", " M123 "}))

		cmd, output := newContextCommand(t, nil)
		require.NoError(t, cmd.Run(t.Context(), []string{"context", "get"}))
		assert.JSONEq(t, `{"merchant_code":"M123","source":"config","sandbox":null}`, output.String())

		cmd, _ = newContextCommand(t, nil)
		require.NoError(t, cmd.Run(t.Context(), []string{"context", "unset"}))

		cmd, output = newContextCommand(t, nil)
		require.NoError(t, cmd.Run(t.Context(), []string{"context", "get"}))
		assert.JSONEq(t, `{"merchant_code":"","source":"none","sandbox":null}`, output.String())
	})

	t.Run("select the flag before the environment and saved merchant", func(t *testing.T) {
		isolateContextConfig(t)
		t.Setenv("SUMUP_MERCHANT_CODE", "MENV")
		cmd, _ := newContextCommand(t, nil)
		require.NoError(t, cmd.Run(t.Context(), []string{"context", "set", "--merchant-code", "MSAVED"}))

		cmd, output := newContextCommand(t, nil)
		require.NoError(t, cmd.Run(t.Context(), []string{"context", "get"}))
		assert.JSONEq(t, `{"merchant_code":"MENV","source":"SUMUP_MERCHANT_CODE","sandbox":null}`, output.String())

		cmd, output = newContextCommand(t, nil)
		require.NoError(t, cmd.Run(t.Context(), []string{"context", "get", "--merchant-code", "MFLAG"}))
		assert.JSONEq(t, `{"merchant_code":"MFLAG","source":"--merchant-code","sandbox":null}`, output.String())

		cmd, _ = newContextCommand(t, nil)
		require.ErrorContains(t, cmd.Run(t.Context(), []string{"context", "set", "--merchant-code", " "}), "cannot be empty")

		require.NoError(t, os.Unsetenv("SUMUP_MERCHANT_CODE"))
		cmd, output = newContextCommand(t, nil)
		require.NoError(t, cmd.Run(t.Context(), []string{"context", "get"}))
		assert.JSONEq(t, `{"merchant_code":"MSAVED","source":"config","sandbox":null}`, output.String())
	})

	t.Run("report sandbox status from the API for the effective merchant", func(t *testing.T) {
		isolateContextConfig(t)
		cmd, output := newContextCommand(t, func(request *http.Request) (*http.Response, error) {
			assert.Equal(t, http.MethodGet, request.Method)
			assert.Equal(t, "/v1/merchants/MFLAG", request.URL.Path)
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"sandbox":false}`)),
			}, nil
		})

		require.NoError(t, cmd.Run(t.Context(), []string{"context", "get", "--merchant-code", "MFLAG", "--verify"}))
		assert.JSONEq(t, `{"merchant_code":"MFLAG","source":"--merchant-code","sandbox":false}`, output.String())
	})
}

func isolateContextConfig(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	t.Setenv("SUMUP_MERCHANT_CODE", "")
	require.NoError(t, os.Unsetenv("SUMUP_MERCHANT_CODE"))
}

func newContextCommand(t *testing.T, transport roundTripFunc) (*cli.Command, *bytes.Buffer) {
	t.Helper()
	var output bytes.Buffer
	appCtx := app.NewContext("test-key", "https://api.test", true, false, &output, io.Discard)
	if transport == nil {
		transport = func(*http.Request) (*http.Response, error) {
			t.Fatal("unexpected API request")
			return nil, nil
		}
	}
	appCtx.Client = sumup.NewClient(
		sumupclient.WithClient(&http.Client{Transport: transport}),
		sumupclient.WithBaseURL("https://api.test"),
	)
	cmd := contextcmd.NewCommand()
	cmd.Metadata = map[string]any{app.ContextKey: appCtx}
	return cmd, &output
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}
