package transactions

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	sumup "github.com/sumup/sumup-go"
	sumupclient "github.com/sumup/sumup-go/client"

	"github.com/sumup/sumup-cli/internal/app"
)

func TestRefundAmount(t *testing.T) {
	for _, test := range []struct {
		name     string
		flags    []string
		wantBody string
	}{
		{name: "partial refund", flags: []string{"--amount", "0500"}, wantBody: `{"amount":500}`},
		{name: "full refund", wantBody: `{}`},
		{name: "rejects fractional amount", flags: []string{"--amount", "5.00"}},
		{name: "rejects zero", flags: []string{"--amount", "0"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var requests int
			transport := refundTransport(func(r *http.Request) (*http.Response, error) {
				requests++
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/v1.0/merchants/M123/payments/txn/refunds", r.URL.Path)
				body, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				assert.JSONEq(t, test.wantBody, string(body))
				return &http.Response{StatusCode: http.StatusCreated, Body: io.NopCloser(strings.NewReader(`{}`))}, nil
			})
			cmd := NewCommand()
			cmd.Metadata = map[string]any{app.ContextKey: &app.Context{
				Client:       sumup.NewClient(sumupclient.WithClient(&http.Client{Transport: transport})),
				StatusOutput: io.Discard,
			}}
			args := append([]string{"transactions", "refund", "--merchant-code", "M123"}, test.flags...)
			err := cmd.Run(t.Context(), append(args, "txn"))
			if test.wantBody == "" {
				require.Error(t, err)
				assert.Zero(t, requests)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, 1, requests)
		})
	}
}

type refundTransport func(*http.Request) (*http.Response, error)

func (f refundTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}
