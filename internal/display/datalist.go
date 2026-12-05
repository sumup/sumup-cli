package display

import (
	"io"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/sumup/sumup-cli/internal/display/attribute"
	"github.com/sumup/sumup-cli/internal/outpututil"
)

var detailKeyStyle = lipgloss.NewStyle().Bold(true).Faint(true)

// DataList renders key/value pairs as "Key: Value" rows.
func DataList(w io.Writer, pairs []attribute.KeyValue) error {
	if len(pairs) == 0 {
		return nil
	}

	out := writerOrStdout(w)
	capabilities := outpututil.DetectTerminal(out)
	var rendered strings.Builder
	for _, pair := range pairs {
		if strings.TrimSpace(pair.Key) == "" {
			continue
		}
		key, value := pair.Key, pair.Value.Text
		if capabilities.Styled {
			key = detailKeyStyle.Render(key)
			if pair.Value.Role == attribute.Identifier {
				value = identifierStyle.Render(value)
			}
		}
		rendered.WriteString(key + ": " + value + "\n")
	}
	if rendered.Len() == 0 {
		return nil
	}
	_, err := lipgloss.Fprint(out, rendered.String())
	return err
}
