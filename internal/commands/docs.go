package commands

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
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
		Usage: "Search and read the SumUp developer documentation.",
		Commands: []*cli.Command{{
			Name:      "search",
			Usage:     "Search the public developer documentation by question or keyword.",
			ArgsUsage: "<query>",
			Flags: []cli.Flag{
				&cli.IntFlag{Name: "limit", Value: 5, Usage: "Maximum results to return (1–20)."},
			},
			Action: runDocsSearch,
		}, {
			Name:      "read",
			Usage:     "Print a developer portal page as Markdown, for example 'sumup docs read /start'.",
			ArgsUsage: "<path-or-url>",
			Action:    runDocsRead,
		}},
	}
}

func runDocsRead(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() != 1 {
		return errors.New("provide one developer portal path or URL, for example 'sumup docs read /start'")
	}
	targets, err := docsMarkdownURLs(cmd.Args().First())
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	client := *http.DefaultClient
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) >= 10 || next.URL.Scheme != "https" || next.URL.Host != developerPortalHost || next.URL.User != nil {
			return http.ErrUseLastResponse
		}
		return nil
	}
	var resp *http.Response
	for i, target := range targets {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
		if err != nil {
			return err
		}
		req.Header.Set("Accept", "text/markdown")
		resp, err = client.Do(req)
		if err != nil {
			return fmt.Errorf("read developer documentation: %w", err)
		}
		if resp.StatusCode != http.StatusNotFound || i == len(targets)-1 {
			break
		}
		_ = resp.Body.Close()
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("developer portal returned HTTP %d", resp.StatusCode)
	}
	mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if mediaType != "text/markdown" {
		return errors.New("developer portal did not return Markdown for this page")
	}
	if _, err := io.Copy(cmd.Root().Writer, resp.Body); err != nil {
		return fmt.Errorf("write developer documentation: %w", err)
	}
	return nil
}

func docsMarkdownURLs(input string) ([]url.URL, error) {
	portal := url.URL{Scheme: "https", Host: developerPortalHost}
	page, err := url.Parse(input)
	if err != nil || page.Opaque != "" || page.User != nil ||
		(page.Host != "" && !strings.EqualFold(page.Host, portal.Host)) ||
		(page.Scheme != "" && (page.Scheme != portal.Scheme || page.Host == "")) {
		return nil, errors.New("provide a path or HTTPS URL on developer.sumup.com")
	}
	portal.Path = path.Clean("/" + page.Path)
	if portal.Path == "/" {
		portal.Path = "/index.md"
	}
	if strings.HasSuffix(portal.Path, ".md") {
		return []url.URL{portal}, nil
	}
	// The portal publishes both standalone pages and directory indexes.
	index := portal
	index.Path += "/index.md"
	portal.Path += ".md"
	return []url.URL{portal, index}, nil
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
