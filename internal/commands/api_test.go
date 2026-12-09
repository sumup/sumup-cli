package commands_test

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sumup/sumup-cli/internal/commands"
)

func TestGeneratedCommands(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	t.Setenv("SUMUP_MERCHANT_CODE", "MTEST")
	t.Setenv("SUMUP_API_KEY", "fake-test-key")

	run := func(input string, args ...string) (int, string, string) {
		var out, diagnostics bytes.Buffer
		args = append([]string{"sumup", "--base-url", "https://api.test/prefix"}, args...)
		code := commands.Run(t.Context(), args, strings.NewReader(input), &out, &diagnostics)
		return code, out.String(), diagnostics.String()
	}
	transport := func(t *testing.T, handler roundTripFunc) {
		t.Helper()
		previous := http.DefaultClient
		http.DefaultClient = &http.Client{Transport: handler}
		t.Cleanup(func() { http.DefaultClient = previous })
	}
	respond := func(status int, contentType, body string) *http.Response {
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": {contentType}},
			Body:       io.NopCloser(strings.NewReader(body)),
		}
	}

	t.Run("maps path query and headers from the spec", func(t *testing.T) {
		transport(t, func(req *http.Request) (*http.Response, error) {
			switch {
			case strings.HasSuffix(req.URL.Path, "/transactions/history"):
				assert.Equal(t, []string{"a,b", "c"}, req.URL.Query()["users[]"])
				assert.Equal(t, "25", req.URL.Query().Get("limit"))
			case strings.Contains(req.URL.Path, "/readers/"):
				assert.Equal(t, "/prefix/v0.1/merchants/MTEST/readers/body%2Fslash", req.URL.EscapedPath())
				assert.Equal(t, "Wed, 09 Dec 2026 10:00:00 GMT", req.Header.Get("If-Modified-Since"))
			default:
				t.Errorf("unexpected API path %s", req.URL.Path)
			}
			assert.Equal(t, "Bearer fake-test-key", req.Header.Get("Authorization"))
			return respond(http.StatusOK, "application/json", `{"amount":19.99,"new_field":true}`), nil
		})

		code, out, errOut := run("", "transactions", "list", "--users", "a,b", "--users", "c", "--limit", "25")
		require.Zero(t, code, errOut)
		assert.JSONEq(t, `{"amount":19.99,"new_field":true}`, out)
		assert.Empty(t, errOut)
		code, _, errOut = run("", "readers", "get", "body/slash", "--if-modified-since", "Wed, 09 Dec 2026 10:00:00 GMT")
		require.Zero(t, code, errOut)
	})

	t.Run("maps simple flags to JSON body fields", func(t *testing.T) {
		transport(t, func(req *http.Request) (*http.Response, error) {
			data, err := io.ReadAll(req.Body)
			assert.NoError(t, err)
			assert.Equal(t, "application/json", req.Header.Get("Content-Type"))
			switch {
			case strings.HasSuffix(req.URL.Path, "/checkouts"):
				assert.Equal(t, `{"amount":19.990,"checkout_reference":"order-123","currency":"EUR","merchant_code":"MTEST"}`, string(data))
			case strings.HasSuffix(req.URL.Path, "/members"):
				assert.JSONEq(t, `{"email":"user@example.test","is_managed_user":false,"roles":["role1","role2"]}`, string(data))
			default:
				t.Errorf("unexpected API path %s", req.URL.Path)
			}
			return respond(http.StatusOK, "application/json", "{}"), nil
		})

		code, _, errOut := run("", "checkouts", "create", "--checkout-reference", "order-123", "--currency", "EUR", "--amount", "19.990")
		require.Zero(t, code, errOut)
		code, _, errOut = run("", "members", "create", "--email", "user@example.test", "--is-managed-user=false", "--roles", "role1", "--roles", "role2")
		require.Zero(t, code, errOut)
	})

	t.Run("rejects incomplete or mixed body input before sending", func(t *testing.T) {
		transport(t, func(*http.Request) (*http.Response, error) {
			t.Error("invalid input reached the transport")
			return respond(http.StatusBadRequest, "application/json", "{}"), nil
		})
		code, _, errOut := run("", "checkouts", "create", "--checkout-reference", "order-123")
		assert.NotZero(t, code)
		assert.Contains(t, errOut, "provide --amount or use --body")

		code, _, errOut = run("", "checkouts", "create", "--body", "{}", "--amount", "10")
		assert.NotZero(t, code)
		assert.Contains(t, errOut, "cannot combine --body with --amount")

		code, _, errOut = run("", "readers", "checkout", "reader_42")
		assert.NotZero(t, code)
		assert.Contains(t, errOut, `Required flag "body" not set`)
	})

	t.Run("reads JSON from stdin and confirms destructive operations", func(t *testing.T) {
		calls := 0
		transport(t, func(req *http.Request) (*http.Response, error) {
			calls++
			assert.Equal(t, http.MethodPost, req.Method)
			assert.Equal(t, "/prefix/v1.0/merchants/MTEST/payments/ABC/refunds", req.URL.Path)
			assert.Equal(t, "application/json", req.Header.Get("Content-Type"))
			data, err := io.ReadAll(req.Body)
			assert.NoError(t, err)
			assert.Equal(t, `{"amount":123}`, string(data))
			return respond(http.StatusNoContent, "", ""), nil
		})
		code, out, errOut := run(`{"amount":123}`, "transactions", "refund", "ABC", "--body", "@-")
		assert.NotZero(t, code)
		assert.Empty(t, out)
		assert.Contains(t, errOut, "--force")
		require.Zero(t, calls)

		code, out, errOut = run(`{"amount":123}`, "transactions", "refund", "ABC", "--body", "@-", "--force")
		require.Zero(t, code, errOut)
		assert.Empty(t, out)
		assert.Equal(t, 1, calls)
	})

	t.Run("previews without credentials and redacts sensitive input", func(t *testing.T) {
		t.Setenv("SUMUP_API_KEY", "")
		transport(t, func(*http.Request) (*http.Response, error) {
			t.Error("dry run reached the network")
			return respond(http.StatusBadRequest, "", ""), nil
		})
		code, out, errOut := run(`{"pairing_code":"demo-code"}`, "readers", "add", "--body", "@-", "--dry-run")
		require.Zero(t, code, errOut)
		assert.JSONEq(t, `{"method":"POST","url":"https://api.test/prefix/v0.1/merchants/MTEST/readers","body":"<redacted>"}`, out)

		code, out, errOut = run("", "customers", "payment-instruments", "deactivate", "C123", "demo-token", "--dry-run")
		require.Zero(t, code, errOut)
		assert.NotContains(t, out, "demo-token")
		assert.Contains(t, out, "%3Credacted%3E")
		code, out, errOut = run("", "transactions", "list", "--users", "buyer@example.test", "--dry-run")
		require.Zero(t, code, errOut)
		assert.NotContains(t, out, "buyer")
		assert.Contains(t, out, "users%5B%5D=%3Credacted%3E")
	})

	t.Run("reports API problem summaries on stderr", func(t *testing.T) {
		transport(t, func(*http.Request) (*http.Response, error) {
			return respond(http.StatusBadRequest, "application/problem+json", `{"title":"Invalid amount","detail":"private input","error_code":"validation","param":"amount"}`), nil
		})
		code, out, errOut := run("", "checkouts", "create", "--body", "{}")
		assert.NotZero(t, code)
		assert.Empty(t, out)
		assert.Contains(t, errOut, "HTTP 400 Bad Request: Invalid amount, validation, amount")
		assert.NotContains(t, errOut, "private input")
	})

	t.Run("writes declared plain text responses to stdout", func(t *testing.T) {
		transport(t, func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, "csv", req.URL.Query().Get("format"))
			return respond(http.StatusOK, "text/plain; charset=utf-8", "payout,date\n"), nil
		})
		code, out, errOut := run("", "payouts", "list", "--start-date", "2026-11-01", "--end-date", "2026-11-30", "--format", "csv")
		require.Zero(t, code, errOut)
		assert.Equal(t, "payout,date\n", out)
	})
}
