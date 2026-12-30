package commands

import (
	"context"
	"errors"
	"io"

	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/app"
	"github.com/sumup/sumup-cli/internal/buildinfo"
	"github.com/sumup/sumup-cli/internal/display/message"
)

// NewRoot creates the SumUp command tree with the supplied standard streams.
func NewRoot(stdin io.Reader, stdout, stderr io.Writer) *cli.Command {
	root := &cli.Command{
		Name:                            "sumup",
		Reader:                          stdin,
		Writer:                          stdout,
		ErrWriter:                       stderr,
		Usage:                           "Command line tool for the SumUp API",
		Version:                         buildinfo.Short(),
		Action:                          showQuickStart,
		OnUsageError:                    explainUsageError,
		EnableShellCompletion:           true,
		ConfigureShellCompletionCommand: configureCompletion,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "api-key",
				Usage: "API key used for authorization. Falls back to SUMUP_API_KEY and the active profile.",
			},
			&cli.StringFlag{
				Name:  "profile",
				Usage: "Select an authentication profile for this invocation.",
			},
			&cli.StringFlag{
				Name:    "base-url",
				Usage:   "Base URL for SumUp API calls.",
				Value:   app.DefaultAPIURL,
				Sources: cli.EnvVars("SUMUP_BASE_URL"),
			},
			&cli.BoolFlag{
				Name:  "json",
				Usage: "Output local command results as JSON. API commands always output JSON.",
			},
			&cli.BoolFlag{
				Name:  "quiet",
				Usage: "Suppress routine notices and success messages.",
			},
			&cli.BoolFlag{
				Name:   "exact-timestamps",
				Hidden: true,
			},
		},
		Metadata: map[string]any{},
		// Run owns diagnostics and exit codes, including CLI framework errors.
		ExitErrHandler: func(context.Context, *cli.Command, error) {},
		Before: func(ctx context.Context, cmd *cli.Command) (context.Context, error) {
			appCtx, err := app.NewCommandContext(cmd)
			if err != nil {
				return ctx, err
			}
			cmd.Root().Metadata[app.ContextKey] = appCtx
			return ctx, nil
		},
		Commands: All(),
	}
	_ = root.Walk(func(cmd *cli.Command) error {
		cmd.Suggest = true
		return nil
	})
	return root
}

// Run executes the root command and returns its process exit code.
func Run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	root := NewRoot(stdin, stdout, stderr)
	err := root.Run(ctx, args)
	if err == nil {
		return 0
	}

	if apiErr, ok := errors.AsType[*app.APIError](err); ok {
		_ = printAPIError(root.ErrWriter, err, apiErr)
	} else if err.Error() != "" {
		_ = message.Error(root.ErrWriter, "%v", err)
	}
	if exitErr, ok := errors.AsType[cli.ExitCoder](err); ok {
		return exitErr.ExitCode()
	}
	return 1
}
