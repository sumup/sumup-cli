package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

func (document *openAPIDocument) parseParameters(pathParameters, operationParameters []json.RawMessage) ([]parameter, error) {
	type key struct{ location, name string }
	indices := make(map[key]int)
	var parameters []parameter
	for _, raw := range slices.Concat(pathParameters, operationParameters) {
		source, err := decodeReference[openAPIParameter](raw, "#/components/parameters/", document.Components.Parameters)
		if err != nil {
			return nil, err
		}
		if source.Name == "" || source.Location == "" {
			return nil, fmt.Errorf("parameter is missing its name or location")
		}
		if len(source.Schema) == 0 {
			return nil, fmt.Errorf("parameter %q has no schema", source.Name)
		}

		schema, err := decodeReference[openAPISchema](source.Schema, schemaPrefix, document.Components.Schemas)
		if err != nil {
			return nil, fmt.Errorf("%s parameter %q: %w", source.Location, source.Name, err)
		}
		result := parameter{
			Name:        source.Name,
			Location:    source.Location,
			Description: strings.TrimSpace(source.Description),
			Type:        schema.Type,
			Format:      schema.Format,
			Required:    source.Required,
			Style:       source.Style,
			Explode:     source.Explode,
		}
		if source.Location == "path" {
			result.Required = true
		}
		if schema.Type == "array" {
			schema, err = decodeReference[openAPISchema](schema.Items, schemaPrefix, document.Components.Schemas)
			if err != nil {
				return nil, fmt.Errorf("array parameter %q items: %w", source.Name, err)
			}
			result.ItemType = schema.Type
		}
		switch schema.Type {
		case "string", "boolean", "integer", "number":
		default:
			return nil, fmt.Errorf("unsupported %s parameter %q type %q", source.Location, source.Name, schema.Type)
		}
		for _, rawValue := range schema.Enum {
			value := string(rawValue)
			if schema.Type == "string" {
				if err := json.Unmarshal(rawValue, &value); err != nil {
					return nil, fmt.Errorf("parameter %q enum: %w", source.Name, err)
				}
			}
			result.Enum = append(result.Enum, value)
		}

		id := key{result.Location, result.Name}
		if index, exists := indices[id]; exists {
			parameters[index] = result
		} else {
			indices[id] = len(parameters)
			parameters = append(parameters, result)
		}
	}
	return parameters, nil
}

func (document *openAPIDocument) parseRequestBody(raw json.RawMessage) (requestBody, error) {
	body, err := decodeReference[openAPIRequestBody](raw, "#/components/requestBodies/", document.Components.RequestBodies)
	if err != nil {
		return requestBody{}, err
	}
	media, ok := body.Content["application/json"]
	if !ok {
		return requestBody{}, fmt.Errorf("unsupported media types %q", slices.Sorted(maps.Keys(body.Content)))
	}

	result := requestBody{Required: body.Required, Description: strings.TrimSpace(body.Description)}
	if len(media.Schema) == 0 {
		return result, nil
	}

	root, err := decodeSchema(media.Schema)
	if err != nil {
		return requestBody{}, err
	}
	if shape, ok := root.(map[string]any); ok {
		if ref, ok := shape["$ref"].(string); ok {
			result.Schema, err = referenceName(ref, schemaPrefix)
			if err != nil {
				return requestBody{}, err
			}
		} else {
			result.Schema, _ = shape["type"].(string)
		}
		defs := make(map[string]any)
		if err := document.bundleSchema(shape, defs); err != nil {
			return requestBody{}, err
		}
		if len(defs) > 0 {
			originalDefs, _ := shape["$defs"].(map[string]any)
			for _, name := range slices.Sorted(maps.Keys(originalDefs)) {
				if _, exists := defs[name]; exists {
					return requestBody{}, fmt.Errorf("schema component conflicts with existing $defs entry %q", name)
				}
				defs[name] = originalDefs[name]
			}
			shape["$defs"] = defs
		}
	}
	if shape, ok := root.(map[string]any); ok {
		result.Fields = bodyFlags(shape)
	}
	result.JSONSchema, err = json.Marshal(root)
	return result, err
}

