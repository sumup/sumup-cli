package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

func bodyFlags(root map[string]any) []parameter {
	defs, _ := root["$defs"].(map[string]any)
	object := bodyFlagSchema(root, defs)
	if object["type"] != "object" || object["const"] != nil || object["enum"] != nil {
		return nil
	}

	properties, _ := object["properties"].(map[string]any)
	required, _ := object["required"].([]any)
	var fields []parameter
	for _, name := range slices.Sorted(maps.Keys(properties)) {
		property, _ := properties[name].(map[string]any)
		schema := bodyFlagSchema(property, defs)
		kind, _ := schema["type"].(string)
		// A flag can supply the non-null value. Explicit null still needs --body.
		if types, ok := schema["type"].([]any); ok && len(types) == 2 {
			switch {
			case types[0] == "null":
				kind, _ = types[1].(string)
			case types[1] == "null":
				kind, _ = types[0].(string)
			}
		}
		description, _ := property["description"].(string)
		if description == "" {
			description, _ = schema["description"].(string)
		}
		field := parameter{
			Name: name, Location: "body", Type: kind, Description: description,
			Required: slices.Contains(required, any(name)),
		}
		switch kind {
		case "array":
			if schema["prefixItems"] != nil || schema["enum"] != nil || schema["const"] != nil {
				continue
			}
			items, _ := schema["items"].(map[string]any)
			schema = bodyFlagSchema(items, defs)
			if schema["type"] != "string" || schema["const"] != nil {
				continue
			}
			field.ItemType = "string"
		case "string", "boolean", "integer", "number":
		default:
			continue
		}
		if schema["const"] != nil {
			continue
		}
		values, _ := schema["enum"].([]any)
		for _, value := range values {
			switch value.(type) {
			case string, json.Number, bool:
				field.Enum = append(field.Enum, fmt.Sprint(value))
			}
		}
		fields = append(fields, field)
	}
	for _, name := range required {
		if !slices.ContainsFunc(fields, func(field parameter) bool { return field.Name == name }) {
			return nil
		}
	}
	return fields
}

// Only lift plain fields. Composed schemas and references with constraints on
// both the reference and the target stay available via the complete JSON body.
func bodyFlagSchema(schema, defs map[string]any) map[string]any {
	for range len(defs) + 1 {
		if schema["readOnly"] == true || schema["writeOnly"] == true || schema["format"] == "password" || schema["format"] == "binary" {
			return nil
		}
		for _, keyword := range []string{"allOf", "anyOf", "oneOf", "not", "if", "then", "else", "dependentRequired", "dependentSchemas", "dependencies", "discriminator"} {
			if _, present := schema[keyword]; present {
				return nil
			}
		}
		ref, _ := schema["$ref"].(string)
		if ref == "" {
			return schema
		}
		for key := range schema {
			switch key {
			case "$ref", "$defs", "title", "description", "example", "examples":
			default:
				return nil
			}
		}
		name, err := referenceName(ref, "#/$defs/")
		if err != nil {
			return nil
		}
		schema, _ = defs[name].(map[string]any)
	}
	return nil
}
