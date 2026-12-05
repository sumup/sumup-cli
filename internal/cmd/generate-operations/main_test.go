package main

import (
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
		"paths":{
			"/widgets/{widget_id}":{
				"parameters":[{"name":"widget_id","in":"path","required":true,"schema":{"type":"string"}}],
				"post":{
					"operationId":"CreateWidget",
					"summary":"Create a widget",
					"description":"Creates one widget.",
					"tags":["Widgets"],
					"x-codegen":{"method_name":"create_widget"},
					"parameters":[{"name":"version","in":"query","schema":{"type":"string"}}],
					"requestBody":{"required":true,"content":{"application/json":{"schema":{"$ref":"#/components/schemas/WidgetRequest"}}}}
				}
			}
		}
	}`)

	document, operations, err := parseOperations(spec)

	require.NoError(t, err)
	assert.Equal(t, "1.2.3", document.Info.Version)
	require.Len(t, operations, 1)
	assert.Equal(t, operation{
		ID:          "CreateWidget",
		Client:      "Widgets",
		SDKMethod:   "CreateWidget",
		HTTPMethod:  "POST",
		Path:        "/widgets/{widget_id}",
		Summary:     "Create a widget",
		Description: "Creates one widget.",
		Parameters: []parameter{
			{Name: "widget_id", Location: "path", Type: "string", Required: true},
			{Name: "version", Location: "query", Type: "string"},
		},
		RequestBody: &requestBody{Schema: "WidgetRequest", Required: true},
	}, operations[0])
}

func TestRenderCatalog(t *testing.T) {
	t.Parallel()

	generated, err := renderCatalog("1.2.3", "v4.5.6", []byte("spec"), []operation{{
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
	assert.True(t, strings.HasSuffix(output, "}\n"))
}

func TestParseOperationWithoutMethodOverride(t *testing.T) {
	t.Parallel()

	parsed, err := parseOperation("/sales", "GET", nil, &openAPIOperation{
		OperationID: "ListSalesV10",
		Tags:        []string{"Sales"},
	})

	require.NoError(t, err)
	assert.Equal(t, "ListSalesV10", parsed.SDKMethod)
}
