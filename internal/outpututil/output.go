package outpututil

import (
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

func WriterOrDefault(w, fallback io.Writer) io.Writer {
	if w == nil {
		return fallback
	}
	return w
}

func Fprintln(w, fallback io.Writer, args ...any) error {
	_, err := fmt.Fprintln(WriterOrDefault(w, fallback), args...)
	return err
}

func Fprintf(w, fallback io.Writer, format string, args ...any) error {
	_, err := fmt.Fprintf(WriterOrDefault(w, fallback), format, args...)
	return err
}

// Terminal describes the presentation capabilities of an output stream.
type Terminal struct {
	Width   int
	Unicode bool
	Styled  bool
}

// DetectTerminal inspects the destination stream independently of standard input.
func DetectTerminal(w io.Writer) Terminal {
	file, ok := w.(interface{ Fd() uintptr })
	if !ok {
		return Terminal{}
	}
	fd := int(file.Fd())
	if !term.IsTerminal(fd) {
		return Terminal{}
	}

	capabilities := terminalCapabilities(os.Getenv("TERM"), os.Getenv("NO_COLOR"))
	if width, _, err := term.GetSize(fd); err == nil && width > 0 {
		capabilities.Width = width
	}
	return capabilities
}

func terminalCapabilities(termEnv, noColorEnv string) Terminal {
	if strings.EqualFold(strings.TrimSpace(termEnv), "dumb") {
		return Terminal{}
	}
	return Terminal{Unicode: true, Styled: strings.TrimSpace(noColorEnv) == ""}
}
