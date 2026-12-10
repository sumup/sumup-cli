package api

import (
	"cmp"
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/apicommands"
	"github.com/sumup/sumup-cli/internal/app"
)

// Command paths that predate the OpenAPI naming convention.
var commandPaths = map[string]string{
	"CreateApplePaySession":       "checkouts apple-pay-session",
	"GetPaymentMethods":           "checkouts payment-methods",
	"ListPaymentInstruments":      "customers payment-instruments list",
	"DeactivatePaymentInstrument": "customers payment-instruments deactivate",
	"ListPersons":                 "merchants persons list",
	"GetPerson":                   "merchants persons get",
	"CreateReader":                "readers add",
	"GetReaderStatus":             "readers status",
	"CreateReaderCheckout":        "readers checkout",
	"CreateGoReaderCheckout":      "readers go-checkout",
	"CreateReaderTerminate":       "readers terminate",
	"GetReaderSettings":           "readers settings get",
	"UpdateReaderSettings":        "readers settings update",
	"GetReaderCheckout":           "readers get-checkout",
}

// Commands constructs the public API command tree from the generated catalog.
func Commands() []*cli.Command {
	root := &cli.Command{}
	for _, operation := range apicommands.Operations {
		if operation.Unsupported {
			continue
		}
		path := cmp.Or(commandPaths[operation.ID], kebab(operation.Resource)+" "+kebab(operation.MethodName))
		names := strings.Fields(path)
		parent := root
		for _, name := range names[:len(names)-1] {
			group := parent.Command(name)
			if group == nil {
				group = &cli.Command{Name: name, Usage: "Manage " + name + "."}
				parent.Commands = append(parent.Commands, group)
			}
			if group.Action != nil {
				panic("API command conflicts with group: " + name)
			}
			parent = group
		}
		name := names[len(names)-1]
		if parent.Command(name) != nil {
			panic("duplicate API command: " + strings.Join(names, " "))
		}
		parent.Commands = append(parent.Commands, command(name, operation))
	}
	return root.Commands
}

func command(name string, operation apicommands.Operation) *cli.Command {
	cmd := &cli.Command{
		Name:                      name,
		Usage:                     operation.Summary,
		Description:               operation.Description,
		DisableSliceFlagSeparator: true,
	}
	flags := map[string]bool{"dry-run": true, "body": true, "force": true, "help": true, "json": true, "quiet": true, "api-key": true, "base-url": true, "profile": true, "version": true, "exact-timestamps": true, "h": true, "v": true}
	for _, parameter := range operation.Parameters {
		name := ParameterName(parameter)
		if parameter.Location == "path" && name != "merchant-code" {
			continue
		}
		if flags[name] {
			panic("duplicate or reserved API flag: " + operation.ID + " --" + name)
		}
		flags[name] = true
		cmd.Flags = append(cmd.Flags, parameterFlag(parameter, name))
	}
	var args []string
	for _, name := range PathInputs(operation) {
		if name != "merchant_code" {
			args = append(args, "<"+ParameterName(apicommands.Parameter{Name: name})+">")
		}
	}
	cmd.ArgsUsage = strings.Join(args, " ")
	var fields []apicommands.Parameter
	if operation.RequestBody != nil {
		fields = availableBodyFields(operation.RequestBody, flags)
		for _, field := range fields {
			if field.Required && field.Name != "merchant_code" {
				field.Description = strings.TrimSpace(field.Description + " Required when using individual body flags.")
			}
			// A complete --body satisfies every field requirement.
			field.Required = false
			cmd.Flags = append(cmd.Flags, parameterFlag(field, ParameterName(field)))
		}
		cmd.Flags = append(cmd.Flags, &cli.StringFlag{
			Name: "body", Usage: "Full JSON request body. Use @FILE to read a file or @- to read stdin.",
			Required: operation.RequestBody.Required && len(fields) == 0,
		})
	}
	cmd.Action = func(ctx context.Context, cmd *cli.Command) error {
		return run(ctx, cmd, operation, fields)
	}
	cmd.Flags = append(cmd.Flags, &cli.BoolFlag{Name: "dry-run", Usage: "Preview the HTTP request without sending it."})
	if requiresConfirmation(operation) {
		cmd.Flags = append(cmd.Flags, &cli.BoolFlag{Name: "force", Usage: "Confirm the operation without prompting."})
	}
	return apicommands.Bind(operation.ID, cmd)
}

func parameterFlag(parameter apicommands.Parameter, name string) cli.Flag {
	usage := strings.ReplaceAll(parameter.Description, "`", "")
	if name == "merchant-code" {
		return app.MerchantFlag(usage)
	}
	switch parameter.Type {
	case "array":
		return &cli.StringSliceFlag{Name: name, Usage: usage, HideDefault: true, Required: parameter.Required}
	case "boolean":
		return &cli.BoolFlag{Name: name, Usage: usage, HideDefault: true, Required: parameter.Required}
	case "integer":
		return &cli.Int64Flag{Name: name, Usage: usage, HideDefault: true, Required: parameter.Required}
	default:
		// Treat numbers as decimal text to avoid converting through a binary float.
		return &cli.StringFlag{Name: name, Usage: usage, HideDefault: true, Required: parameter.Required}
	}
}

// ParameterName is the CLI spelling of an OpenAPI parameter.
func ParameterName(parameter apicommands.Parameter) string {
	if parameter.Name == "mid" && parameter.Location == "query" {
		return "merchant-code"
	}
	name := strings.TrimSuffix(parameter.Name, "[]")
	return strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(name, "_", "-"), ".", "-"))
}

// PathInputs returns path parameter names in URL template order.
func PathInputs(operation apicommands.Operation) []string {
	var names []string
	for part := range strings.SplitSeq(operation.Path, "/") {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			names = append(names, part[1:len(part)-1])
		}
	}
	return names
}

func kebab(name string) string {
	var result strings.Builder
	for i, char := range name {
		if unicode.IsUpper(char) && i > 0 {
			result.WriteByte('-')
		}
		result.WriteRune(unicode.ToLower(char))
	}
	return result.String()
}

func requiresConfirmation(operation apicommands.Operation) bool {
	switch operation.ID {
	case "RefundTransaction", "CreateReaderTerminate":
		return true
	}
	return operation.HTTPMethod == "DELETE"
}

func requireArgs(cmd *cli.Command, count int) error {
	if cmd.Args().Len() != count {
		return fmt.Errorf("expected %d positional arguments: %s", count, cmd.ArgsUsage)
	}
	return nil
}
