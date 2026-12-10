package auth

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/app"
	"github.com/sumup/sumup-cli/internal/config"
	"github.com/sumup/sumup-cli/internal/display"
	"github.com/sumup/sumup-cli/internal/display/message"
)

var envName = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)

func NewCommand() *cli.Command {
	return &cli.Command{
		Name:  "auth",
		Usage: "Inspect credentials and manage named profiles.",
		Commands: []*cli.Command{
			{
				Name:   "status",
				Usage:  "Show the credential source and effective merchant without calling the API.",
				Flags:  []cli.Flag{app.MerchantFlag("Override the merchant for this command.")},
				Action: status,
			},
			{
				Name:      "set",
				Usage:     "Save a profile with a merchant code and a credential environment variable.",
				ArgsUsage: "<profile>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "merchant-code", Usage: "Merchant code for this profile.", Required: true},
					&cli.StringFlag{Name: "api-key-env", Usage: "Name of the environment variable containing the API key.", Required: true},
				},
				Action: setProfile,
			},
			{Name: "list", Usage: "List saved profiles and show which one is active.", Action: listProfiles},
			{Name: "use", Usage: "Set the default profile.", ArgsUsage: "<profile>", Action: useProfile},
			{Name: "unset", Usage: "Clear the default profile.", Action: unsetProfile},
			{Name: "delete", Usage: "Remove a saved profile.", ArgsUsage: "<profile>", Action: deleteProfile},
		},
	}
}

func status(_ context.Context, cmd *cli.Command) error {
	if cmd.Args().Present() {
		return errors.New("auth status takes no positional arguments")
	}
	appCtx, err := app.GetAppContext(cmd)
	if err != nil {
		return err
	}
	merchant, err := app.ResolveMerchant(cmd, "merchant-code")
	if err != nil {
		return err
	}
	return display.PrintJSON(appCtx.Output, struct {
		app.AuthSelection
		MerchantCode   string `json:"merchant_code"`
		MerchantSource string `json:"merchant_source"`
	}{
		AuthSelection:  appCtx.Auth,
		MerchantCode:   merchant.Code,
		MerchantSource: merchant.Source,
	})
}

func setProfile(_ context.Context, cmd *cli.Command) error {
	name, err := profileName(cmd)
	if err != nil {
		return err
	}
	merchant := strings.TrimSpace(cmd.String("merchant-code"))
	if merchant == "" {
		return errors.New("--merchant-code cannot be empty")
	}
	env := cmd.String("api-key-env")
	if !envName.MatchString(env) || env == "SUMUP_API_KEY" {
		return errors.New("--api-key-env must name a profile-specific uppercase environment variable")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.Profiles == nil {
		cfg.Profiles = make(map[string]config.Profile)
	}
	cfg.Profiles[name] = config.Profile{MerchantCode: merchant, APIKeyEnv: env}
	if err := cfg.Save(); err != nil {
		return err
	}
	return message.Success(app.NoticeWriter(cmd), "Saved profile %s.", name)
}

func listProfiles(_ context.Context, cmd *cli.Command) error {
	if cmd.Args().Present() {
		return errors.New("auth list takes no positional arguments")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	type entry struct {
		config.Profile
		Name   string `json:"name"`
		Active bool   `json:"active"`
	}
	profiles := make([]entry, 0, len(cfg.Profiles))
	for _, name := range slices.Sorted(maps.Keys(cfg.Profiles)) {
		profiles = append(profiles, entry{Profile: cfg.Profiles[name], Name: name, Active: name == cfg.ActiveProfile})
	}
	return display.PrintJSON(cmd.Root().Writer, profiles)
}

func useProfile(_ context.Context, cmd *cli.Command) error {
	name, err := profileName(cmd)
	if err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if _, ok := cfg.Profiles[name]; !ok {
		return fmt.Errorf("authentication profile %q does not exist", name)
	}
	cfg.ActiveProfile = name
	if err := cfg.Save(); err != nil {
		return err
	}
	return message.Success(app.NoticeWriter(cmd), "Active profile set to %s.", name)
}

func unsetProfile(_ context.Context, cmd *cli.Command) error {
	if cmd.Args().Present() {
		return errors.New("auth unset takes no positional arguments")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.ActiveProfile == "" {
		return nil
	}
	cfg.ActiveProfile = ""
	if err := cfg.Save(); err != nil {
		return err
	}
	return message.Success(app.NoticeWriter(cmd), "Default profile cleared.")
}

func deleteProfile(_ context.Context, cmd *cli.Command) error {
	name, err := profileName(cmd)
	if err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if _, ok := cfg.Profiles[name]; !ok {
		return fmt.Errorf("authentication profile %q does not exist", name)
	}
	delete(cfg.Profiles, name)
	if cfg.ActiveProfile == name {
		cfg.ActiveProfile = ""
	}
	if err := cfg.Save(); err != nil {
		return err
	}
	return message.Success(app.NoticeWriter(cmd), "Deleted profile %s.", name)
}

func profileName(cmd *cli.Command) (string, error) {
	name := cmd.Args().First()
	if cmd.Args().Len() != 1 || name == "" || strings.ContainsAny(name, " \t\r\n") {
		return "", errors.New("provide a single profile name without whitespace")
	}
	return name, nil
}
