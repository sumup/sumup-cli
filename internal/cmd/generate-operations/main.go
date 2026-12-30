package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"maps"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/sumup/sumup-cli/internal/openapi"
)

var unsupportedOperationIDs = map[string]struct{}{
	// Processing raw payment instruments is deliberately not exposed by the CLI.
	"ProcessCheckout": {},
}

type openAPIDocument struct {
	Info struct {
		Version string `json:"version"`
	} `json:"info"`
	Webhooks   map[string]pathItem   `json:"webhooks"`
	Paths      map[string]pathItem   `json:"paths"`
	Tags       []openAPITag          `json:"tags"`
	TagGroups  []openAPITagGroup     `json:"x-tagGroups"`
	Security   []securityRequirement `json:"security"`
	Components struct {
		Parameters      map[string]json.RawMessage `json:"parameters"`
		RequestBodies   map[string]json.RawMessage `json:"requestBodies"`
		Responses       map[string]json.RawMessage `json:"responses"`
		Schemas         map[string]json.RawMessage `json:"schemas"`
		SecuritySchemes map[string]struct {
			Type string `json:"type"`
		} `json:"securitySchemes"`
	} `json:"components"`
}

type pathItem struct {
	Parameters []json.RawMessage `json:"parameters"`
	Delete     *openAPIOperation `json:"delete"`
	Get        *openAPIOperation `json:"get"`
	Head       *openAPIOperation `json:"head"`
	Options    *openAPIOperation `json:"options"`
	Patch      *openAPIOperation `json:"patch"`
	Post       *openAPIOperation `json:"post"`
	Put        *openAPIOperation `json:"put"`
	Trace      *openAPIOperation `json:"trace"`
}

type securityRequirement map[string][]string

type openAPIOperation struct {
	OperationID string                     `json:"operationId"`
	ObjectType  string                     `json:"x-object-type"`
	Summary     string                     `json:"summary"`
	Description string                     `json:"description"`
	Tags        []string                   `json:"tags"`
	Parameters  []json.RawMessage          `json:"parameters"`
	RequestBody json.RawMessage            `json:"requestBody"`
	Responses   map[string]json.RawMessage `json:"responses"`
	Security    []securityRequirement      `json:"security"`
	Deprecated  bool                       `json:"deprecated"`
	Codegen     struct {
		MethodName string `json:"method_name"`
	} `json:"x-codegen"`
}

type openAPIParameter struct {
	Name        string          `json:"name"`
	Location    string          `json:"in"`
	Description string          `json:"description"`
	Required    bool            `json:"required"`
	Schema      json.RawMessage `json:"schema"`
	Style       string          `json:"style"`
	Explode     *bool           `json:"explode"`
}

type openAPIRequestBody struct {
	Description string `json:"description"`
	Required    bool   `json:"required"`
	Content     map[string]struct {
		Schema   json.RawMessage `json:"schema"`
		Examples map[string]struct {
			Value json.RawMessage `json:"value"`
		} `json:"examples"`
	} `json:"content"`
}

type openAPISchema struct {
	Type   string            `json:"type"`
	Format string            `json:"format"`
	Enum   []json.RawMessage `json:"enum"`
	Items  json.RawMessage   `json:"items"`
}

type operation struct {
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
	Parameters   []parameter
	RequestBody  *requestBody
}

type parameter struct {
	Name        string
	Location    string
	Description string
	Type        string
	Format      string
	Required    bool
	Enum        []string
	ItemType    string
	Style       string
	Explode     *bool
}

type requestBody struct {
	Schema      string
	Required    bool
	Description string
	JSONSchema  json.RawMessage
	Fields      []parameter
}

func main() {
	var outputPath string
	var specPath string
	flag.StringVar(&outputPath, "out", "catalog.gen.go", "generated Go output path")
	flag.StringVar(&specPath, "spec", "", "OpenAPI document path; defaults to the pinned public snapshot")
	flag.Parse()

	if err := run(outputPath, specPath); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "generate operations: %v\n", err)
		os.Exit(1)
	}
}

func run(outputPath, specPath string) error {
	spec, err := openapi.Read(specPath)
	if err != nil {
		return err
	}
	source := "local OpenAPI file"
	if specPath == "" {
		source = "sumup/sumup-openapi@" + openapi.Revision
	}
	document, operations, err := parseOperations(spec)
	if err != nil {
		return err
	}

	generated, err := renderCatalog(document, source, spec, operations)
	if err != nil {
		return err
	}
	if err := os.WriteFile(outputPath, generated, 0o644); err != nil {
		return fmt.Errorf("write generated catalog: %w", err)
	}

	return nil
}

