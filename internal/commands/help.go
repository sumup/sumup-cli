package commands

import (
	"context"
	"fmt"
	"io"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/apicommands"
	"github.com/sumup/sumup-cli/internal/outpututil"
)

const (
	helpFooterPrefix    = "For more information, visit "
	developerPortalHost = "developer.sumup.com"
	developerPortalURL  = "https://" + developerPortalHost + "/"
)

func init() {
	// The help printer is shared by root and subcommand help.
	cli.HelpPrinter = printHelp
}

func printHelp(w io.Writer, tmpl string, data any) {
	// Let urfave align the labels before wrapping descriptions and adding color.
	var plain strings.Builder
	cli.DefaultPrintHelp(&plain, tmpl, data)
	if tmpl == cli.RootCommandHelpTemplate {
		plain.WriteString("\n" + helpFooterPrefix + developerPortalURL + "\n")
	}
	if cmd, ok := data.(*cli.Command); ok {
		id, _ := apicommands.OperationID(cmd)
		if operation, ok := apicommands.Lookup(id); ok {
			// Lead with the request and its example before the option listing.
			intro, options, found := strings.Cut(plain.String(), "\nOPTIONS:")
			plain.Reset()
			plain.WriteString(intro)
			fmt.Fprintf(&plain, "\nAPI REQUEST:\n   %s %s\n", operation.HTTPMethod, operation.Path)
			if example := apicommands.HelpExample(id); example != "" {
				fmt.Fprintf(&plain, "\nEXAMPLE (BASH):\n   %s\n", strings.ReplaceAll(example, "\n", "\n   "))
			}
			if found {
				plain.WriteString("\nOPTIONS:" + options)
			}
		}
	}
	_ = printHelpText(w, plain.String())
}

func showQuickStart(ctx context.Context, cmd *cli.Command) error {
	if name := cmd.Args().First(); name != "" {
		return cli.ShowCommandHelp(ctx, cmd, name)
	}
	const quickStart = `%s %s

%s

GET STARTED:
   sumup auth status                Check your credentials and merchant context.
   sumup search "refund a payment"  Find a command by task.
   sumup --help                     Browse all commands.

` + helpFooterPrefix + developerPortalURL + "\n"
	return printHelpText(cmd.Writer, fmt.Sprintf(quickStart, cmd.Name, cmd.Version, cmd.Usage))
}

func printHelpText(w io.Writer, plain string) error {
	terminal := outpututil.DetectTerminal(w)
	if !terminal.Unicode {
		_, err := io.WriteString(w, plain)
		return err
	}
	_, err := lipgloss.Fprint(w, formatHelp(plain, terminal))
	return err
}

func formatHelp(plain string, terminal outpututil.Terminal) string {
	const (
		standardIndent      = "   "
		minDescriptionWidth = 30
	)
	var heading, command, link lipgloss.Style
	if terminal.Styled {
		heading = heading.Bold(true)
		command = command.Foreground(lipgloss.Blue)
		link = link.Foreground(lipgloss.Yellow)
	}
	lines := strings.Split(plain, "\n")
	var section string
	for i, line := range lines {
		switch line {
		case "NAME:", "USAGE:", "VERSION:", "CATEGORY:", "DESCRIPTION:", "AUTHOR:", "AUTHORS:", "COMMANDS:", "OPTIONS:", "GLOBAL OPTIONS:", "COPYRIGHT:", "GET STARTED:", "API REQUEST:", "EXAMPLE (BASH):":
			section = line
			lines[i] = heading.Render(line)
			continue
		case helpFooterPrefix + developerPortalURL:
			lines[i] = helpFooterPrefix + link.Render(developerPortalURL)
			continue
		}
		indent := standardIndent
		if section == "COMMANDS:" && strings.HasPrefix(line, "     ") {
			indent = "     " // Rows under an urfave command category are indented further.
		}
		entry, found := strings.CutPrefix(line, indent)
		if !found || entry == "" || strings.HasPrefix(entry, " ") {
			continue
		}
		switch section {
		case "NAME:":
			name, _, _ := strings.Cut(entry, " - ")
			lines[i] = indent + command.Render(name) + entry[len(name):]
		case "USAGE:", "API REQUEST:", "EXAMPLE (BASH):":
			lines[i] = indent + command.Render(entry)
		case "DESCRIPTION:":
			lines[i] = indent + wrapHelpDescription(entry, indent, terminal.Width)
		case "COMMANDS:", "OPTIONS:", "GLOBAL OPTIONS:", "GET STARTED:":
			if section == "COMMANDS:" && indent == standardIndent && strings.HasSuffix(entry, ":") {
				lines[i] = indent + heading.Render(entry)
				continue
			}
			name, rest, _ := strings.Cut(entry, "  ")
			label := indent + command.Render(name)
			if rest == "" {
				lines[i] = label + entry[len(name):]
				continue
			}
			description := strings.TrimLeft(rest, " ")
			gap := strings.Repeat(" ", 2+len(rest)-len(description))
			padding := strings.Repeat(" ", lipgloss.Width(label)+len(gap))
			if terminal.Width > 0 && terminal.Width-len(padding) < minDescriptionWidth {
				padding = indent + "  "
				gap = "\n" + padding
			}
			lines[i] = label + gap + wrapHelpDescription(description, padding, terminal.Width)
		}
	}
	return strings.Join(lines, "\n")
}

func wrapHelpDescription(text, padding string, width int) string {
	available := width - len(padding)
	if available <= 0 || lipgloss.Width(text) <= available {
		return text
	}

	// Keep URLs and other unbroken tokens readable and copyable on narrow screens.
	var wrapped strings.Builder
	var column int
	for word := range strings.FieldsSeq(text) {
		wordWidth := lipgloss.Width(word)
		if column > 0 {
			if column+1+wordWidth > available {
				wrapped.WriteByte('\n')
				wrapped.WriteString(padding)
				column = 0
			} else {
				wrapped.WriteByte(' ')
				column++
			}
		}
		wrapped.WriteString(word)
		column += wordWidth
	}
	return wrapped.String()
}
