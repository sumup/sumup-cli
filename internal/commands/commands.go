package commands

import (
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/commands/checkouts"
	"github.com/sumup/sumup-cli/internal/commands/context"
	"github.com/sumup/sumup-cli/internal/commands/customers"
	"github.com/sumup/sumup-cli/internal/commands/manpages"
	"github.com/sumup/sumup-cli/internal/commands/members"
	"github.com/sumup/sumup-cli/internal/commands/memberships"
	"github.com/sumup/sumup-cli/internal/commands/merchants"
	"github.com/sumup/sumup-cli/internal/commands/payouts"
	"github.com/sumup/sumup-cli/internal/commands/readers"
	"github.com/sumup/sumup-cli/internal/commands/receipts"
	"github.com/sumup/sumup-cli/internal/commands/roles"
	"github.com/sumup/sumup-cli/internal/commands/sales"
	"github.com/sumup/sumup-cli/internal/commands/tokens"
	"github.com/sumup/sumup-cli/internal/commands/transactions"
	"github.com/sumup/sumup-cli/internal/commands/version"
)

// All returns the list of top-level commands exposed by the CLI.
func All() []*cli.Command {
	return []*cli.Command{
		newAPICommand(),
		checkouts.NewCommand(),
		context.NewCommand(),
		customers.NewCommand(),
		manpages.NewCommand(),
		members.NewCommand(),
		memberships.NewCommand(),
		merchants.NewCommand(),
		payouts.NewCommand(),
		readers.NewCommand(),
		receipts.NewCommand(),
		roles.NewCommand(),
		sales.NewCommand(),
		tokens.NewCommand(),
		transactions.NewCommand(),
		version.NewCommand(),
	}
}

func walkCommands(commands []*cli.Command, visit func(string, *cli.Command)) {
	var walk func([]string, *cli.Command)
	walk = func(parents []string, command *cli.Command) {
		path := append(parents, command.Name)
		visit(strings.Join(path, " "), command)
		for _, child := range command.Commands {
			walk(path, child)
		}
	}

	for _, command := range commands {
		walk(nil, command)
	}
}
