package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/urfave/cli/v3"
	"golang.org/x/term"

	"github.com/sumup/sumup-cli/internal/apicommands"
	"github.com/sumup/sumup-cli/internal/app"
	"github.com/sumup/sumup-cli/internal/buildinfo"
	"github.com/sumup/sumup-cli/internal/display"
)

func run(ctx context.Context, cmd *cli.Command, operation apicommands.Operation, fields []apicommands.Parameter) error {
	appCtx, err := app.GetAppContext(cmd)
	if err != nil {
		return err
	}
	req, err := buildRequest(ctx, cmd, operation, fields, appCtx.BaseURL)
	if err != nil {
		return err
	}
	if cmd.Bool("dry-run") {
		preview := struct {
			Method string `json:"method"`
			URL    string `json:"url"`
			Body   string `json:"body,omitempty"`
		}{Method: req.Method, URL: previewURL(req.URL, operation)}
		if req.ContentLength > 0 {
			preview.Body = "<redacted>"
		}
		return display.PrintJSON(appCtx.Output, preview)
	}
	key := appCtx.APIKey()
	if key == "" {
		return errors.New("set SUMUP_API_KEY or configure an auth profile before calling the API")
	}
	if requiresConfirmation(operation) && !cmd.Bool("force") {
		if err := confirm(cmd, req); err != nil {
			return err
		}
	}

	req.Header.Set("Authorization", "Bearer "+key)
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
		return fmt.Errorf("send API request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close() // Response reads and writes report their own errors.
	}()

	if resp.StatusCode == http.StatusNotModified || resp.StatusCode == http.StatusNoContent {
		return nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return responseError(resp)
	}
	mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if operation.TextResponse && mediaType == "text/plain" {
		_, err := io.Copy(appCtx.Output, resp.Body)
		return err
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read API response: %w", err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil
	}
	if !json.Valid(data) {
		return errors.New("SumUp API returned an invalid JSON response")
	}
	return display.PrintJSON(appCtx.Output, json.RawMessage(data))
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

func buildRequest(ctx context.Context, cmd *cli.Command, operation apicommands.Operation, fields []apicommands.Parameter, base string) (*http.Request, error) {
	target, err := url.Parse(base)
	if err != nil || target.Host == "" || (target.Scheme != "https" && target.Scheme != "http") || target.User != nil || target.RawQuery != "" || target.ForceQuery || target.Fragment != "" {
		return nil, errors.New("--base-url must be an HTTP(S) URL without credentials, query, or fragment")
	}
	var replacements []string
	pathNames := PathInputs(operation)
	argCount := len(pathNames)
	if slices.Contains(pathNames, "merchant_code") {
		argCount--
	}
	if err := requireArgs(cmd, argCount); err != nil {
		return nil, err
	}
	argIndex := 0
	for _, name := range pathNames {
		var value string
		if name == "merchant_code" {
			value, err = app.GetMerchantCode(cmd, "merchant-code")
			if err != nil {
				return nil, err
			}
		} else {
			value = cmd.Args().Get(argIndex)
			argIndex++
		}
		if value == "" || value == "." || value == ".." {
			return nil, fmt.Errorf("%s must be a non-empty path segment", name)
		}
		placeholder := "{" + name + "}"
		replacements = append(replacements, placeholder, url.PathEscape(value))
	}
	target.RawPath = strings.TrimRight(target.EscapedPath(), "/") + strings.NewReplacer(replacements...).Replace(operation.Path)
	target.Path, err = url.PathUnescape(target.RawPath)
	if err != nil {
		return nil, fmt.Errorf("encode API path: %w", err)
	}

	header := http.Header{"Accept": {"application/json, application/problem+json"}}
	if operation.TextResponse {
		header.Add("Accept", "text/plain")
	}
	query := make(url.Values)
	for _, parameter := range operation.Parameters {
		name := ParameterName(parameter)
		if parameter.Location == "query" && name == "merchant-code" {
			value, err := app.GetMerchantCode(cmd, name)
			if err != nil {
				return nil, err
			}
			query.Set(parameter.Name, value)
			continue
		}
		if parameter.Location == "path" || !cmd.IsSet(name) {
			continue
		}
		values, err := parameterValues(cmd, parameter, name)
		if err != nil {
			return nil, err
		}
		switch parameter.Location {
		case "query":
			if parameter.Type == "array" && parameter.Explode != nil && !*parameter.Explode {
				values = []string{strings.Join(values, ",")}
			}
			query[parameter.Name] = values
		case "header":
			header[http.CanonicalHeaderKey(parameter.Name)] = values
		default:
			return nil, fmt.Errorf("unsupported parameter location %q", parameter.Location)
		}
	}
	target.RawQuery = query.Encode()

	data, err := requestBody(cmd, operation, fields)
	if err != nil {
		return nil, err
	}
	var body io.Reader
	if data != nil {
		body = bytes.NewReader(data)
		header.Set("Content-Type", "application/json")
	}
	req, err := http.NewRequestWithContext(ctx, operation.HTTPMethod, target.String(), body)
	if err != nil {
		return nil, fmt.Errorf("build API request: %w", err)
	}
	req.Header = header
	return req, nil
}

func parameterValues(cmd *cli.Command, parameter apicommands.Parameter, name string) ([]string, error) {
	var values []string
	switch parameter.Type {
	case "array":
		values = cmd.StringSlice(name)
	case "boolean":
		values = []string{strconv.FormatBool(cmd.Bool(name))}
	case "integer":
		values = []string{strconv.FormatInt(cmd.Int64(name), 10)}
	default:
		value := cmd.String(name)
		if parameter.Type == "number" && (value == "" || !strings.ContainsRune("-0123456789", rune(value[0])) || !json.Valid([]byte(value))) {
			return nil, fmt.Errorf("--%s must be a number", name)
		}
		values = []string{value}
	}
	for _, value := range values {
		if len(parameter.Enum) > 0 && !slices.Contains(parameter.Enum, value) {
			return nil, fmt.Errorf("--%s must be one of %s", name, strings.Join(parameter.Enum, ", "))
		}
	}
	return values, nil
}

func readBody(input io.Reader, value string) ([]byte, error) {
	data := []byte(value)
	if file, ok := strings.CutPrefix(value, "@"); ok {
		var err error
		if file == "-" {
			data, err = io.ReadAll(input)
		} else {
			data, err = os.ReadFile(file)
		}
		if err != nil {
			return nil, fmt.Errorf("read request body: %w", err)
		}
	}
	if !json.Valid(data) {
		return nil, errors.New("--body must contain one valid JSON value")
	}
	return data, nil
}

func previewURL(target *url.URL, operation apicommands.Operation) string {
	safe := *target
	if operation.ID == "DeactivatePaymentInstrument" {
		// The stored payment token is the final path parameter.
		prefix := target.EscapedPath()[:strings.LastIndex(target.EscapedPath(), "/")+1]
		safe.RawPath = prefix + url.PathEscape("<redacted>")
		safe.Path, _ = url.PathUnescape(safe.RawPath)
	}
	query := safe.Query()
	for _, name := range []string{"email", "users[]"} {
		if query.Has(name) {
			query.Set(name, "<redacted>")
		}
	}
	safe.RawQuery = query.Encode()
	return safe.String()
}

func confirm(cmd *cli.Command, req *http.Request) error {
	input := cmd.Root().Reader
	status := cmd.Root().ErrWriter
	fd, interactive := input.(interface{ Fd() uintptr })
	if !interactive || !term.IsTerminal(int(fd.Fd())) {
		return errors.New("confirm this operation with --force")
	}
	if _, err := fmt.Fprintf(status, "Confirm %s request? [y/N] ", req.Method); err != nil {
		return err
	}
	answer, err := bufio.NewReader(input).ReadString('\n')
	if err != nil {
		return fmt.Errorf("read confirmation: %w", err)
	}
	if !strings.EqualFold(strings.TrimSpace(answer), "y") {
		return errors.New("operation cancelled")
	}
	return nil
}
