package codesamples

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const sdkModule = "github.com/sumup/sumup-go"

type openAPIDocument struct {
	Info struct {
		Version string `json:"version"`
	} `json:"info"`
	Paths      map[string]*pathItem `json:"paths"`
	Components struct {
		Schemas    map[string]*specSchema `json:"schemas"`
		Parameters map[string]*parameter  `json:"parameters"`
	} `json:"components"`
}

type pathItem struct {
	Parameters []parameter `json:"parameters"`
	Delete     *operation  `json:"delete"`
	Get        *operation  `json:"get"`
	Patch      *operation  `json:"patch"`
	Post       *operation  `json:"post"`
	Put        *operation  `json:"put"`
}

type operation struct {
	ID          string       `json:"operationId"`
	Parameters  []parameter  `json:"parameters"`
	RequestBody *requestBody `json:"requestBody"`
}

type requestBody struct {
	Content map[string]*mediaType `json:"content"`
}

type mediaType struct {
	Schema   *specSchema              `json:"schema"`
	Example  json.RawMessage          `json:"example"`
	Examples map[string]*namedExample `json:"examples"`
}

type namedExample struct {
	Summary     string          `json:"summary"`
	Description string          `json:"description"`
	Value       json.RawMessage `json:"value"`
}

type parameter struct {
	Ref      string                   `json:"$ref"`
	Name     string                   `json:"name"`
	Location string                   `json:"in"`
	Example  json.RawMessage          `json:"example"`
	Examples map[string]*namedExample `json:"examples"`
	Schema   *specSchema              `json:"schema"`
}

type specSchema struct {
	Ref        string                 `json:"$ref"`
	Type       json.RawMessage        `json:"type"`
	Format     string                 `json:"format"`
	Example    json.RawMessage        `json:"example"`
	Examples   []json.RawMessage      `json:"examples"`
	Default    json.RawMessage        `json:"default"`
	Enum       []json.RawMessage      `json:"enum"`
	Properties map[string]*specSchema `json:"properties"`
	Required   []string               `json:"required"`
	Items      *specSchema            `json:"items"`
	AllOf      []*specSchema          `json:"allOf"`
	OneOf      []*specSchema          `json:"oneOf"`
	AnyOf      []*specSchema          `json:"anyOf"`
}

type moduleInfo struct {
	Path    string
	Version string
	Dir     string
	Replace *moduleInfo
}

type operationExample struct {
	name         string
	summary      string
	description  string
	body         any
	bodyProvided bool
	parameters   []*parameter
}

func loadPinnedSpec() (*openAPIDocument, error) {
	path, err := pinnedSpecPath()
	if err != nil {
		return nil, err
	}
	return parseSpecFile(path)
}

func pinnedSpecPath() (string, error) {
	command := exec.Command("go", "list", "-m", "-json", sdkModule)
	output, err := command.Output()
	if err != nil {
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			return "", fmt.Errorf("resolve pinned SDK module: %s", strings.TrimSpace(string(exitErr.Stderr)))
		}
		return "", fmt.Errorf("resolve pinned SDK module: %w", err)
	}

	var module moduleInfo
	if err := json.Unmarshal(output, &module); err != nil {
		return "", fmt.Errorf("decode pinned SDK module: %w", err)
	}
	moduleDir := module.Dir
	if module.Replace != nil {
		moduleDir = module.Replace.Dir
	}
	if moduleDir == "" {
		return "", errors.New("pinned SDK module has no resolved directory")
	}

	return filepath.Join(moduleDir, "openapi.json"), nil
}

func parseSpecFile(path string) (*openAPIDocument, error) {
	spec, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read OpenAPI document: %w", err)
	}
	return parseSpec(spec)
}

func parseSpec(spec []byte) (*openAPIDocument, error) {
	var document openAPIDocument
	if err := json.Unmarshal(spec, &document); err != nil {
		return nil, fmt.Errorf("decode OpenAPI document: %w", err)
	}
	return &document, nil
}

