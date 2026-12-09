package app

import (
	"fmt"
	"os"

	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/config"
)

const apiKeyEnv = "SUMUP_API_KEY"

// AuthSelection describes the configuration used to select a credential.
type AuthSelection struct {
	Profile              string `json:"profile"`
	CredentialSource     string `json:"credential_source"`
	CredentialConfigured bool   `json:"credential_configured"`
	merchantCode         string
}

// NewCommandContext initializes shared dependencies from the root flags.
func NewCommandContext(cmd *cli.Command) (*Context, error) {
	apiKey, auth, err := resolveAuth(cmd)
	if err != nil {
		return nil, err
	}
	root := cmd.Root()
	appCtx := NewContext(apiKey, cmd.String("base-url"), cmd.Bool("json"), cmd.Bool("exact-timestamps"), root.Writer, root.ErrWriter)
	appCtx.Auth = auth
	return appCtx, nil
}

func resolveAuth(cmd *cli.Command) (string, AuthSelection, error) {
	key, hasEnvKey := os.LookupEnv(apiKeyEnv)
	selection := AuthSelection{CredentialSource: "none"}
	if cmd.IsSet("api-key") {
		key = cmd.String("api-key")
		selection.CredentialSource = "--api-key"
	} else if hasEnvKey {
		selection.CredentialSource = apiKeyEnv
	}
	selection.CredentialConfigured = key != ""

	configured, err := config.Load()
	if err != nil {
		if cmd.IsSet("profile") {
			return "", AuthSelection{}, fmt.Errorf("load authentication profile: %w", err)
		}
		// Local commands and explicit merchant overrides can use the existing
		// credential without reading the saved context.
		return key, selection, nil
	}

	name := configured.ActiveProfile
	if cmd.IsSet("profile") {
		name = cmd.String("profile")
		if name == "" {
			return "", AuthSelection{}, fmt.Errorf("--profile cannot be empty")
		}
	}
	if name == "" {
		return key, selection, nil
	}
	profile, ok := configured.Profiles[name]
	if !ok {
		return "", AuthSelection{}, fmt.Errorf("authentication profile %q does not exist", name)
	}
	selection.Profile = name
	if selection.CredentialSource == "none" {
		key = os.Getenv(profile.APIKeyEnv)
		selection.CredentialSource = profile.APIKeyEnv
		selection.CredentialConfigured = key != ""
		selection.merchantCode = profile.MerchantCode
	}
	return key, selection, nil
}
