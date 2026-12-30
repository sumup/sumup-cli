package events

import (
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

// NewCommand returns the events command group.
func NewCommand() *cli.Command {
	return &cli.Command{
		Name:     "events",
		Aliases:  []string{"webhooks"},
		Usage:    "Discover, listen to, and test webhook events.",
		Commands: []*cli.Command{newTypesCommand(), newListenCommand(), newTriggerCommand(), newSecretCommand()},
	}
}

func newListenCommand() *cli.Command {
	return &cli.Command{
		Name:        "listen",
		Usage:       "Stream merchant events as newline-delimited JSON and optionally forward them",
		Description: "Listen until interrupted. Events are only available while connected. Forwarded requests are signed with SUMUP_CLI_EVENT_SECRET.",
		Flags: []cli.Flag{
			app.MerchantFlag("Merchant whose events to listen to."),
			&cli.StringFlag{Name: "events", Usage: "Comma-separated event types. Defaults to all types."},
			forwardFlag(),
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

	forward, err := newForwarder(cmd)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()
	listener := eventListener{
		output:  appCtx.Output,
		notices: app.NoticeWriter(cmd),
		status:  appCtx.StatusOutput,
		forward: forward,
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

func refuseRedirect(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

type eventListener struct {
	output  io.Writer
	status  io.Writer
	notices io.Writer
	forward *forwarder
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
			if err := l.forward.post(ctx, frame.Event); err != nil && ctx.Err() == nil {
				_ = message.Warn(l.status, "Forwarding failed: %v", err)
			}
		}
	}
}
