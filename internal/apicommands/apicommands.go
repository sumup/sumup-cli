// Package apicommands connects CLI commands to the pinned public OpenAPI operations.
package apicommands

import (
	"encoding/json"
	"fmt"

	"github.com/urfave/cli/v3"
)

//go:generate go run ../cmd/generate-operations -out catalog.gen.go
//go:generate go run ../cmd/generate-samples --cli-version dev --help-examples --out examples.gen.go

const operationIDMetadataKey = "sumup.openapi.operation-id"

var helpExamples map[string]string

// HelpExample returns the generated Bash example for an operation, if available.
func HelpExample(operationID string) string {
	return helpExamples[operationID]
}

// Parameter describes an OpenAPI operation parameter.
type Parameter struct {
	Name        string   `json:"name"`
	Location    string   `json:"in"`
	Description string   `json:"description,omitempty"`
	Type        string   `json:"type"`
	Format      string   `json:"format,omitempty"`
	Required    bool     `json:"required"`
	Enum        []string `json:"enum,omitempty"`
	ItemType    string   `json:"item_type,omitempty"`
	Style       string   `json:"style,omitempty"`
	Explode     *bool    `json:"explode,omitempty"`
}

// RequestBody describes the JSON request body accepted by an operation.
type RequestBody struct {
	Schema      string          `json:"schema,omitempty"`
	Required    bool            `json:"required"`
	Description string          `json:"description,omitempty"`
	JSONSchema  json.RawMessage `json:"json_schema,omitempty"`
	Fields      []Parameter     `json:"-"`
}

// Operation describes one OpenAPI operation.
type Operation struct {
	ID           string
	Resource     string
	MethodName   string
	CommandPath  []string
	HTTPMethod   string
	Path         string
	Summary      string
	Description  string
	Unsupported  bool
	Deprecated   bool
	Scopes       [][]string
	TextResponse bool
	Parameters   []Parameter
	RequestBody  *RequestBody
}

// EventType describes a webhook documented in the pinned OpenAPI spec.
type EventType struct {
	Name          string          `json:"name"`
	Description   string          `json:"description,omitempty"`
	ObjectType    string          `json:"object_type,omitempty"`
	ExampleObject json.RawMessage `json:"-"`
}

// Lookup returns the generated operation with the given OpenAPI operation ID.
func Lookup(operationID string) (Operation, bool) {
	for _, operation := range Operations {
		if operation.ID == operationID {
			return operation, true
		}
	}

	return Operation{}, false
}

// Bind records which OpenAPI operation a CLI command exposes and returns the
// command so the binding can live next to the command definition.
func Bind(operationID string, command *cli.Command) *cli.Command {
	if command == nil {
		panic("cannot bind an OpenAPI operation to a nil command")
	}
	operation, ok := Lookup(operationID)
	if !ok {
		panic(fmt.Sprintf("unknown OpenAPI operation %q", operationID))
	}
	if operation.Unsupported {
		panic(fmt.Sprintf("unsupported OpenAPI operation %q", operationID))
	}
	if command.Metadata == nil {
		command.Metadata = make(map[string]any)
	}
	command.Metadata[operationIDMetadataKey] = operationID

	return command
}

// OperationID returns the OpenAPI operation ID bound to a CLI command.
func OperationID(command *cli.Command) (string, bool) {
	if command == nil || command.Metadata == nil {
		return "", false
	}

	operationID, ok := command.Metadata[operationIDMetadataKey].(string)
	return operationID, ok && operationID != ""
}