const schemaPrefix = "#/components/schemas/"

// decodeSchema preserves large numbers in examples and validation constraints.
func decodeSchema(raw json.RawMessage) (any, error) {
	var shape any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	err := decoder.Decode(&shape)
	return shape, err
}

func (document *openAPIDocument) bundleSchema(schema any, defs map[string]any) error {
	shape, ok := schema.(map[string]any)
	if !ok {
		return nil
	}
	if ref, ok := shape["$ref"].(string); ok && !strings.HasPrefix(ref, "#/$defs/") {
		name, err := referenceName(ref, schemaPrefix)
		if err != nil {
			return err
		}
		shape["$ref"] = "#/$defs/" + strings.TrimPrefix(ref, schemaPrefix)
		if _, exists := defs[name]; !exists {
			raw, ok := document.Components.Schemas[name]
			if !ok {
				return fmt.Errorf("unknown schema reference %q", ref)
			}
			target, err := decodeSchema(raw)
			if err != nil {
				return fmt.Errorf("schema %q: %w", name, err)
			}
			defs[name] = target
			if err := document.bundleSchema(target, defs); err != nil {
				return err
			}
		}
	}

	// Follow JSON Schema's subschema keywords without interpreting example data.
	for _, keyword := range []string{"properties", "patternProperties", "dependentSchemas", "$defs"} {
		children, _ := shape[keyword].(map[string]any)
		for _, name := range slices.Sorted(maps.Keys(children)) {
			if err := document.bundleSchema(children[name], defs); err != nil {
				return err
			}
		}
	}
	for _, keyword := range []string{"allOf", "anyOf", "oneOf", "prefixItems"} {
		children, _ := shape[keyword].([]any)
		for _, child := range children {
			if err := document.bundleSchema(child, defs); err != nil {
				return err
			}
		}
	}
	for _, keyword := range []string{"items", "additionalProperties", "contains", "propertyNames", "not", "if", "then", "else", "unevaluatedItems", "unevaluatedProperties"} {
		if err := document.bundleSchema(shape[keyword], defs); err != nil {
			return err
		}
	}
	return nil
}

func decodeReference[T any](raw json.RawMessage, prefix string, components map[string]json.RawMessage) (T, error) {
	var result T
	seen := make(map[string]bool)
	for {
		var reference struct {
			Ref string `json:"$ref"`
		}
		if err := json.Unmarshal(raw, &reference); err != nil {
			return result, err
		}
		if reference.Ref == "" {
			err := json.Unmarshal(raw, &result)
			return result, err
		}
		name, err := referenceName(reference.Ref, prefix)
		if err != nil {
			return result, err
		}
		if seen[name] {
			return result, fmt.Errorf("cyclic reference %q", reference.Ref)
		}
		seen[name] = true
		var ok bool
		raw, ok = components[name]
		if !ok {
			return result, fmt.Errorf("unknown reference %q", reference.Ref)
		}
	}
}

func referenceName(ref, prefix string) (string, error) {
	name, ok := strings.CutPrefix(ref, prefix)
	if !ok || name == "" || strings.Contains(name, "/") {
		return "", fmt.Errorf("unsupported reference %q", ref)
	}
	return strings.NewReplacer("~1", "/", "~0", "~").Replace(name), nil
}

func (document *openAPIDocument) hasTextResponse(responses map[string]json.RawMessage) (bool, error) {
	type response struct {
		Content map[string]json.RawMessage `json:"content"`
	}
	for _, code := range slices.Sorted(maps.Keys(responses)) {
		if !strings.HasPrefix(code, "2") {
			continue
		}
		result, err := decodeReference[response](responses[code], "#/components/responses/", document.Components.Responses)
		if err != nil {
			return false, err
		}
		if _, ok := result.Content["text/plain"]; ok {
			return true, nil
		}
	}
	return false, nil
}
