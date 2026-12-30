package api

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/apicommands"
	"github.com/sumup/sumup-cli/internal/app"
)

const bodyFieldsKey = "sumup.body-fields"

// BodyFields returns the request body fields exposed as flags on cmd.
func BodyFields(cmd *cli.Command) []apicommands.Parameter {
	fields, _ := cmd.Metadata[bodyFieldsKey].([]apicommands.Parameter)
	return fields
}

func availableBodyFields(body *apicommands.RequestBody, used map[string]bool) []apicommands.Parameter {
	counts := make(map[string]int, len(body.Fields))
	for _, field := range body.Fields {
		counts[ParameterName(field)]++
	}
	var fields []apicommands.Parameter
	for _, field := range body.Fields {
		name := ParameterName(field)
		if name == "" || used[name] || counts[name] > 1 {
			if field.Required {
				return nil
			}
			continue
		}
		fields = append(fields, field)
	}
	return fields
}

func requestBody(cmd *cli.Command, operation apicommands.Operation, fields []apicommands.Parameter) ([]byte, error) {
	if operation.RequestBody == nil {
		return nil, nil
	}
	if cmd.IsSet("body") {
		for _, field := range fields {
			name := ParameterName(field)
			if cmd.IsSet(name) {
				return nil, fmt.Errorf("cannot combine --body with --%s", name)
			}
		}
		return readBody(cmd.Root().Reader, cmd.String("body"))
	}
	hasInput := false
	for _, field := range fields {
		hasInput = hasInput || cmd.IsSet(ParameterName(field))
	}
	if !hasInput {
		if operation.RequestBody.Required {
			return nil, errors.New("provide individual body flags or use --body")
		}
		return nil, nil
	}
	if len(fields) == 0 {
		return nil, errors.New("provide a JSON request with --body")
	}

	body := make(map[string]any, len(fields))
	for _, field := range fields {
		name := ParameterName(field)
		if name == "merchant-code" && (field.Required || cmd.IsSet(name)) {
			code, err := app.GetMerchantCode(cmd, name)
			if err != nil {
				return nil, err
			}
			body[field.Name] = code
			continue
		}
		if !cmd.IsSet(name) {
			if field.Required {
				return nil, fmt.Errorf("provide --%s or use --body", name)
			}
			continue
		}
		values, err := parameterValues(cmd, field, name)
		if err != nil {
			return nil, err
		}
		switch field.Type {
		case "array":
			body[field.Name] = values
		case "string":
			body[field.Name] = values[0]
		default:
			body[field.Name] = json.RawMessage(values[0])
		}
	}
	return json.Marshal(body)
}
