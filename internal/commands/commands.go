package commands

import (
	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/commands/api"
	"github.com/sumup/sumup-cli/internal/commands/auth"
	"github.com/sumup/sumup-cli/internal/commands/context"
	"github.com/sumup/sumup-cli/internal/commands/events"
	"github.com/sumup/sumup-cli/internal/commands/manpages"
	"github.com/sumup/sumup-cli/internal/commands/version"
)

// All returns the list of resource commands exposed by the CLI.
func All() []*cli.Command {
	var commands []*cli.Command
	for _, group := range []struct {
		category string
		commands []*cli.Command
	}{
		{"Account setup", []*cli.Command{auth.NewCommand(), context.NewCommand()}},
		{"Discover", []*cli.Command{newSearchCommand(), newSchemaCommand(), newDocsCommand()}},
		{"API resources", api.Commands()},
		{"Webhooks", []*cli.Command{events.NewCommand()}},
		{"Utilities", []*cli.Command{manpages.NewCommand(), version.NewCommand()}},
	} {
		for _, cmd := range group.commands {
			cmd.Category = group.category
		}
		commands = append(commands, group.commands...)
	}
	return commands
}
