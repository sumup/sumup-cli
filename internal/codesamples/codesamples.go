// Package codesamples generates the versioned CLI sample catalog consumed by
// the SumUp developer portal.
package codesamples

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/apicommands"
	"github.com/sumup/sumup-cli/internal/commands"
	"github.com/sumup/sumup-cli/internal/commands/api"
)

const (
	catalogSchemaVersion = 1
	cliModule            = "github.com/sumup/sumup-cli"
	cliLanguage          = "bash"
	unsupportedSample    = "# not supported"
)

// Catalog is the versioned JSON contract consumed by documentation sites.
type Catalog struct {
	SchemaVersion  int      `json:"schemaVersion"`
	Language       string   `json:"language"`
	SDK            SDK      `json:"sdk"`
	OpenAPIVersion string   `json:"openAPIVersion"`
	Samples        []Sample `json:"samples"`
}

// SDK identifies the CLI package used by every generated sample. The field
// name is retained for compatibility with the shared portal catalog schema.
type SDK struct {
	Module  string `json:"module"`
	Version string `json:"version"`
}

// Sample is one complete CLI invocation for an OpenAPI operation.
type Sample struct {
	ID          string `json:"id"`
	OperationID string `json:"operationId"`
	Example     string `json:"example,omitempty"`
	Summary     string `json:"summary,omitempty"`
	Description string `json:"description,omitempty"`
	HTTPMethod  string `json:"httpMethod"`
	Path        string `json:"path"`
	Source      string `json:"sample"`
}

type boundCommand struct {
	path    string
	command *cli.Command
}

type commandInvocation struct {
	path      []string
	arguments []string
	flags     []sampleFlag
}

type sampleFlag []string

// Generate builds a deterministic sample catalog for the current CLI command
// tree and generated OpenAPI operation catalog.
func Generate(cliVersion, specPath string) (*Catalog, error) {
	cliVersion = strings.TrimSpace(cliVersion)
	if cliVersion == "" {
		return nil, errors.New("cli version is required")
	}

	spec, err := parseSpecFile(specPath)
	if err != nil {
		return nil, err
	}

	commandsByOperation := boundCommandsByOperation(commands.All())
	samples := make([]Sample, 0, len(apicommands.Operations))
	for _, operation := range apicommands.Operations {
		for _, example := range spec.examplesFor(operation.HTTPMethod, operation.Path) {
			source := unsupportedSample
			if !operation.Unsupported {
				command, err := commandForOperation(operation.ID, commandsByOperation[operation.ID])
				if err != nil {
					return nil, err
				}
				source, err = renderCommand(spec, command, example)
				if err != nil {
					return nil, fmt.Errorf("generate sample for %q: %w", operation.ID, err)
				}
			}
			summary := operation.Summary
			if example.summary != "" {
				summary = example.summary
			}
			description := operation.Description
			if example.description != "" {
				description = example.description
			}
			id := operation.ID
			if example.name != "" {
				id += "." + example.name
			}
			samples = append(samples, Sample{
				ID:          id,
				OperationID: operation.ID,
				Example:     example.name,
				Summary:     summary,
				Description: description,
				HTTPMethod:  operation.HTTPMethod,
				Path:        operation.Path,
				Source:      source,
			})
		}
	}

	slices.SortFunc(samples, func(a, b Sample) int {
		return strings.Compare(a.ID, b.ID)
	})

	return &Catalog{
		SchemaVersion: catalogSchemaVersion,
		Language:      cliLanguage,
		SDK: SDK{
			Module:  cliModule,
			Version: cliVersion,
		},
		OpenAPIVersion: spec.Info.Version,
		Samples:        samples,
	}, nil
}

func boundCommandsByOperation(resourceCommands []*cli.Command) map[string][]boundCommand {
	result := make(map[string][]boundCommand)
	var walk func([]string, *cli.Command)
	walk = func(parents []string, command *cli.Command) {
		path := append(parents, command.Name)
		if len(command.Commands) == 0 {
			if operationID, ok := apicommands.OperationID(command); ok {
				result[operationID] = append(result[operationID], boundCommand{
					path:    strings.Join(path, " "),
					command: command,
				})
			}
			return
		}
		for _, child := range command.Commands {
			walk(path, child)
		}
	}
	for _, command := range resourceCommands {
		walk(nil, command)
	}
	return result
}

func commandForOperation(operationID string, candidates []boundCommand) (boundCommand, error) {
	switch len(candidates) {
	case 0:
		return boundCommand{}, fmt.Errorf("OpenAPI operation %q has no CLI command", operationID)
	case 1:
		return candidates[0], nil
	}

	paths := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		paths = append(paths, candidate.path)
	}
	slices.Sort(paths)
	return boundCommand{}, fmt.Errorf("OpenAPI operation %q has multiple CLI commands (%s)", operationID, strings.Join(paths, ", "))
}

func renderCommand(document *openAPIDocument, bound boundCommand, example operationExample) (string, error) {
	invocation, err := buildInvocation(document, bound, example)
	if err != nil {
		return "", err
	}
	return invocation.source(), nil
}

