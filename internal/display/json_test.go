package display

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrintJSON(t *testing.T) {
	t.Parallel()
	value := map[string]any{"enabled": false}

	var out bytes.Buffer
	require.NoError(t, PrintJSON(&out, value))
	assert.Equal(t, "{\n  \"enabled\": false\n}\n", out.String())

	out.Reset()
	require.NoError(t, PrintJSONLine(&out, []byte(`{ "enabled": false }`)))
	assert.Equal(t, "{\"enabled\":false}\n", out.String())
}

func TestHighlightJSON(t *testing.T) {
	t.Parallel()
	const data = `{
  "escaped\"key" : "\"10\":false",
  "number": -1.90e+6,
  "flags": [true, false, null]
}`
	const want = "{\n" +
		"  \x1b[1;34m\"escaped\\\"key\"\x1b[m : \x1b[32m\"\\\"10\\\":false\"\x1b[m,\n" +
		"  \x1b[1;34m\"number\"\x1b[m: -1.90e+6,\n" +
		"  \x1b[1;34m\"flags\"\x1b[m: [true, false, \x1b[90mnull\x1b[m]\n" +
		"}"
	assert.Equal(t, want, highlightJSON(data))
}
