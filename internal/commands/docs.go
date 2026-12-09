package commands

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/display"
)

const (
	docsBundleURL   = "https://developer.sumup.com/llms-full.txt"
	docsBundleLimit = 8 << 20
)

// Each page in the public bundle starts with its title, optional description, and source URLs.
var docsPageHeader = regexp.MustCompile(`(?m)^# ([^\n]+)\n\n((?:>[^\n]*\n)*)(?:\n)?Source: (https://developer\.sumup\.com/\S*)(?: · Markdown: (https://developer\.sumup\.com/\S*))?$`)

func newDocsCommand() *cli.Command {
	return &cli.Command{
		Name:  "docs",
		Usage: "Find pages in the SumUp developer documentation index.",
		Commands: []*cli.Command{{
			Name:      "search",
			Usage:     "Search page titles and descriptions in the public documentation index.",
			ArgsUsage: "<query>",
			Flags: []cli.Flag{
				&cli.IntFlag{Name: "limit", Value: 5, Usage: "Maximum results to return (1–20)."},
			},
			Action: runDocsSearch,
		}},
	}
}

func runDocsSearch(ctx context.Context, cmd *cli.Command) error {
	query := searchWords(strings.Join(cmd.Args().Slice(), " "))
	if len(query) == 0 {
		return errors.New("provide a documentation search query")
	}
	limit := cmd.Int("limit")
	if limit < 1 || limit > 20 {
		return errors.New("--limit must be between 1 and 20")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	matches, err := searchDocsIndex(ctx, http.DefaultClient, query, limit)
	if err != nil {
		return err
	}
	return display.PrintJSON(cmd.Root().Writer, matches)
}

type docsPage struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
	score       int
}

func searchDocsIndex(ctx context.Context, client *http.Client, query []string, limit int) ([]docsPage, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, docsBundleURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build documentation index request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch documentation index: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch documentation index: HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, docsBundleLimit+1))
	if err != nil {
		return nil, fmt.Errorf("read documentation index: %w", err)
	}
	if len(data) > docsBundleLimit {
		return nil, errors.New("documentation index exceeds 8 MiB")
	}
	headers := docsPageHeader.FindAllStringSubmatch(strings.ReplaceAll(string(data), "\r\n", "\n"), -1)
	if len(headers) == 0 {
		return nil, errors.New("no page metadata found in the public documentation index")
	}

	matches := []docsPage{}
	for _, header := range headers {
		description := strings.TrimPrefix(strings.ReplaceAll(header[2], "\n>", " "), ">")
		page := docsPage{Title: header[1], Description: description, URL: cmp.Or(header[4], header[3])}
		page.Description = strings.Join(strings.Fields(description), " ")
		page.score = 3*countSearchMatches(query, searchWords(page.Title)) + 2*countSearchMatches(query, searchWords(page.Description))
		if page.score > 0 {
			matches = append(matches, page)
		}
	}
	slices.SortFunc(matches, func(a, b docsPage) int {
		return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(a.Title, b.Title), cmp.Compare(a.URL, b.URL))
	})
	return matches[:min(limit, len(matches))], nil
}
