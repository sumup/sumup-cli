package events

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"time"

	"github.com/coder/websocket"
	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/app"
	"github.com/sumup/sumup-cli/internal/display"
	"github.com/sumup/sumup-cli/internal/display/message"
)

const socketBaseURL = "wss://socket.sumup.com"

// NewCommand returns the live events command group.
func NewCommand() *cli.Command {
	return &cli.Command{
		Name:     "events",
		Aliases:  []string{"webhooks"},
		Usage:    "Discover and listen to webhook events.",
		Commands: []*cli.Command{newTypesCommand(), newListenCommand()},
	}
}

func newListenCommand() *cli.Command {
	return &cli.Command{
		Name:        "listen",
		Usage:       "Stream merchant events as newline-delimited JSON and optionally forward them",
		Description: "Listen until interrupted. Events are only available while connected. Forwarded POST requests contain the event JSON and are unsigned.",
		Flags: []cli.Flag{
			app.MerchantFlag("Merchant whose events to listen to."),
			&cli.StringFlag{Name: "events", Usage: "Comma-separated event types. Defaults to all types."},
			&cli.StringFlag{Name: "forward-to", Usage: "HTTP or HTTPS URL to POST each event to."},
		},
		Action: listen,
	}
}

func listen(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() != 0 {
		return errors.New("events listen takes no positional arguments")
	}
	merchant, err := app.GetMerchantCode(cmd, "merchant-code")
	if err != nil {
		return err
	}
	appCtx, err := app.GetAppContext(cmd)
	if err != nil {
		return err
	}
	apiKey := appCtx.APIKey()
	if apiKey == "" {
		return errors.New("set SUMUP_API_KEY or configure an auth profile with a SumUp bearer credential")
	}

	stream := socketBaseURL + "/v0.1/merchants/" + url.PathEscape(merchant) + "/events/stream"
	if types := cmd.String("events"); types != "" {
		stream += "?" + url.Values{"types": {types}}.Encode()
	}

	var forward *url.URL
	if target := cmd.String("forward-to"); target != "" {
		forward, err = forwardURL(target)
		if err != nil {
			return fmt.Errorf("invalid --forward-to: %w", err)
		}
	}

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()
	listener := eventListener{
		output:     appCtx.Output,
		status:     appCtx.StatusOutput,
		notices:    app.NoticeWriter(cmd),
		forward:    forward,
		httpClient: &http.Client{Timeout: 3 * time.Second, CheckRedirect: refuseRedirect},
	}
	dialClient := *http.DefaultClient
	dialClient.Timeout = 10 * time.Second
	dialClient.CheckRedirect = refuseRedirect
	dialOptions := &websocket.DialOptions{
		HTTPClient: &dialClient,
		HTTPHeader: http.Header{"Authorization": {"Bearer " + apiKey}},
	}
	delay := time.Second
	for ctx.Err() == nil {
		started := time.Now()
		retry, err := listener.stream(ctx, stream, dialOptions)
		if ctx.Err() != nil {
			return nil
		}
		if !retry {
			return err
		}
		if time.Since(started) >= 30*time.Second {
			delay = time.Second
		}
		_ = message.Warn(listener.status, "%v. Reconnecting in %s. Events may have been missed.", err, delay)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
			delay = min(2*delay, 15*time.Second)
		}
	}
	return nil
}

func forwardURL(value string) (*url.URL, error) {
	u, err := url.Parse(value)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" ||
		(u.Scheme != "http" && u.Scheme != "https") {
		return nil, errors.New("expected an absolute HTTP or HTTPS URL without credentials or a fragment")
	}
	return u, nil
}

func refuseRedirect(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

type eventListener struct {
	output     io.Writer
	status     io.Writer
	notices    io.Writer
	forward    *url.URL
	httpClient *http.Client
}

type streamFrame struct {
	Version int             `json:"version"`
	Type    string          `json:"type"`
	Event   json.RawMessage `json:"event"`
}

// stream reports whether a new connection can recover from the error.
func (l *eventListener) stream(ctx context.Context, endpoint string, options *websocket.DialOptions) (bool, error) {
	conn, response, err := websocket.Dial(ctx, endpoint, options)
	if err != nil {
		if response == nil {
			return true, fmt.Errorf("connect to event stream: %w", err)
		}
		if !errors.Is(err, websocket.ErrBadStatus) {
			return false, errors.New("invalid WebSocket handshake from event stream")
		}
		code := response.StatusCode
		switch code {
		case http.StatusUnauthorized:
			return false, errors.New("event stream returned HTTP 401: use a valid SumUp bearer credential")
		case http.StatusForbidden:
			return false, errors.New("event stream returned HTTP 403: this credential cannot listen to the selected merchant's events")
		}
		return code == http.StatusTooManyRequests || code >= 500, fmt.Errorf("event stream upgrade returned HTTP %d", code)
	}
	defer func() { _ = conn.CloseNow() }()
	conn.SetReadLimit(1 << 20)

	readyCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	kind, data, err := conn.Read(readyCtx)
	cancel()
	if err != nil {
		return websocket.CloseStatus(err) != websocket.StatusPolicyViolation, fmt.Errorf("read event stream readiness: %w", err)
	}
	var ready streamFrame
	if kind != websocket.MessageText || json.Unmarshal(data, &ready) != nil || ready.Version != 1 || ready.Type != "ready" {
		return false, errors.New("expected a version 1 ready frame from the event stream")
	}
	_ = message.Notify(l.notices, "Listening for live events. Press Ctrl-C to stop.")

	for {
		kind, data, err := conn.Read(ctx)
		if err != nil {
			return websocket.CloseStatus(err) != websocket.StatusPolicyViolation, fmt.Errorf("event stream disconnected: %w", err)
		}
		var frame streamFrame
		if kind != websocket.MessageText || json.Unmarshal(data, &frame) != nil ||
			frame.Version != 1 || frame.Type != "event" || len(frame.Event) == 0 || frame.Event[0] != '{' {
			return false, errors.New("expected a version 1 event frame from the event stream")
		}

		if err := display.PrintJSONLine(l.output, frame.Event); err != nil {
			return false, fmt.Errorf("write event: %w", err)
		}
		if l.forward != nil {
			if err := l.post(ctx, frame.Event); err != nil && ctx.Err() == nil {
				_ = message.Warn(l.status, "Forwarding failed: %v", err)
			}
		}
	}
}

func (l *eventListener) post(ctx context.Context, event json.RawMessage) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, l.forward.String(), bytes.NewReader(event))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := l.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("handler returned HTTP %d", resp.StatusCode)
	}
	_ = message.Success(l.notices, "Forwarded event (HTTP %d).", resp.StatusCode)
	return nil
}
