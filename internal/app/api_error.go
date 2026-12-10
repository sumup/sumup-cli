package app

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"unicode"
)

// APIError describes an unsuccessful response from the SumUp API.
type APIError struct {
	StatusCode int
	Method     string
	Path       string
	Title      string
	Detail     string
	Code       string
	Param      string
}

func (e *APIError) Status() string {
	return strings.TrimSpace(fmt.Sprintf("%d %s", e.StatusCode, http.StatusText(e.StatusCode)))
}

func (e *APIError) Error() string {
	status := "SumUp API returned HTTP " + e.Status()
	var summaries []string
	for _, value := range []string{e.Title, e.Detail, e.Code, e.Param} {
		if value != "" {
			summaries = append(summaries, value)
		}
	}
	if len(summaries) > 0 {
		return status + ": " + strings.Join(summaries, ", ")
	}
	return status
}

func responseError(resp *http.Response, req *http.Request, route string) *APIError {
	target, urlSecrets := RedactRequestURL(req.URL, route)
	credential := strings.TrimPrefix(req.Header.Get("Authorization"), "Bearer ")
	redact := requestRedactor(req, append(urlSecrets, credential))
	path := target.EscapedPath()
	if credential != "" {
		path = strings.ReplaceAll(path, url.PathEscape(credential), url.PathEscape("<redacted>"))
	}
	result := &APIError{StatusCode: resp.StatusCode, Method: req.Method, Path: path}
	clean := func(value string) string {
		return strings.TrimSpace(strings.Map(func(r rune) rune {
			if !unicode.IsPrint(r) {
				return ' '
			}
			return r
		}, redact.Replace(value)))
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<10))
	if err != nil {
		return result
	}
	var problem struct {
		Title        string `json:"title"`
		Detail       string `json:"detail"`
		Message      string `json:"message"`
		ErrorMessage string `json:"error_message"`
		Code         string `json:"error_code"`
		Param        string `json:"param"`
	}
	if err := json.Unmarshal(body, &problem); err != nil {
		mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
		if mediaType == "text/plain" {
			result.Title = clean(string(body))
		}
		return result
	}
	result.Title = cmp.Or(clean(problem.Title), clean(problem.Message), clean(problem.ErrorMessage))
	result.Detail = cmp.Or(clean(problem.Detail), clean(problem.Message), clean(problem.ErrorMessage))
	if result.Detail == result.Title {
		result.Detail = ""
	}
	result.Code = clean(problem.Code)
	result.Param = clean(problem.Param)
	return result
}
