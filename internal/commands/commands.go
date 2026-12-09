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
	return append(api.Commands(),
		auth.NewCommand(),
		context.NewCommand(),
		newDocsCommand(),
		events.NewCommand(),
		manpages.NewCommand(),
		newSearchCommand(),
		newSchemaCommand(),
		version.NewCommand(),
	)
}