func parseOperations(spec []byte) (*openAPIDocument, []operation, error) {
	var document openAPIDocument
	if err := json.Unmarshal(spec, &document); err != nil {
		return nil, nil, fmt.Errorf("decode OpenAPI document: %w", err)
	}
	if document.Info.Version == "" {
		return nil, nil, errors.New("OpenAPI document has no info.version")
	}

	operations := make([]operation, 0)
	seenOperations := make(map[string]bool)
	for _, path := range slices.Sorted(maps.Keys(document.Paths)) {
		item := document.Paths[path]
		for _, candidate := range []struct {
			method    string
			operation *openAPIOperation
		}{
			{method: http.MethodDelete, operation: item.Delete},
			{method: http.MethodGet, operation: item.Get},
			{method: http.MethodHead, operation: item.Head},
			{method: http.MethodOptions, operation: item.Options},
			{method: http.MethodPatch, operation: item.Patch},
			{method: http.MethodPost, operation: item.Post},
			{method: http.MethodPut, operation: item.Put},
			{method: http.MethodTrace, operation: item.Trace},
		} {
			if candidate.operation == nil {
				continue
			}

			parsed, err := document.parseOperation(path, candidate.method, item.Parameters, candidate.operation)
			if err != nil {
				return nil, nil, err
			}
			if seenOperations[parsed.ID] {
				return nil, nil, fmt.Errorf("duplicate operationId %q", parsed.ID)
			}
			seenOperations[parsed.ID] = true
			operations = append(operations, parsed)
		}
	}

	if err := setCommandPaths(&document, operations); err != nil {
		return nil, nil, err
	}

	slices.SortFunc(operations, func(a, b operation) int {
		if result := strings.Compare(a.Resource, b.Resource); result != 0 {
			return result
		}
		if result := strings.Compare(a.MethodName, b.MethodName); result != 0 {
			return result
		}
		return strings.Compare(a.ID, b.ID)
	})

	return &document, operations, nil
}

func (document *openAPIDocument) parseOperation(path, httpMethod string, pathParameters []json.RawMessage, source *openAPIOperation) (operation, error) {
	if source.OperationID == "" {
		return operation{}, fmt.Errorf("%s %s has no operationId", httpMethod, path)
	}
	if len(source.Tags) != 1 || source.Tags[0] == "" {
		return operation{}, fmt.Errorf("operation %q must have exactly one tag", source.OperationID)
	}
	methodName := source.Codegen.MethodName
	if methodName == "" {
		methodName = source.OperationID
	}

	result := operation{
		ID:          source.OperationID,
		Resource:    source.Tags[0],
		MethodName:  upperCamel(methodName),
		HTTPMethod:  httpMethod,
		Path:        path,
		Summary:     strings.TrimSpace(source.Summary),
		Description: strings.TrimSpace(source.Description),
		Deprecated:  source.Deprecated,
		Scopes:      document.oauthScopes(source.Security),
	}
	_, result.Unsupported = unsupportedOperationIDs[source.OperationID]

	parameters, err := document.parseParameters(pathParameters, source.Parameters)
	if err != nil {
		return operation{}, fmt.Errorf("operation %q parameters: %w", source.OperationID, err)
	}
	result.Parameters = parameters
	result.TextResponse, err = document.hasTextResponse(source.Responses)
	if err != nil {
		return operation{}, fmt.Errorf("operation %q responses: %w", source.OperationID, err)
	}

	if len(source.RequestBody) > 0 {
		body, err := document.parseRequestBody(source.RequestBody)
		if err != nil {
			return operation{}, fmt.Errorf("operation %q request body: %w", source.OperationID, err)
		}
		result.RequestBody = &body
	}

	return result, nil
}

func (document *openAPIDocument) oauthScopes(security []securityRequirement) [][]string {
	if security == nil {
		security = document.Security
	}
	var alternatives [][]string
	for _, requirement := range security {
		var scopes []string
		for _, name := range slices.Sorted(maps.Keys(requirement)) {
			if document.Components.SecuritySchemes[name].Type == "oauth2" {
				if scopes == nil {
					scopes = []string{}
				}
				scopes = append(scopes, requirement[name]...)
			}
		}
		if scopes != nil {
			alternatives = append(alternatives, scopes)
		}
	}
	return alternatives
}

func upperCamel(value string) string {
	parts := strings.FieldsFunc(value, func(r rune) bool {
		return r == '_' || r == '-' || r == '.' || r == ' '
	})
	var result strings.Builder
	for _, part := range parts {
		if part == "" {
			continue
		}
		result.WriteString(strings.ToUpper(part[:1]))
		result.WriteString(part[1:])
	}
	return result.String()
}

