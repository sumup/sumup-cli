package main

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func configureUsageErrors(cmd *cli.Command) {
	cmd.OnUsageError = printUsageError
	for _, child := range cmd.Commands {
		configureUsageErrors(child)
	}
}

func printUsageError(_ context.Context, cmd *cli.Command, err error, isSubcommand bool) error {
	root := cmd.Root()
	_, _ = fmt.Fprintf(root.ErrWriter, "Incorrect Usage: %s\n\n", err)

	// urfave/cli prints help with the root writer. Redirect only help shown
	// automatically after a usage error, leaving explicitly requested help on stdout.
	writer := root.Writer
	root.Writer = root.ErrWriter
	defer func() { root.Writer = writer }()
	if isSubcommand {
		_ = cli.ShowSubcommandHelp(cmd)
	} else {
		_ = cli.ShowRootCommandHelp(cmd)
	}
	return err
}
