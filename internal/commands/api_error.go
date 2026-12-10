package commands

import (
	"io"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/sumup/sumup-cli/internal/app"
	"github.com/sumup/sumup-cli/internal/display/message"
	"github.com/sumup/sumup-cli/internal/outpututil"
)

func printAPIError(w io.Writer, err error, apiErr *app.APIError) error {
	terminal := outpututil.DetectTerminal(w)
	operation, wrapped := strings.CutSuffix(err.Error(), apiErr.Error())
	if !wrapped {
		return message.Error(w, "%v", err)
	}
	operation = strings.TrimSuffix(operation, ": ")
	_, writeErr := lipgloss.Fprint(w, formatAPIError(apiErr, operation, terminal))
	return writeErr
}

func formatAPIError(apiErr *app.APIError, operation string, terminal outpututil.Terminal) string {
	var lines []string
	summary := apiErr.Title
	if apiErr.Code != "" {
		summary = strings.TrimSpace("[" + apiErr.Code + "] " + summary)
	}
	if operation != "" {
		if summary != "" {
			summary = operation + ": " + summary
		} else {
			summary = operation
		}
	}
	if summary != "" {
		lines = append(lines, summary)
	}
	if apiErr.Detail != "" {
		lines = append(lines, apiErr.Detail)
	}
	if apiErr.Param != "" {
		lines = append(lines, "Parameter: "+apiErr.Param)
	}

	status := "HTTP " + apiErr.Status() + " · " + apiErr.Method + " " + apiErr.Path
	if terminal.Styled {
		status = lipgloss.NewStyle().Faint(true).Render(status)
	}
	return strings.Join(append(lines, status), "\n") + "\n"
}
