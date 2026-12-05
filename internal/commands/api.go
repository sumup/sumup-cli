package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/apicommands"
	"github.com/sumup/sumup-cli/internal/app"
	"github.com/sumup/sumup-cli/internal/commands/util"
	"github.com/sumup/sumup-cli/internal/display"
)

type operationDetails struct {
	ID          string                   `json:"operation_id"`
	Command     string                   `json:"command,omitempty"`
	Method      string                   `json:"method"`
	Path        string                   `json:"path"`
	Summary     string                   `json:"summary"`
	Description string                   `json:"description,omitempty"`
	Parameters  []apicommands.Parameter  `json:"parameters,omitempty"`
	RequestBody *apicommands.RequestBody `json:"request_body,omitempty"`
}

func newAPICommand() *cli.Command {
	return &cli.Command{
		Name:  "api",
		Usage: "Look up API operations and their SumUp CLI commands.",
		Commands: []*cli.Command{
			{
				Name:      "describe",
				Usage:     "Describe an OpenAPI operation and show its CLI command.",
				ArgsUsage: "<operation-id>",
				Action:    describeAPIOperation,
			},
		},
	}
}

func describeAPIOperation(_ context.Context, cmd *cli.Command) error {
	operationID, err := util.RequireSingleArg(cmd, "operation ID")
	if err != nil {
		return err
	}
	operation, ok := apicommands.Lookup(operationID)
	if !ok {
		return fmt.Errorf("unknown API operation %q", operationID)
	}
	appCtx, err := app.GetAppContext(cmd)
	if err != nil {
		return err
	}
	command := operationCommandPath(cmd.Root(), operation.ID)
	details := operationDetails{
		ID:          operation.ID,
		Command:     command,
		Method:      operation.HTTPMethod,
		Path:        operation.Path,
		Summary:     operation.Summary,
		Description: operation.Description,
		Parameters:  operation.Parameters,
		RequestBody: operation.RequestBody,
	}
	if appCtx.JSONOutput {
		return display.PrintJSON(appCtx.Output, details)
	}

	var out strings.Builder
	fmt.Fprintf(&out, "%s — %s\n%s %s\n", details.ID, details.Summary, details.Method, details.Path)
	if command != "" {
		fmt.Fprintf(&out, "Command: %s\nOptions: %s --help\n", command, command)
	} else {
		fmt.Fprintln(&out, "Command: unavailable")
	}
	if details.Description != "" {
		fmt.Fprintf(&out, "\n%s\n", details.Description)
	}
	if len(details.Parameters) > 0 {
		fmt.Fprintln(&out, "\nAPI parameters")
		for _, parameter := range details.Parameters {
			fmt.Fprintf(&out, "  %s (%s", parameter.Name, parameter.Location)
			if parameter.Type != "" {
				fmt.Fprintf(&out, ", %s", parameter.Type)
			}
			if parameter.Format != "" {
				fmt.Fprintf(&out, ", %s", parameter.Format)
			}
			fmt.Fprintf(&out, ", %s)\n", requirement(parameter.Required))
			if parameter.Description != "" {
				fmt.Fprintf(&out, "    %s\n", parameter.Description)
			}
		}
	}
	if details.RequestBody != nil {
		fmt.Fprintf(&out, "\nRequest body: %s (%s)\n", details.RequestBody.Schema, requirement(details.RequestBody.Required))
	}
	_, err = fmt.Fprint(appCtx.Output, out.String())
	return err
}

func operationCommandPath(root *cli.Command, operationID string) string {
	var result string
	walkCommands(root.Commands, func(path string, command *cli.Command) {
		if id, ok := apicommands.OperationID(command); ok && id == operationID {
			result = root.Name + " " + path
		}
	})
	return result
}

func requirement(required bool) string {
	if required {
		return "required"
	}
	return "optional"
}
