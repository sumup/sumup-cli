package events

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/app"
	"github.com/sumup/sumup-cli/internal/display/message"
)

func newSecretCommand() *cli.Command {
	return &cli.Command{
		Name:  "generate-secret",
		Usage: "Generate a new signing secret for local event forwarding",
		Action: func(_ context.Context, cmd *cli.Command) error {
			if cmd.Args().Len() != 0 {
				return errors.New("events generate-secret takes no positional arguments")
			}
			_, err := fmt.Fprintln(cmd.Root().Writer, rand.Text())
			return err
		},
	}
}

func forwardFlag() *cli.StringFlag {
	return &cli.StringFlag{Name: "forward-to", Usage: "POST signed events to this HTTP or HTTPS URL using SUMUP_CLI_EVENT_SECRET."}
}

type forwarder struct {
	target  string
	secret  []byte
	client  *http.Client
	notices io.Writer
}

func newForwarder(cmd *cli.Command) (*forwarder, error) {
	if !cmd.IsSet("forward-to") {
		return nil, nil
	}
	target := cmd.String("forward-to")
	u, err := url.Parse(target)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errors.New("invalid --forward-to: expected an absolute HTTP or HTTPS URL without credentials or a fragment")
	}
	// Never implicitly reuse the receiver's deployed destination secret.
	secret := os.Getenv("SUMUP_CLI_EVENT_SECRET")
	if secret == "" {
		return nil, errors.New("set SUMUP_CLI_EVENT_SECRET using 'sumup events generate-secret' before forwarding events")
	}
	return &forwarder{
		target:  target,
		secret:  []byte(secret),
		client:  &http.Client{Timeout: 3 * time.Second, CheckRedirect: refuseRedirect},
		notices: app.NoticeWriter(cmd),
	}, nil
}

func (f *forwarder) post(ctx context.Context, event []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.target, bytes.NewReader(event))
	if err != nil {
		return fmt.Errorf("create forwarding request: %w", err)
	}
	stamp := time.Now().Unix()
	mac := hmac.New(sha256.New, f.secret)
	mac.Write(fmt.Appendf(nil, "v1:%d:", stamp))
	mac.Write(event)
	req.Header.Set("X-SumUp-Webhook-Signature", fmt.Sprintf("t=%d,v1=%x", stamp, mac.Sum(nil)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := f.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("handler returned HTTP %d", resp.StatusCode)
	}
	_ = message.Success(f.notices, "Forwarded event (HTTP %d).", resp.StatusCode)
	return nil
}
