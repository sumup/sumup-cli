package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"
)

func configureUsageErrors(cmd *cli.Command) {
	cmd.Suggest = true
	cmd.OnUsageError = explainUsageError
	for _, child := range cmd.Commands {
		configureUsageErrors(child)
	}
}

func explainUsageError(_ context.Context, cmd *cli.Command, err error, _ bool) error {
	const unknownFlagPrefix = "flag provided but not defined: -"
	if provided, ok := strings.CutPrefix(err.Error(), unknownFlagPrefix); ok {
		if suggestion := suggestFlagTypo(cmd, provided); suggestion != "" {
			return fmt.Errorf("incorrect usage: %w\nDid you mean %s?\nRun '%s --help' for usage", err, suggestion, cmd.FullName())
		}
	}
	return fmt.Errorf("incorrect usage: %w\nRun '%s --help' for usage", err, cmd.FullName())
}

func suggestFlagTypo(cmd *cli.Command, provided string) string {
	var suggestion string
	for _, flag := range append(cmd.VisibleFlags(), cmd.VisiblePersistentFlags()...) {
		for _, name := range flag.Names() {
			if !oneFlagTypo(provided, name) {
				continue
			}
			if suggestion != "" && suggestion != name {
				return ""
			}
			suggestion = name
		}
	}
	if len(suggestion) == 1 {
		return "-" + suggestion
	}
	if suggestion != "" {
		return "--" + suggestion
	}
	return ""
}

func oneFlagTypo(provided, name string) bool {
	for len(provided) > 0 && len(name) > 0 && provided[0] == name[0] {
		provided, name = provided[1:], name[1:]
	}
	switch {
	case len(provided) == len(name)+1:
		return provided[1:] == name
	case len(name) == len(provided)+1:
		return name[1:] == provided
	case len(provided) > 0 && len(provided) == len(name):
		return provided[1:] == name[1:] ||
			(len(provided) >= 2 && provided[0] == name[1] && provided[1] == name[0] && provided[2:] == name[2:])
	default:
		return false
	}
}