func (document *openAPIDocument) examplesFor(httpMethod, apiPath string) []operationExample {
	item := document.Paths[apiPath]
	if item == nil {
		return []operationExample{{}}
	}

	source := item.operation(httpMethod)
	parameters := document.resolveParameters(append(slices.Clone(item.Parameters), operationParameters(source)...))
	example := operationExample{parameters: parameters}
	if source == nil || source.RequestBody == nil {
		return []operationExample{example}
	}

	mediaType := source.RequestBody.Content["application/json"]
	if mediaType == nil {
		return []operationExample{example}
	}

	if len(mediaType.Examples) > 0 {
		examples := make([]operationExample, 0, len(mediaType.Examples))
		for _, name := range slices.Sorted(maps.Keys(mediaType.Examples)) {
			named := mediaType.Examples[name]
			if named == nil {
				continue
			}
			value, provided := decodeRaw(named.Value)
			if !provided {
				continue
			}
			variant := example
			variant.name = name
			variant.summary = strings.TrimSpace(named.Summary)
			variant.description = strings.TrimSpace(named.Description)
			variant.body, variant.bodyProvided = value, true
			examples = append(examples, variant)
		}
		if len(examples) > 0 {
			return examples
		}
	}

	if value, provided := decodeRaw(mediaType.Example); provided {
		example.body, example.bodyProvided = value, true
		return []operationExample{example}
	}
	if value, provided := document.schemaExample(mediaType.Schema, nil); provided {
		// The pinned spec wraps these two alternatives in a single labeled example.
		if source.ID == "UpdateMerchantMember" {
			if alternatives, ok := value.(map[string]any); ok {
				if body, ok := alternatives["Update member's role"]; ok {
					value = body
				}
			}
		}
		example.body, example.bodyProvided = value, true
		return []operationExample{example}
	}
	if body := document.objectFromSchema(mediaType.Schema, nil); body != nil {
		example.body = body
	}
	return []operationExample{example}
}

func (item *pathItem) operation(httpMethod string) *operation {
	if item == nil {
		return nil
	}
	switch strings.ToUpper(httpMethod) {
	case "DELETE":
		return item.Delete
	case "GET":
		return item.Get
	case "PATCH":
		return item.Patch
	case "POST":
		return item.Post
	case "PUT":
		return item.Put
	default:
		return nil
	}
}

func operationParameters(source *operation) []parameter {
	if source == nil {
		return nil
	}
	return source.Parameters
}

func (document *openAPIDocument) resolveParameters(parameters []parameter) []*parameter {
	resolved := make([]*parameter, 0, len(parameters))
	for i := range parameters {
		parameter := document.resolveParameter(&parameters[i], nil)
		if parameter != nil {
			resolved = append(resolved, parameter)
		}
	}
	return resolved
}

func (document *openAPIDocument) resolveParameter(parameter *parameter, seen map[string]struct{}) *parameter {
	if parameter == nil {
		return nil
	}
	if parameter.Ref == "" {
		return parameter
	}
	name := componentName(parameter.Ref)
	if name == "" || document.Components.Parameters == nil {
		return parameter
	}
	if seen == nil {
		seen = make(map[string]struct{})
	}
	if _, ok := seen[parameter.Ref]; ok {
		return parameter
	}
	seen[parameter.Ref] = struct{}{}
	target, ok := document.Components.Parameters[name]
	if !ok {
		return parameter
	}
	return document.resolveParameter(target, seen)
}

func (document *openAPIDocument) resolveSchema(schema *specSchema, seen map[string]struct{}) *specSchema {
	if schema == nil {
		return nil
	}
	if schema.Ref == "" {
		return schema
	}
	name := componentName(schema.Ref)
	if name == "" || document.Components.Schemas == nil {
		return schema
	}
	if seen == nil {
		seen = make(map[string]struct{})
	}
	if _, ok := seen[schema.Ref]; ok {
		return schema
	}
	seen[schema.Ref] = struct{}{}
	target, ok := document.Components.Schemas[name]
	if !ok {
		return schema
	}
	return document.resolveSchema(target, seen)
}

func (document *openAPIDocument) schemaExample(schema *specSchema, seen map[*specSchema]bool) (any, bool) {
	schema = document.resolveSchema(schema, nil)
	if schema == nil || seen[schema] {
		return nil, false
	}
	if seen == nil {
		seen = make(map[*specSchema]bool)
	}
	seen[schema] = true
	defer delete(seen, schema)
	if value, ok := decodeRaw(schema.Example); ok {
		return value, true
	}
	for _, example := range schema.Examples {
		if value, ok := decodeRaw(example); ok {
			return value, true
		}
	}
	if value, ok := decodeRaw(schema.Default); ok {
		return value, true
	}
	if len(schema.Enum) > 0 {
		return decodeRaw(schema.Enum[0])
	}
	for _, candidate := range slices.Concat(schema.AllOf, schema.OneOf, schema.AnyOf) {
		if value, ok := document.schemaExample(candidate, seen); ok {
			return value, true
		}
	}
	return nil, false
}

