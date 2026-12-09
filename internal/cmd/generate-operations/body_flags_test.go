package main

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBodyFlags(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name, schema string
		want         []parameter
	}{
		{
			name: "exposes scalar and repeated string fields from a referenced object",
			schema: `{"$ref":"#/$defs/request","$defs":{"request":{"type":"object","required":["name"],"properties":{
				"name":{"type":"string"},
				"roles":{"type":"array","items":{"$ref":"#/$defs/role"}},
				"metadata":{"type":"object"},
				"secret":{"type":"string","format":"password"},
				"created_at":{"type":"string","readOnly":true}
			}},"role":{"type":"string","enum":["viewer","editor"]}}}`,
			want: []parameter{
				{Name: "name", Location: "body", Type: "string", Required: true},
				{Name: "roles", Location: "body", Type: "array", ItemType: "string", Enum: []string{"viewer", "editor"}},
			},
		},
		{
			name: "requires a full body when a required field is complex",
			schema: `{"type":"object","required":["nested"],"properties":{
				"name":{"type":"string"},"nested":{"type":"object"}
			}}`,
		},
		{
			name:   "requires a full body for composed shapes",
			schema: `{"type":"object","properties":{"name":{"type":"string"}},"oneOf":[{"required":["name"]},{}]}`,
		},
		{
			name:   "stops at a cyclic reference",
			schema: `{"$ref":"#/$defs/request","$defs":{"request":{"$ref":"#/$defs/request"}}}`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var shape map[string]any
			require.NoError(t, json.Unmarshal([]byte(test.schema), &shape))
			assert.Equal(t, test.want, bodyFlags(shape))
		})
	}
}
