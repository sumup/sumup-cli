package commands

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/config"
)

func configureCompletion(cmd *cli.Command) {
	cmd.Hidden = false
	cmd.Category = "Utilities"

	for _, shell := range []string{"zsh", "fish"} {
		command := cmd.Command(shell)
		command.Flags = append(command.Flags, &cli.BoolFlag{
			Name:  "install",
			Usage: "Save the completion script and print how to load it",
		})
		generate := command.Action
		command.Action = func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Bool("install") {
				return installCompletion(ctx, cmd, generate)
			}
			return generate(ctx, cmd)
		}
	}
}

func installCompletion(ctx context.Context, cmd *cli.Command, generate cli.ActionFunc) error {
	var baseDir string
	var err error
	if cmd.Name == "fish" {
		baseDir, err = config.XDGDir()
		baseDir = filepath.Join(baseDir, "fish")
	} else {
		baseDir, err = config.Dir()
	}
	if err != nil {
		return err
	}
	dir, err := filepath.Abs(filepath.Join(baseDir, "completions"))
	if err != nil {
		return fmt.Errorf("resolve completion directory: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create completion directory: %w", err)
	}

	file, err := os.CreateTemp(dir, ".sumup-completion-*")
	if err != nil {
		return fmt.Errorf("create completion script: %w", err)
	}
	defer func() { _ = os.Remove(file.Name()) }()

	// The built-in generator writes to the root command's output.
	root := cmd.Root()
	output := root.Writer
	root.Writer = file
	generateErr := generate(ctx, cmd)
	root.Writer = output
	if err := errors.Join(generateErr, file.Close()); err != nil {
		return fmt.Errorf("write completion script: %w", err)
	}

	path := filepath.Join(dir, "sumup."+cmd.Name)
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("install completion script: %w", err)
	}

	if cmd.Name == "fish" {
		_, err := fmt.Fprintf(output, "Installed fish completion at %s. Fish loads it automatically.\n", path)
		return err
	}
	quotedPath := "'" + strings.ReplaceAll(path, "'", "'\\''") + "'"
	_, err = fmt.Fprintf(output, "Add this line to .zshrc after compinit.\n\nif [[ -r %[1]s ]]; then source %[1]s; fi\n", quotedPath)
	return err
}
