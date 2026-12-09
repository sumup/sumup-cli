package context

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/urfave/cli/v3"
	"golang.org/x/term"

	"github.com/sumup/sumup-cli/internal/app"
	"github.com/sumup/sumup-cli/internal/config"
	"github.com/sumup/sumup-cli/internal/display"
	"github.com/sumup/sumup-cli/internal/display/message"
)

func NewCommand() *cli.Command {
	return &cli.Command{
		Name:  "context",
		Usage: "Manage merchant context for commands.",
		Commands: []*cli.Command{
			{
				Name:   "set",
				Usage:  "Save a default merchant by code or choose one interactively.",
				Action: setContext,
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "merchant-code",
						Usage: "Merchant code to save without prompting.",
					},
				},
			},
			{
				Name:   "get",
				Usage:  "Show the effective merchant and how it was selected.",
				Action: getContext,
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "merchant-code",
						Usage: "Override the merchant for this command.",
					},
					&cli.BoolFlag{
						Name:  "verify",
						Usage: "Look up the merchant through the API to check whether it is sandbox or live.",
					},
				},
			},
			{
				Name:   "unset",
				Usage:  "Unset the current merchant context.",
				Action: unsetContext,
			},
		},
	}
}

func setContext(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() != 0 {
		return fmt.Errorf("provide the merchant code with --merchant-code")
	}

	appCtx, err := app.GetAppContext(cmd)
	if err != nil {
		return err
	}

	if cmd.IsSet("merchant-code") {
		merchantCode := strings.TrimSpace(cmd.String("merchant-code"))
		if merchantCode == "" {
			return fmt.Errorf("--merchant-code cannot be empty")
		}
		return saveContext(appCtx, merchantCode, merchantCode)
	}

	if appCtx.JSONOutput {
		return fmt.Errorf("provide --merchant-code when using --json with context set")
	}

	root := cmd.Root()
	if !isTerminal(root.Reader) || !isTerminal(appCtx.Output) {
		return fmt.Errorf("provide --merchant-code when running context set without a terminal")
	}

	if err := message.Notify(appCtx.StatusOutput, "Fetching your sumup..."); err != nil {
		return err
	}

	selected, err := pickMerchant(ctx, appCtx, root.Reader, appCtx.Output, appCtx.StatusOutput)
	if err != nil {
		return err
	}
	if selected == nil {
		return nil
	}

	if selected.Resource.Type == "organization" {
		return message.Warn(appCtx.StatusOutput, "Please select a merchant, not an organization.")
	}

	// Get merchant code
	merchantCode := selected.Resource.ID
	if merchantCode == "" {
		return fmt.Errorf("merchant code not found in membership attributes")
	}

	label := fmt.Sprintf("%s (%s)", selected.Resource.Name, merchantCode)
	return saveContext(appCtx, merchantCode, label)
}

func isTerminal(stream any) bool {
	file, ok := stream.(interface{ Fd() uintptr })
	return ok && term.IsTerminal(int(file.Fd()))
}

func saveContext(appCtx *app.Context, merchantCode, label string) error {
	if err := config.SetCurrentMerchantCode(merchantCode); err != nil {
		return fmt.Errorf("save merchant context: %w", err)
	}

	return message.Success(appCtx.StatusOutput, "Merchant context set to: %s", label)
}

type merchantContext struct {
	MerchantCode string `json:"merchant_code"`
	Source       string `json:"source"`
	Sandbox      *bool  `json:"sandbox"`
}

func getContext(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() != 0 {
		return fmt.Errorf("provide the merchant code with --merchant-code")
	}

	appCtx, err := app.GetAppContext(cmd)
	if err != nil {
		return err
	}

	merchantSelection, err := app.ResolveMerchant(cmd, "merchant-code")
	if err != nil {
		return err
	}
	selection := merchantContext{MerchantCode: merchantSelection.Code, Source: merchantSelection.Source}

	if selection.MerchantCode == "" && selection.Source != "none" {
		return fmt.Errorf("%s cannot be empty", selection.Source)
	}
	if cmd.Bool("verify") {
		if selection.MerchantCode == "" {
			return fmt.Errorf("set a merchant context or provide --merchant-code to verify a merchant")
		}
		var merchant struct {
			Sandbox *bool `json:"sandbox"`
		}
		path := "/v1/merchants/" + url.PathEscape(selection.MerchantCode)
		if err := appCtx.GetJSON(ctx, path, nil, &merchant); err != nil {
			return fmt.Errorf("verify merchant context: %w", err)
		}
		selection.Sandbox = merchant.Sandbox
	}

	if appCtx.JSONOutput {
		return display.PrintJSON(appCtx.Output, selection)
	}
	if selection.MerchantCode == "" {
		if err := message.Notify(appCtx.StatusOutput, "No merchant context set."); err != nil {
			return err
		}
		return message.Notify(appCtx.StatusOutput, "Use 'sumup context set' to set a merchant context.")
	}

	label := selection.MerchantCode
	if selection.Sandbox != nil {
		if *selection.Sandbox {
			label += " (sandbox)"
		} else {
			label += " (live)"
		}
	}
	return message.Notify(appCtx.StatusOutput, "Current merchant context: %s [source: %s]", label, selection.Source)
}

func unsetContext(_ context.Context, cmd *cli.Command) error {
	appCtx, err := app.GetAppContext(cmd)
	if err != nil {
		return err
	}

	if err := config.SetCurrentMerchantCode(""); err != nil {
		return fmt.Errorf("unset merchant context: %w", err)
	}

	return message.Success(appCtx.StatusOutput, "Merchant context unset.")
}
