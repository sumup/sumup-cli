package display

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/sumup/sumup-cli/internal/outpututil"
)

var (
	jsonToken = regexp.MustCompile(`"(?:[^"\\]|\\.)*"(?:[ \t\r\n]*:)?|null`)

	// Use jq's default token colors and leave numbers and booleans in the terminal foreground.
	jsonKey    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Blue)
	jsonString = lipgloss.NewStyle().Foreground(lipgloss.Green)
	jsonNull   = lipgloss.NewStyle().Foreground(lipgloss.BrightBlack)
)

// PrintJSON renders the value as pretty JSON.
func PrintJSON(w io.Writer, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}
	return printJSON(w, string(data))
}

// PrintJSONLine emits one compact JSON value and a newline.
func PrintJSONLine(w io.Writer, data json.RawMessage) error {
	var line bytes.Buffer
	if err := json.Compact(&line, data); err != nil {
		return fmt.Errorf("compact json: %w", err)
	}
	return printJSON(w, line.String())
}

func printJSON(w io.Writer, data string) error {
	if outpututil.DetectTerminal(w).Styled {
		_, err := lipgloss.Fprintln(w, highlightJSON(data))
		return err
	}
	_, err := fmt.Fprintln(w, data)
	return err
}

// highlightJSON formats only tokens in already encoded JSON, preserving the
// original whitespace, escape sequences, and punctuation.
func highlightJSON(data string) string {
	return jsonToken.ReplaceAllStringFunc(data, func(token string) string {
		if token == "null" {
			return jsonNull.Render(token)
		}
		if token[len(token)-1] == ':' {
			end := strings.LastIndexByte(token, '"') + 1
			return jsonKey.Render(token[:end]) + token[end:]
		}
		return jsonString.Render(token)
	})
}
