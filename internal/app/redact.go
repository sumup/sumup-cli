package app

import (
	"cmp"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// RedactRequestURL copies a request URL with sensitive inputs removed and returns those values for response redaction.
func RedactRequestURL(target *url.URL, route string) (url.URL, []string) {
	safe := *target
	var secrets []string
	if strings.HasSuffix(route, "/{token}") {
		// The stored payment token is the final path parameter.
		path := target.EscapedPath()
		last := strings.LastIndexByte(path, '/') + 1
		value, _ := url.PathUnescape(path[last:])
		secrets = append(secrets, value)
		safe.RawPath = path[:last] + url.PathEscape("<redacted>")
		safe.Path, _ = url.PathUnescape(safe.RawPath)
	}
	query := safe.Query()
	for name, values := range query {
		if sensitiveRequestField(name) {
			secrets = append(secrets, values...)
			query.Set(name, "<redacted>")
		}
	}
	safe.RawQuery = query.Encode()
	return safe, secrets
}

func requestRedactor(req *http.Request, values []string) *strings.Replacer {
	if req.GetBody != nil {
		if body, err := req.GetBody(); err == nil {
			var payload any
			decoder := json.NewDecoder(body)
			decoder.UseNumber()
			if decoder.Decode(&payload) == nil {
				values = appendRequestSecrets(values, payload, false)
			}
			_ = body.Close()
		}
	}
	var spellings []string
	for _, value := range values {
		if value != "" {
			spellings = append(spellings, value, url.PathEscape(value), url.QueryEscape(value))
		}
	}
	slices.SortFunc(spellings, func(a, b string) int { return cmp.Or(cmp.Compare(len(b), len(a)), cmp.Compare(a, b)) })
	var replacements []string
	for _, value := range slices.Compact(spellings) {
		replacements = append(replacements, value, "[redacted]")
	}
	return strings.NewReplacer(replacements...)
}

func appendRequestSecrets(values []string, payload any, sensitive bool) []string {
	switch payload := payload.(type) {
	case map[string]any:
		for key, value := range payload {
			values = appendRequestSecrets(values, value, sensitive || sensitiveRequestField(key))
		}
	case []any:
		for _, value := range payload {
			values = appendRequestSecrets(values, value, sensitive)
		}
	case string:
		if sensitive {
			values = append(values, payload)
		}
	case json.Number:
		if sensitive {
			values = append(values, payload.String())
		}
	}
	return values
}

func sensitiveRequestField(name string) bool {
	switch strings.ToLower(name) {
	case "email", "users[]", "number", "card_number", "cvv", "cvc", "key", "api_key", "token", "access_token", "refresh_token", "pagination_token", "password", "secret", "signature", "signature_data", "pairing_code":
		return true
	default:
		return false
	}
}
