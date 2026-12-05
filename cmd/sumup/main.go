package main

import (
	"context"
	"os"

	"github.com/sumup/sumup-cli/internal/commands"
)

func main() {
	os.Exit(commands.Run(context.Background(), os.Args, os.Stdin, os.Stdout, os.Stderr))
}