func (document *openAPIDocument) schemaFallback(schema *specSchema) any {
	schema = document.resolveSchema(schema, nil)
	if schema == nil {
		return nil
	}
	if value, ok := document.schemaExample(schema, nil); ok {
		return value
	}
	types := schema.types()
	switch {
	case slices.Contains(types, "string"):
		switch schema.Format {
		case "date-time":
			return "2025-01-01T00:00:00Z"
		case "date":
			return "2025-01-01"
		case "time":
			return "12:00:00"
		case "email":
			return "developer@example.com"
		case "uri", "url":
			return "https://example.com"
		case "uuid":
			return "00000000-0000-4000-8000-000000000000"
		case "hostname":
			return "example.com"
		case "password":
			return "secret"
		default:
			return "string"
		}
	case slices.Contains(types, "integer"):
		return 1
	case slices.Contains(types, "number"):
		return 1.0
	case slices.Contains(types, "boolean"):
		return true
	case slices.Contains(types, "array"):
		if item, ok := document.schemaExample(schema.Items, nil); ok {
			return []any{item}
		}
		if fallback := document.schemaFallback(schema.Items); fallback != nil {
			return []any{fallback}
		}
	}
	return nil
}

func (schema *specSchema) types() []string {
	if schema == nil || len(schema.Type) == 0 {
		return nil
	}
	var value any
	if err := json.Unmarshal(schema.Type, &value); err != nil {
		return nil
	}
	switch typed := value.(type) {
	case string:
		return []string{typed}
	case []any:
		types := make([]string, 0, len(typed))
		for _, item := range typed {
			text, ok := item.(string)
			if ok {
				types = append(types, text)
			}
		}
		return types
	default:
		return nil
	}
}

func (document *openAPIDocument) objectFromSchema(schema *specSchema, seen map[*specSchema]bool) map[string]any {
	schema = document.resolveSchema(schema, nil)
	if schema == nil || seen[schema] {
		return nil
	}
	if seen == nil {
		seen = make(map[*specSchema]bool)
	}
	seen[schema] = true
	defer delete(seen, schema)

	if value, ok := document.schemaExample(schema, nil); ok {
		object, _ := value.(map[string]any)
		return object
	}
	result := make(map[string]any)
	for _, candidate := range schema.AllOf {
		maps.Copy(result, document.objectFromSchema(candidate, seen))
	}
	for name, property := range schema.Properties {
		if value, ok := document.schemaExample(property, nil); ok {
			result[name] = value
		} else if nested := document.objectFromSchema(property, seen); nested != nil {
			result[name] = nested
		} else if slices.Contains(schema.Required, name) {
			if value := document.schemaFallback(property); value != nil {
				result[name] = value
			}
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func (example operationExample) parameter(name, location string) *parameter {
	for i := len(example.parameters) - 1; i >= 0; i-- {
		parameter := example.parameters[i]
		if parameter.Name == name && parameter.Location == location {
			return parameter
		}
	}
	return nil
}

func (document *openAPIDocument) parameterExample(parameter *parameter) (any, bool) {
	if parameter == nil {
		return nil, false
	}
	if value, ok := decodeRaw(parameter.Example); ok {
		return value, true
	}
	if parameter.Examples != nil {
		for _, exampleName := range slices.Sorted(maps.Keys(parameter.Examples)) {
			named := parameter.Examples[exampleName]
			if named == nil {
				continue
			}
			if value, ok := decodeRaw(named.Value); ok {
				return value, true
			}
		}
	}
	return document.schemaExample(parameter.Schema, nil)
}

func decodeRaw(raw json.RawMessage) (any, bool) {
	if len(raw) == 0 {
		return nil, false
	}
	var value any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return nil, false
	}
	return value, true
}

func componentName(ref string) string {
	parts := strings.Split(ref, "/")
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}
