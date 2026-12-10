package commands

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sumup/sumup-cli/internal/outpututil"
)

func TestFormatHelpUsesTerminalPalette(t *testing.T) {
	t.Parallel()
	const plain = "COMMANDS:\n   checkouts  Manage checkouts.\n\n" +
		"GLOBAL OPTIONS:\n   --quiet  Suppress routine notices.\n\n" +
		"For more information, visit https://developer.sumup.com/\n"

	styled := formatHelp(plain, outpututil.Terminal{Styled: true})
	assert.Contains(t, styled, "\x1b[34mcheckouts")
	assert.Contains(t, styled, "\x1b[34m--quiet")
	assert.Contains(t, styled, "\x1b[33mhttps://developer.sumup.com/")
	assert.Equal(t, plain, regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(styled, ""))
}

func TestFormatHelpWrapsDescriptions(t *testing.T) {
	t.Parallel()
	const plain = "OPTIONS:\n   --amount string  Amount to be charged to the payer, expressed in major units.\n" +
		"   --dry-run        Preview the HTTP request.\n"

	t.Run("aligns descriptions under their own column", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, "OPTIONS:\n   --amount string  Amount to be charged to the payer,\n"+
			"                    expressed in major units.\n   --dry-run        Preview the HTTP request.\n",
			formatHelp(plain, outpututil.Terminal{Width: 55}))
	})

	t.Run("stacks descriptions when the columns are narrow", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, "OPTIONS:\n   --amount string\n     Amount to be charged to the payer,\n"+
			"     expressed in major units.\n   --dry-run\n     Preview the HTTP request.\n",
			formatHelp(plain, outpututil.Terminal{Width: 43}))
	})
}