func buildInvocation(document *openAPIDocument, bound boundCommand, example operationExample) (commandInvocation, error) {
	id, _ := apicommands.OperationID(bound.command)
	operation, ok := apicommands.Lookup(id)
	if !ok {
		return commandInvocation{}, fmt.Errorf("no OpenAPI operation for %q", bound.path)
	}
	invocation := commandInvocation{path: strings.Fields(bound.path)}
	for _, name := range api.PathInputs(operation) {
		values := sampleParameter(document, example, name, "path")
		if len(values) != 1 || values[0] == "" {
			return commandInvocation{}, fmt.Errorf("no sample value for path parameter %q", name)
		}
		value := values[0]
		if name == "merchant_code" {
			invocation.flags = append(invocation.flags, sampleFlag{"--merchant-code", value})
		} else {
			invocation.arguments = append(invocation.arguments, value)
		}
	}
	for _, parameter := range operation.Parameters {
		// The API requires one transaction selector. Its schema has four optional alternatives.
		transactionID := id == "GetTransactionV2.1" && parameter.Name == "id"
		if parameter.Location == "path" || (!parameter.Required && !transactionID) {
			continue
		}
		name := "--" + api.ParameterName(parameter)
		values := sampleParameter(document, example, parameter.Name, parameter.Location)
		if len(values) == 0 {
			return commandInvocation{}, fmt.Errorf("no sample value for %s", name)
		}
		for _, value := range values {
			if parameter.Type == "boolean" {
				if value != "true" && value != "false" {
					return commandInvocation{}, fmt.Errorf("sample value for %s must be a boolean", name)
				}
				invocation.flags = append(invocation.flags, sampleFlag{name + "=" + value})
			} else {
				invocation.flags = append(invocation.flags, sampleFlag{name, value})
			}
		}
	}
	if operation.RequestBody != nil && (sampleHasBody(example) || operation.RequestBody.Required) {
		if example.body == nil && !example.bodyProvided {
			return commandInvocation{}, errors.New("no sample for required JSON body")
		}
		flags := bodyFlags(api.BodyFields(bound.command), example.body)
		if len(flags) == 0 {
			encoded, err := json.Marshal(example.body)
			if err != nil {
				return commandInvocation{}, fmt.Errorf("encode sample body: %w", err)
			}
			flags = []sampleFlag{{"--body", string(encoded)}}
		}
		invocation.flags = append(invocation.flags, flags...)
	}
	if slices.ContainsFunc(bound.command.Flags, func(flag cli.Flag) bool {
		return slices.Contains(flag.Names(), "force")
	}) {
		invocation.flags = append(invocation.flags, sampleFlag{"--force"})
	}
	return invocation, nil
}

// The CLI cannot combine --body and field flags. Only use flags when they
// represent the entire example, in the same order as the command help.
func bodyFlags(fields []apicommands.Parameter, body any) []sampleFlag {
	object, _ := body.(map[string]any)
	var flags []sampleFlag
	remaining := len(object)
	for _, field := range fields {
		value, ok := object[field.Name]
		if !ok {
			if field.Required {
				return nil
			}
			continue
		}
		remaining--
		name := "--" + api.ParameterName(field)
		values := bodyValues(field, value)
		if len(values) == 0 {
			return nil
		}
		for _, text := range values {
			if strings.ContainsRune(text, 0) || (len(field.Enum) > 0 && !slices.Contains(field.Enum, text)) {
				return nil
			}
			if field.Type == "boolean" {
				flags = append(flags, sampleFlag{name + "=" + text})
			} else {
				flags = append(flags, sampleFlag{name, text})
			}
		}
	}
	if remaining != 0 {
		return nil
	}
	return flags
}

func bodyValues(field apicommands.Parameter, value any) []string {
	switch v := value.(type) {
	case string:
		if field.Type == "string" && (field.Name != "merchant_code" || (v != "" && strings.TrimSpace(v) == v)) {
			return []string{v}
		}
	case bool:
		if field.Type == "boolean" {
			return []string{strconv.FormatBool(v)}
		}
	case int, float64, json.Number:
		text := fmt.Sprint(v)
		if field.Type == "number" {
			return []string{text}
		}
		if field.Type == "integer" {
			if _, err := strconv.ParseInt(text, 10, 64); err == nil {
				return []string{text}
			}
		}
	case []any:
		if field.Type != "array" || field.ItemType != "string" {
			return nil
		}
		values := make([]string, len(v))
		for i, item := range v {
			text, ok := item.(string)
			if !ok {
				return nil
			}
			values[i] = text
		}
		return values
	}
	return nil
}

func sampleParameter(document *openAPIDocument, example operationExample, name, location string) []string {
	parameter := example.parameter(name, location)
	value, ok := document.parameterExample(parameter)
	if !ok && parameter != nil {
		value = document.schemaFallback(parameter.Schema)
	}
	return parameterValues(value)
}

func sampleHasBody(example operationExample) bool {
	if object, ok := example.body.(map[string]any); ok {
		return len(object) > 0
	}
	return example.bodyProvided || example.body != nil
}

func parameterValues(value any) []string {
	switch value := value.(type) {
	case []any:
		var values []string
		for _, item := range value {
			values = append(values, parameterValues(item)...)
		}
		return values
	case string:
		return []string{value}
	case bool, int, float64, json.Number:
		return []string{fmt.Sprint(value)}
	default:
		return nil
	}
}

func (invocation commandInvocation) source() string {
	words := append([]string{"sumup"}, invocation.path...)
	for _, argument := range invocation.arguments {
		words = append(words, shellQuote(argument))
	}
	var source strings.Builder
	source.WriteString(strings.Join(words, " "))
	for _, flag := range invocation.flags {
		source.WriteString(" \\\n  ")
		source.WriteString(flag[0])
		if len(flag) == 2 {
			source.WriteByte(' ')
			source.WriteString(shellQuote(flag[1]))
		}
	}
	source.WriteByte('\n')
	return source.String()
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}
