package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/sumup/sumup-cli/internal/buildinfo"
)

const DefaultAPIURL = "https://api.sumup.com"

// RequestURL resolves an escaped API path against the configured base URL.
func (c *Context) RequestURL(path string) (*url.URL, error) {
	target, err := url.Parse(c.BaseURL)
	if err != nil || target.Host == "" || (target.Scheme != "https" && target.Scheme != "http") || target.User != nil || target.RawQuery != "" || target.ForceQuery || target.Fragment != "" {
		return nil, errors.New("--base-url must be an HTTP(S) URL without credentials, query, or fragment")
	}
	target.RawPath = strings.TrimRight(target.EscapedPath(), "/") + path
	target.Path, err = url.PathUnescape(target.RawPath)
	if err != nil {
		return nil, fmt.Errorf("encode API path: %w", err)
	}
	return target, nil
}

// Send performs an authenticated API request. The caller closes successful responses.
func (c *Context) Send(req *http.Request) (*http.Response, error) {
	if c.apiKey == "" {
		return nil, errors.New("set SUMUP_API_KEY or configure an auth profile before calling the API")
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	return send(req)
}

func send(req *http.Request) (*http.Response, error) {
	req.Header.Set("User-Agent", "sumup-cli/"+buildinfo.Short())
	client := *http.DefaultClient
	client.Timeout = 45 * time.Second
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	resp, err := client.Do(req)
	if err != nil {
		if urlErr, ok := errors.AsType[*url.Error](err); ok {
			err = urlErr.Err
		}
		return nil, fmt.Errorf("send API request: %w", err)
	}
	if resp.StatusCode == http.StatusNotModified || (resp.StatusCode >= 200 && resp.StatusCode < 300) {
		return resp, nil
	}
	defer func() { _ = resp.Body.Close() }()
	return nil, responseError(resp)
}

// GetJSON reads a JSON response for a workflow that needs individual fields.
func (c *Context) GetJSON(ctx context.Context, path string, query url.Values, value any) error {
	return c.getJSON(ctx, path, query, value, c.Send)
}

// GetPublicJSON reads a JSON response without sending credentials.
func (c *Context) GetPublicJSON(ctx context.Context, path string, query url.Values, value any) error {
	return c.getJSON(ctx, path, query, value, send)
}

func (c *Context) getJSON(ctx context.Context, path string, query url.Values, value any, request func(*http.Request) (*http.Response, error)) error {
	target, err := c.RequestURL(path)
	if err != nil {
		return err
	}
	target.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json, application/problem+json")
	resp, err := request(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if err := json.NewDecoder(resp.Body).Decode(value); err != nil {
		return fmt.Errorf("decode API response: %w", err)
	}
	return nil
}

func responseError(resp *http.Response) error {
	status := fmt.Sprintf("SumUp API returned HTTP %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	// Use documented summary fields. Free-form details can echo request data.
	var problem struct {
		Title string `json:"title"`
		Code  string `json:"error_code"`
		Param string `json:"param"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<10)).Decode(&problem); err != nil {
		return errors.New(status)
	}
	var summaries []string
	for _, value := range []string{problem.Title, problem.Code, problem.Param} {
		clean := strings.TrimSpace(strings.Map(func(r rune) rune {
			if !unicode.IsPrint(r) {
				return ' '
			}
			return r
		}, value))
		if clean != "" {
			summaries = append(summaries, clean)
		}
	}
	if len(summaries) > 0 {
		return fmt.Errorf("%s: %s", status, strings.Join(summaries, ", "))
	}
	return errors.New(status)
}
