package events

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/apicommands"
	"github.com/sumup/sumup-cli/internal/display"
)

func newTypesCommand() *cli.Command {
	return &cli.Command{
		Name:  "types",
		Usage: "List documented webhook event types from the installed CLI.",
		Action: func(_ context.Context, cmd *cli.Command) error {
			return display.PrintJSON(cmd.Root().Writer, apicommands.EventTypes)
		},
	}
}
