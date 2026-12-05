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
	"github.com/sumup/sumup-cli/internal/display/attribute"
)

type operationSummary struct {
	ID      string `json:"operation_id"`
	Command string `json:"command,omitempty"`
	Method  string `json:"method"`
	Path    string `json:"path"`
	Summary string `json:"summary"`
}

type operationDetails struct {
	operationSummary
	Description string                   `json:"description,omitempty"`
	Parameters  []apicommands.Parameter  `json:"parameters,omitempty"`
	RequestBody *apicommands.RequestBody `json:"request_body,omitempty"`
}

func newAPICommand() *cli.Command {
	return &cli.Command{
		Name:  "api",
		Usage: "Discover API operations and their SumUp CLI commands.",
		Commands: []*cli.Command{
			{
				Name:      "list",
				Usage:     "List API operations exposed as CLI commands.",
				ArgsUsage: "[query]",
				Action:    listAPIOperations,
			},
			{
				Name:      "describe",
				Usage:     "Describe an OpenAPI operation and show its CLI command.",
				ArgsUsage: "<operation-id>",
				Action:    describeAPIOperation,
			},
		},
	}
}

func listAPIOperations(_ context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() > 1 {
		return fmt.Errorf("provide at most one search query")
	}
	appCtx, err := app.GetAppContext(cmd)
	if err != nil {
		return err
	}
	query := strings.ToLower(cmd.Args().First())
	paths := operationCommandPaths(cmd.Root())
	operations := make([]operationSummary, 0, len(paths))
	for _, operation := range apicommands.Operations {
		command := paths[operation.ID]
		if command == "" {
			continue
		}
		searchText := strings.ToLower(strings.Join([]string{operation.ID, command, operation.HTTPMethod, operation.Path, operation.Summary}, " "))
		if strings.Contains(searchText, query) {
			operations = append(operations, summarizeOperation(operation, command))
		}
	}
	if appCtx.JSONOutput {
		return display.PrintJSON(appCtx.Output, operations)
	}

	rows := make([][]attribute.Value, 0, len(operations))
	for _, operation := range operations {
		rows = append(rows, []attribute.Value{
			attribute.ValueOf(operation.ID),
			attribute.ValueOf(operation.Command),
			attribute.ValueOf(operation.Method + " " + operation.Path),
		})
	}
	return display.RenderTableWithOptions(appCtx.Output, []string{"Operation ID", "Command", "Endpoint"}, rows, display.TableOptions{
		EmptyText: "No matching operations.",
	})
}

func describeAPIOperation(_ context.Context, cmd *cli.Command) error {
	operationID, err := util.RequireSingleArg(cmd, "operation ID")
	if err != nil {
		return err
	}
	operation, ok := apicommands.Lookup(operationID)
	if !ok {
		return fmt.Errorf("unknown API operation %q. Use 'sumup api list' to find an operation", operationID)
	}
	appCtx, err := app.GetAppContext(cmd)
	if err != nil {
		return err
	}
	command := operationCommandPaths(cmd.Root())[operation.ID]
	details := operationDetails{
		operationSummary: summarizeOperation(operation, command),
		Description:      operation.Description,
		Parameters:       operation.Parameters,
		RequestBody:      operation.RequestBody,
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

func summarizeOperation(operation apicommands.Operation, command string) operationSummary {
	return operationSummary{
		ID:      operation.ID,
		Command: command,
		Method:  operation.HTTPMethod,
		Path:    operation.Path,
		Summary: operation.Summary,
	}
}

func operationCommandPaths(root *cli.Command) map[string]string {
	paths := make(map[string]string)
	walkCommands(root.Commands, func(path string, command *cli.Command) {
		if id, ok := apicommands.OperationID(command); ok {
			paths[id] = root.Name + " " + path
		}
	})
	return paths
}

func requirement(required bool) string {
	if required {
		return "required"
	}
	return "optional"
}