func renderCatalog(document *openAPIDocument, source string, spec []byte, operations []operation) ([]byte, error) {
	hash := sha256.Sum256(spec)
	var output bytes.Buffer
	fmt.Fprintf(&output, "// Code generated by generate-operations from %s. DO NOT EDIT.\n", source)
	fmt.Fprintf(&output, "// OpenAPI SHA-256: %s\n\n", hex.EncodeToString(hash[:]))
	output.WriteString("package apicommands\n\n")
	output.WriteString("const (\n")
	fmt.Fprintf(&output, "\tCatalogOpenAPIVersion = %q\n", document.Info.Version)
	fmt.Fprintf(&output, "\tCatalogSpecSHA256 = %q\n", hex.EncodeToString(hash[:]))
	output.WriteString(")\n\n")
	output.WriteString("var Operations = []Operation{\n")
	for _, operation := range operations {
		output.WriteString("\t{\n")
		fmt.Fprintf(&output, "\t\tID: %q,\n", operation.ID)
		fmt.Fprintf(&output, "\t\tResource: %q,\n", operation.Resource)
		fmt.Fprintf(&output, "\t\tMethodName: %q,\n", operation.MethodName)
		if len(operation.CommandPath) > 0 {
			fmt.Fprintf(&output, "\t\tCommandPath: %#v,\n", operation.CommandPath)
		}
		fmt.Fprintf(&output, "\t\tHTTPMethod: %q,\n", operation.HTTPMethod)
		fmt.Fprintf(&output, "\t\tPath: %q,\n", operation.Path)
		fmt.Fprintf(&output, "\t\tSummary: %q,\n", operation.Summary)
		fmt.Fprintf(&output, "\t\tDescription: %q,\n", operation.Description)
		if operation.Unsupported {
			output.WriteString("\t\tUnsupported: true,\n")
		}
		if operation.Deprecated {
			output.WriteString("\t\tDeprecated: true,\n")
		}
		if len(operation.Scopes) > 0 {
			fmt.Fprintf(&output, "\t\tScopes: %#v,\n", operation.Scopes)
		}
		if operation.TextResponse {
			output.WriteString("\t\tTextResponse: true,\n")
		}
		if len(operation.Parameters) > 0 {
			output.WriteString("\t\tParameters: ")
			renderParameters(&output, operation.Parameters)
			output.WriteString(",\n")
		}
		if operation.RequestBody != nil {
			body := operation.RequestBody
			fmt.Fprintf(&output, "\t\tRequestBody: &RequestBody{Schema: %q, Required: %t, Description: %q", body.Schema, body.Required, body.Description)
			if len(body.JSONSchema) > 0 {
				fmt.Fprintf(&output, ", JSONSchema: []byte(%q)", body.JSONSchema)
			}
			if len(body.Fields) > 0 {
				output.WriteString(", Fields: ")
				renderParameters(&output, body.Fields)
				output.WriteString(",")
			}
			output.WriteString("},\n")
		}
		output.WriteString("\t},\n")
	}
	output.WriteString("}\n")

	output.WriteString("\nvar EventTypes = []EventType{\n")
	for _, name := range slices.Sorted(maps.Keys(document.Webhooks)) {
		webhook := document.Webhooks[name].Post
		if webhook == nil {
			continue
		}
		object, err := document.exampleObject(name, webhook.RequestBody)
		if err != nil {
			return nil, fmt.Errorf("read example for %s: %w", name, err)
		}
		fmt.Fprintf(&output, "\t{Name: %q, Description: %q, ObjectType: %q", name, strings.TrimSpace(webhook.Description), webhook.ObjectType)
		if len(object) > 0 {
			fmt.Fprintf(&output, ", ExampleObject: []byte(%q)", object)
		}
		output.WriteString("},\n")
	}
	output.WriteString("}\n")

	formatted, err := format.Source(output.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format generated catalog: %w", err)
	}
	return formatted, nil
}

func renderParameters(output *bytes.Buffer, parameters []parameter) {
	output.WriteString("[]Parameter{\n")
	for _, parameter := range parameters {
		fmt.Fprintf(output, "\t\t\t{Name: %q, Location: %q, Description: %q, Type: %q, Format: %q, Required: %t",
			parameter.Name, parameter.Location, parameter.Description, parameter.Type, parameter.Format, parameter.Required)
		if len(parameter.Enum) > 0 {
			fmt.Fprintf(output, ", Enum: %#v", parameter.Enum)
		}
		if parameter.ItemType != "" {
			fmt.Fprintf(output, ", ItemType: %q", parameter.ItemType)
		}
		if parameter.Style != "" {
			fmt.Fprintf(output, ", Style: %q", parameter.Style)
		}
		if parameter.Explode != nil {
			fmt.Fprintf(output, ", Explode: new(%t)", *parameter.Explode)
		}
		output.WriteString("},\n")
	}
	output.WriteString("}")
}

// Keep only the resource reference. Each trigger gets a fresh ID and timestamp.
func (document *openAPIDocument) exampleObject(name string, raw json.RawMessage) ([]byte, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	body, err := decodeReference[openAPIRequestBody](raw, "#/components/requestBodies/", document.Components.RequestBodies)
	if err != nil {
		return nil, err
	}
	examples := body.Content["application/json"].Examples
	for _, key := range slices.Sorted(maps.Keys(examples)) {
		value := examples[key].Value
		if len(value) == 0 {
			continue
		}
		var event struct {
			Type   string
			Object map[string]json.RawMessage
		}
		if err := json.Unmarshal(value, &event); err != nil {
			return nil, err
		}
		if event.Type != name || event.Object == nil {
			return nil, fmt.Errorf("invalid event example %q", key)
		}
		return json.Marshal(event.Object)
	}
	return nil, nil
}
