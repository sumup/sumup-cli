package message

import (
	"fmt"
	"io"
	"os"

	"charm.land/lipgloss/v2"

	"github.com/sumup/sumup-cli/internal/outpututil"
)

// Success prints a success message.
func Success(w io.Writer, format string, args ...any) error {
	return print(w, "Success:", "✓", "2", format, args...)
}

// Warn prints a warning message.
func Warn(w io.Writer, format string, args ...any) error {
	return print(w, "Warning:", "⚠", "3", format, args...)
}

// Notify prints an informational message.
func Notify(w io.Writer, format string, args ...any) error {
	return print(w, "Info:", "ℹ", "4", format, args...)
}

// Error prints an error message.
func Error(w io.Writer, format string, args ...any) error {
	return print(w, "Error:", "✖", "1", format, args...)
}

func print(w io.Writer, label, symbol, color, format string, args ...any) error {
	out := outpututil.WriterOrDefault(w, os.Stderr)
	capabilities := outpututil.DetectTerminal(out)
	if len(args) > 0 {
		format = fmt.Sprintf(format, args...)
	}

	prefix := label
	if capabilities.Unicode {
		prefix = symbol
	}
	line := prefix + " " + format
	if capabilities.Styled {
		line = lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(line)
	}

	_, err := lipgloss.Fprintln(out, line)
	return err
}
