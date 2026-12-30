package commands_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sumup/sumup-cli/internal/commands"
)

func TestEventsListen(t *testing.T) {
	t.Run("shows routine notices", func(t *testing.T) {
		testEventsListen(t, false)
	})
	t.Run("quiet keeps event output and warnings", func(t *testing.T) {
		testEventsListen(t, true)
	})
	for _, tc := range []struct {
		name    string
		status  int
		message string
	}{
		{"rejects an unauthorized credential", http.StatusUnauthorized, "HTTP 401"},
		{"rejects an invalid WebSocket handshake", http.StatusSwitchingProtocols, "invalid WebSocket handshake"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			isolateCommandConfig(t)
			useHTTPTransport(t, roundTripFunc(func(request *http.Request) (*http.Response, error) {
				assert.Empty(t, request.URL.RawQuery)
				return &http.Response{
					StatusCode: tc.status,
					Status:     http.StatusText(tc.status),
					Body:       io.NopCloser(strings.NewReader("")),
				}, nil
			}))

			var stdout, stderr bytes.Buffer
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			code := commands.Run(ctx, []string{
				"sumup", "--api-key", "test-key", "events", "listen", "--merchant-code", "M123ABCD",
			}, nil, &stdout, &stderr)
			require.NotZero(t, code)
			assert.Contains(t, stderr.String(), tc.message)
			assert.NotContains(t, stderr.String(), "Reconnecting")
			assert.Empty(t, stdout.String())
		})
	}
}

func testEventsListen(t *testing.T, quiet bool) {
	t.Helper()
	t.Setenv("SUMUP_API_KEY", "test-key")
	t.Setenv("SUMUP_MERCHANT_CODE", "M123ABCD")
	t.Setenv("SUMUP_CLI_EVENT_SECRET", "local-test-only")
	isolateCommandConfig(t)

	const event = `{"id": "event_123", "type": "members.created", "extra": {"available": true}}`
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	var connections atomic.Int32
	stream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))
		assert.Equal(t, "/v0.1/merchants/M123ABCD/events/stream", r.URL.Path)
		assert.Equal(t, "members.created,members.deleted", r.URL.Query().Get("types"))
		conn, err := websocket.Accept(w, r, nil)
		if !assert.NoError(t, err) {
			return
		}
		defer func() { _ = conn.CloseNow() }()
		attempt := connections.Add(1)
		streamCtx := conn.CloseRead(ctx)
		if !assert.NoError(t, conn.Write(streamCtx, websocket.MessageText, []byte(`{"version":1,"type":"ready"}`))) {
			return
		}
		frame := fmt.Sprintf(`{"version":1,"type":"event","event":%s}`, event)
		if !assert.NoError(t, conn.Write(streamCtx, websocket.MessageText, []byte(frame))) {
			return
		}
		if attempt == 1 {
			_ = conn.Close(websocket.StatusTryAgainLater, "try again later")
			return
		}
		_ = conn.Close(websocket.StatusPolicyViolation, "stream ended")
	}))
	t.Cleanup(stream.Close)

	testURL, err := url.Parse(stream.URL)
	require.NoError(t, err)
	useHTTPTransport(t, roundTripFunc(func(request *http.Request) (*http.Response, error) {
		assert.Equal(t, "https", request.URL.Scheme)
		assert.Equal(t, "socket.sumup.com", request.URL.Host)
		routed := request.Clone(request.Context())
		routed.URL.Scheme = testURL.Scheme
		routed.URL.Host = testURL.Host
		routed.Host = testURL.Host
		return http.DefaultTransport.RoundTrip(routed)
	}))

	var deliveries atomic.Int32
	handler := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/webhooks", r.URL.Path)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Empty(t, r.Header.Get("Authorization"))
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		assert.Equal(t, event, string(body))
		assert.NotEmpty(t, r.Header.Get("X-SumUp-Webhook-Signature"))
		if deliveries.Add(1) == 1 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(handler.Close)

	var stdout, stderr bytes.Buffer
	args := []string{
		"sumup", "events", "listen",
		"--events", "members.created,members.deleted", "--forward-to", handler.URL + "/webhooks",
	}
	if quiet {
		args = append(args, "--quiet")
	}
	code := commands.Run(ctx, args, nil, &stdout, &stderr)

	require.Equal(t, 1, code, stderr.String())
	assert.EqualValues(t, 2, connections.Load())
	assert.EqualValues(t, 2, deliveries.Load())
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	require.Len(t, lines, 2)
	for _, line := range lines {
		assert.JSONEq(t, event, line)
	}
	assert.Contains(t, stderr.String(), "handler returned HTTP 400")
	assert.Contains(t, stderr.String(), "Events may have been missed")
	assert.Contains(t, stderr.String(), "stream ended")
	if quiet {
		assert.NotContains(t, stderr.String(), "Listening for live events")
		assert.NotContains(t, stderr.String(), "Forwarded event")
	} else {
		assert.Contains(t, stderr.String(), "Listening for live events")
		assert.Contains(t, stderr.String(), "Forwarded event (HTTP 204)")
	}
}
