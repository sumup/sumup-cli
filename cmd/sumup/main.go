package main

import (
	"context"
	"fmt"
	"os"

	"github.com/sumup/sumup-cli/internal/commands"
	"github.com/sumup/sumup-cli/internal/display/message"
)

func main() {
	cliApp := commands.NewRoot(os.Stdin, os.Stdout, os.Stderr)

	configureUsageErrors(cliApp)

	if err := cliApp.Run(context.Background(), os.Args); err != nil {
		if printErr := message.Error(os.Stderr, "%v", err); printErr != nil {
			_, _ = fmt.Fprintf(os.Stderr, "%v\n", err)
		}
		os.Exit(1)
	}
}
