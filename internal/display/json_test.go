package display

import (
	"bytes"
	"regexp"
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
	styled := highlightJSON(data)

	assert.Contains(t, styled, jsonKey.Render(`"escaped\"key"`)+" : ")
	assert.Contains(t, styled, jsonString.Render(`"\"10\":false"`))
	assert.Contains(t, styled, jsonNumber.Render("-1.90e+6"))
	assert.Contains(t, styled, jsonLiteral.Render("false"))
	assert.Contains(t, styled, jsonLiteral.Render("null"))
	assert.Equal(t, data, regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(styled, ""))
}
