package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/config"
)

// ContextKey is used to store the initialized context in the CLI metadata map.
const ContextKey = "app-context"

// Context carries shared dependencies for commands.
type Context struct {
	BaseURL      string
	Auth         AuthSelection
	JSONOutput   bool
	Output       io.Writer
	StatusOutput io.Writer
	apiKey       string
}

// NewContext constructs the CLI context with the resolved credential and API base URL.
func NewContext(apiKey, baseURL string, jsonOutput bool, output, statusOutput io.Writer) *Context {
	return &Context{
		BaseURL:      baseURL,
		JSONOutput:   jsonOutput,
		Output:       output,
		StatusOutput: statusOutput,
		apiKey:       apiKey,
	}
}

// APIKey returns the effective credential for API requests.
func (c *Context) APIKey() string {
	return c.apiKey
}

// GetAppContext retrieves the application context from the CLI command metadata.
func GetAppContext(cmd *cli.Command) (*Context, error) {
	raw := cmd.Root().Metadata[ContextKey]
	appCtx, ok := raw.(*Context)
	if !ok || appCtx == nil {
		return nil, errors.New("application context has not been initialized")
	}
	return appCtx, nil
}

// NoticeWriter returns the destination for routine notices and success messages.
func NoticeWriter(cmd *cli.Command) io.Writer {
	if cmd.Bool("quiet") {
		return io.Discard
	}
	return cmd.Root().ErrWriter
}

const merchantCodeEnv = "SUMUP_MERCHANT_CODE"

// MerchantFlag defines the merchant override accepted by resource commands.
func MerchantFlag(usage string) *cli.StringFlag {
	return &cli.StringFlag{
		Name:  "merchant-code",
		Usage: usage + " Falls back to " + merchantCodeEnv + ", the active profile, and the saved context.",
	}
}

type MerchantSelection struct {
	Code   string
	Source string
}

// ResolveMerchant returns the selected merchant, including its source.
// An explicitly empty override is reported with its source and shadows the saved default.
func ResolveMerchant(cmd *cli.Command, flagName string) (MerchantSelection, error) {
	if cmd.IsSet(flagName) {
		return MerchantSelection{Code: strings.TrimSpace(cmd.String(flagName)), Source: "--" + flagName}, nil
	}
	if code, ok := os.LookupEnv(merchantCodeEnv); ok {
		return MerchantSelection{Code: strings.TrimSpace(code), Source: merchantCodeEnv}, nil
	}
	if appCtx, ok := cmd.Root().Metadata[ContextKey].(*Context); ok && appCtx.Auth.merchantCode != "" {
		return MerchantSelection{Code: appCtx.Auth.merchantCode, Source: "profile"}, nil
	}

	code, err := config.GetCurrentMerchantCode()
	if err != nil {
		return MerchantSelection{}, fmt.Errorf("failed to load merchant context: %w", err)
	}
	if code != "" {
		return MerchantSelection{Code: code, Source: "config"}, nil
	}
	return MerchantSelection{Source: "none"}, nil
}

// GetMerchantCode resolves the merchant and requires a non-empty code.
func GetMerchantCode(cmd *cli.Command, flagName string) (string, error) {
	selection, err := ResolveMerchant(cmd, flagName)
	if err != nil {
		return "", err
	}
	if selection.Code == "" {
		return "", errors.New("merchant code is required. Provide --merchant-code flag or set context with 'sumup context set'")
	}
	return selection.Code, nil
}
