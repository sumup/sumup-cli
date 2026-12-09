package commands

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearchDocsIndex(t *testing.T) {
	t.Parallel()

	const bundle = `# SumUp Developer

> Documentation for developers.

Index: https://developer.sumup.com/llms.txt

# Test checkouts

> Use a sandbox merchant
> to test your payments.

Source: https://developer.sumup.com/testing/ · Markdown: https://developer.sumup.com/testing/index.md

Text with a word that only appears in a page body: squirrel.

# Test cards

> Sample cards.

Source: https://developer.sumup.com/test-cards/
`

	t.Run("returns ranked metadata and honors the result limit", func(t *testing.T) {
		t.Parallel()
		pages, err := searchDocsIndex(t.Context(), docsClient(t, http.StatusOK, bundle), searchWords("test sandbox checkout"), 1)
		require.NoError(t, err)
		require.Len(t, pages, 1)
		assert.Equal(t, "Test checkouts", pages[0].Title)
		assert.Equal(t, "Use a sandbox merchant to test your payments.", pages[0].Description)
		assert.Equal(t, "https://developer.sumup.com/testing/index.md", pages[0].URL)
	})

	t.Run("searches metadata only", func(t *testing.T) {
		t.Parallel()
		pages, err := searchDocsIndex(t.Context(), docsClient(t, http.StatusOK, bundle), searchWords("squirrel"), 5)
		require.NoError(t, err)
		assert.NotNil(t, pages)
		assert.Empty(t, pages)
	})

	t.Run("reports an unavailable or incompatible documentation index", func(t *testing.T) {
		t.Parallel()
		_, err := searchDocsIndex(t.Context(), docsClient(t, http.StatusServiceUnavailable, ""), searchWords("sandbox"), 5)
		require.ErrorContains(t, err, "HTTP 503")
		_, err = searchDocsIndex(t.Context(), docsClient(t, http.StatusOK, "# SumUp Developer\n\n## Sections\n"), searchWords("sandbox"), 5)
		require.ErrorContains(t, err, "no page metadata")
	})
}

type docsRoundTrip func(*http.Request) (*http.Response, error)

func (transport docsRoundTrip) RoundTrip(req *http.Request) (*http.Response, error) {
	return transport(req)
}

func docsClient(t *testing.T, status int, body string) *http.Client {
	t.Helper()
	return &http.Client{Transport: docsRoundTrip(func(req *http.Request) (*http.Response, error) {
		assert.Equal(t, docsBundleURL, req.URL.String())
		assert.Equal(t, http.MethodGet, req.Method)
		assert.Empty(t, req.Header.Get("Authorization"))
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
}
