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
		currency string
		wantBody string
	}{
		{name: "major units", flags: []string{"--amount", "10.10"}, currency: "EUR", wantBody: `{"amount":1010}`},
		{name: "zero decimal currency", flags: []string{"--amount", "4251"}, currency: "COP", wantBody: `{"amount":4251}`},
		{name: "minor units", flags: []string{"--amount-minor", "1010"}, wantBody: `{"amount":1010}`},
		{name: "full refund", wantBody: `{}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			var methods []string
			transport := refundTransport(func(r *http.Request) (*http.Response, error) {
				methods = append(methods, r.Method)
				if r.Method == http.MethodGet {
					assert.Equal(t, "/v2.1/merchants/M123/transactions", r.URL.Path)
					assert.Equal(t, "txn", r.URL.Query().Get("id"))
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"currency":"` + test.currency + `"}`))}, nil
				}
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
			require.NoError(t, cmd.Run(t.Context(), append(args, "txn")))
			if test.currency != "" {
				assert.Equal(t, []string{http.MethodGet, http.MethodPost}, methods)
			} else {
				assert.Equal(t, []string{http.MethodPost}, methods)
			}
		})
	}
}

type refundTransport func(*http.Request) (*http.Response, error)

func (f refundTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}
