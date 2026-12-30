package events

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/apicommands"
	"github.com/sumup/sumup-cli/internal/display"
)

func newTriggerCommand() *cli.Command {
	return &cli.Command{
		Name:        "trigger",
		ArgsUsage:   "EVENT_TYPE",
		Usage:       "Print an example event and optionally forward it to a test handler",
		Description: "Uses an example resource with a new event ID and timestamp. Does not create resources or publish to the live event stream.",
		Flags:       []cli.Flag{forwardFlag()},
		Action:      trigger,
	}
}

func trigger(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() != 1 {
		return errors.New("events trigger requires one event type")
	}
	data, err := exampleEvent(cmd.Args().First())
	if err != nil {
		return err
	}
	forward, err := newForwarder(cmd)
	if err != nil {
		return err
	}
	if err := display.PrintJSONLine(cmd.Root().Writer, data); err != nil {
		return err
	}
	if forward != nil {
		return forward.post(ctx, data)
	}
	return nil
}

func exampleEvent(name string) ([]byte, error) {
	for _, event := range apicommands.EventTypes {
		if event.Name != name {
			continue
		}
		if len(event.ExampleObject) == 0 {
			return nil, fmt.Errorf("no example available for %q", name)
		}
		return json.Marshal(map[string]any{
			"id":         "event_" + rand.Text(),
			"type":       name,
			"created_at": time.Now().UTC().Truncate(time.Second),
			"object":     event.ExampleObject,
		})
	}
	return nil, fmt.Errorf("unknown event type %q: run 'sumup events types' to list event types", name)
}
