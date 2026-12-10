package commands

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/app"
	"github.com/sumup/sumup-cli/internal/display"
)

func newDocsCommand() *cli.Command {
	return &cli.Command{
		Name:  "docs",
		Usage: "Find pages in the SumUp developer documentation.",
		Commands: []*cli.Command{{
			Name:      "search",
			Usage:     "Search the public developer documentation by question or keyword.",
			ArgsUsage: "<query>",
			Flags: []cli.Flag{
				&cli.IntFlag{Name: "limit", Value: 5, Usage: "Maximum results to return (1–20)."},
			},
			Action: runDocsSearch,
		}},
	}
}

func runDocsSearch(ctx context.Context, cmd *cli.Command) error {
	query := strings.TrimSpace(strings.Join(cmd.Args().Slice(), " "))
	if query == "" {
		return errors.New("provide a documentation search query")
	}
	limit := cmd.Int("limit")
	if limit < 1 || limit > 20 {
		return errors.New("--limit must be between 1 and 20")
	}
	appCtx, err := app.GetAppContext(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	var response struct {
		Results []struct {
			Title   string `json:"title"`
			URL     string `json:"url"`
			Excerpt string `json:"excerpt"`
		} `json:"results"`
	}
	params := url.Values{"q": {query}, "limit": {strconv.Itoa(limit)}}
	if err := appCtx.GetPublicJSON(ctx, "/v0.1/docs/search", params, &response); err != nil {
		return err
	}
	if response.Results == nil {
		return errors.New("documentation search response is missing results")
	}

	matches := make([]docsPage, 0, len(response.Results))
	for _, result := range response.Results {
		matches = append(matches, docsPage{Title: result.Title, URL: result.URL, Description: result.Excerpt})
	}
	return display.PrintJSON(appCtx.Output, matches)
}

type docsPage struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
}
