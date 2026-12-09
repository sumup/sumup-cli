package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	sumup "github.com/sumup/sumup-go"
	sumupclient "github.com/sumup/sumup-go/client"
	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/config"
)

// ContextKey is used to store the initialized context in the CLI metadata map.
const ContextKey = "app-context"

// Context carries shared dependencies for commands.
type Context struct {
	Client          *sumup.Client
	BaseURL         string
	Auth            AuthSelection
	JSONOutput      bool
	ExactTimestamps bool
	Locale          string
	Output          io.Writer
	StatusOutput    io.Writer
	apiKey          string
}

// NewContext constructs the CLI context with an initialized SumUp API client.
func NewContext(apiKey, baseURL string, jsonOutput, exactTimestamps bool, output, statusOutput io.Writer) *Context {
	opts := []sumupclient.ClientOption{sumupclient.WithAPIKey(apiKey)}
	if baseURL != "" {
		opts = append(opts, sumupclient.WithBaseURL(baseURL))
	}

	client := sumup.NewClient(opts...)
	return &Context{
		Client:          client,
		BaseURL:         baseURL,
		JSONOutput:      jsonOutput,
		ExactTimestamps: exactTimestamps,
		Locale:          detectLocale(),
		Output:          output,
		StatusOutput:    statusOutput,
		apiKey:          apiKey,
	}
}

// APIKey returns the effective credential for API requests.
func (c *Context) APIKey() string {
	return c.apiKey
}

func detectLocale() string {
	envs := []string{"LC_ALL", "LC_TIME", "LANG"}
	for _, key := range envs {
		if value := normalizeLocale(os.Getenv(key)); value != "" {
			return value
		}
	}
	return "en"
}

func normalizeLocale(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if idx := strings.Index(value, "."); idx != -1 {
		value = value[:idx]
	}
	if idx := strings.Index(value, "@"); idx != -1 {
		value = value[:idx]
	}
	value = strings.ReplaceAll(value, "_", "-")
	return value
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
