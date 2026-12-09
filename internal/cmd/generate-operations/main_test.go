package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseOperationsMarksUnsupportedCheckout(t *testing.T) {
	t.Parallel()

	_, operations, err := parseOperations([]byte(`{
		"info":{"version":"1.0.0"},
		"paths":{"/checkouts/{checkout_id}":{"put":{"operationId":"ProcessCheckout","tags":["Checkouts"]}}}
	}`))

	require.NoError(t, err)
	require.Len(t, operations, 1)
	assert.Equal(t, "ProcessCheckout", operations[0].ID)
	assert.True(t, operations[0].Unsupported)
}

func TestParseOperations(t *testing.T) {
	t.Parallel()

	spec := []byte(`{
		"info":{"version":"1.2.3"},
		"security":[{"apiKey":[]},{"login":["widgets.read"]},{"login":["widgets.admin"]}],
		"components":{
			"securitySchemes":{"apiKey":{"type":"http"},"login":{"type":"oauth2"}},
			"parameters":{
				"Version":{"name":"version","in":"query","schema":{"type":"string"}}
			},
			"requestBodies":{
				"Create":{"required":true,"description":"Widget input","content":{"application/json":{"schema":{"$ref":"#/components/schemas/WidgetRequest"}}}}
			},
			"schemas":{
				"WidgetRequest":{"type":"object","properties":{"name":{"type":"string"},"children":{"type":"array","items":{"$ref":"#/components/schemas/WidgetRequest"}}}},
				"Version":{"type":"string","enum":["stable", "preview"]}
			}
		},
		"paths":{
			"/widgets/{widget_id}":{
				"parameters":[{"name":"widget_id","in":"path","required":true,"schema":{"type":"string"}},{"$ref":"#/components/parameters/Version"}],
				"post":{
					"operationId":"CreateWidget",
					"summary":"Create a widget",
					"description":"Creates one widget.",
					"tags":["Widgets"],
					"x-codegen":{"method_name":"create_widget"},
					"deprecated":true,
					"parameters":[{"name":"version","in":"query","required":true,"style":"form","explode":false,"schema":{"type":"array","items":{"$ref":"#/components/schemas/Version"}}}],
					"requestBody":{"$ref":"#/components/requestBodies/Create"},
					"responses":{"200":{"content":{"text/plain":{}}}}
				}
			}
		}
	}`)

	document, operations, err := parseOperations(spec)

	require.NoError(t, err)
	assert.Equal(t, "1.2.3", document.Info.Version)
	require.Len(t, operations, 1)
	assert.Equal(t, operation{
		ID:           "CreateWidget",
		Client:       "Widgets",
		SDKMethod:    "CreateWidget",
		HTTPMethod:   "POST",
		Path:         "/widgets/{widget_id}",
		Summary:      "Create a widget",
		Description:  "Creates one widget.",
		Deprecated:   true,
		Scopes:       [][]string{{"widgets.read"}, {"widgets.admin"}},
		TextResponse: true,
		Parameters: []parameter{
			{Name: "widget_id", Location: "path", Type: "string", Required: true},
			{Name: "version", Location: "query", Type: "array", Required: true, ItemType: "string", Enum: []string{"stable", "preview"}, Style: "form", Explode: new(false)},
		},
		RequestBody: &requestBody{
			Schema:      "WidgetRequest",
			Required:    true,
			Description: "Widget input",
			Fields:      []parameter{{Name: "name", Location: "body", Type: "string"}},
			JSONSchema:  json.RawMessage(`{"$defs":{"WidgetRequest":{"properties":{"children":{"items":{"$ref":"#/$defs/WidgetRequest"},"type":"array"},"name":{"type":"string"}},"type":"object"}},"$ref":"#/$defs/WidgetRequest"}`),
		},
	}, operations[0])
}

func TestRenderCatalog(t *testing.T) {
	t.Parallel()

	spec := []byte(`{
		"info":{"version":"1.2.3"},
		"webhooks":{
			"widgets.updated":{"post":{"operationId":"UpdateEvent","description":"Widget updated","x-object-type":"widget"}},
			"widgets.created":{"post":{"operationId":"CreateEvent","description":"Widget created","x-object-type":"widget"}}
		}
	}`)
	document, _, err := parseOperations(spec)
	require.NoError(t, err)

	generated, err := renderCatalog(document, "v4.5.6", spec, []operation{{
		ID:          "ListWidgets",
		Client:      "Widgets",
		SDKMethod:   "List",
		HTTPMethod:  "GET",
		Path:        "/widgets",
		Summary:     "List widgets",
		Description: "Returns every widget.",
	}})

	require.NoError(t, err)
	output := string(generated)
	assert.Contains(t, output, `CatalogSDKVersion     = "v4.5.6"`)
	assert.Regexp(t, `ID:\s+"ListWidgets"`, output)
	assert.Regexp(t, `SDKMethod:\s+"List"`, output)
	assert.Contains(t, output, `Description: "Returns every widget."`)
	assert.Contains(t, output, `var EventTypes = []EventType{
	{Name: "widgets.created", Description: "Widget created", ObjectType: "widget"},
	{Name: "widgets.updated", Description: "Widget updated", ObjectType: "widget"},
}`)
	assert.True(t, strings.HasSuffix(output, "}\n"))
}

func TestParseOperationWithoutMethodOverride(t *testing.T) {
	t.Parallel()

	document := openAPIDocument{}
	parsed, err := document.parseOperation("/sales", "GET", nil, &openAPIOperation{
		OperationID: "ListSalesV10",
		Tags:        []string{"Sales"},
	})

	require.NoError(t, err)
	assert.Equal(t, "ListSalesV10", parsed.SDKMethod)
}

func TestParseOperationsRejectsMissingReference(t *testing.T) {
	t.Parallel()

	_, _, err := parseOperations([]byte(`{
		"info":{"version":"1.0.0"},
		"paths":{"/widgets":{"get":{"operationId":"ListWidgets","tags":["Widgets"],"parameters":[{"$ref":"#/components/parameters/Undefined"}]}}}
	}`))

	require.ErrorContains(t, err, `operation "ListWidgets" parameters: unknown reference "#/components/parameters/Undefined"`)
}
