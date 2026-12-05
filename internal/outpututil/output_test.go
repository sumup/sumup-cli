package outpututil

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDetectTerminal(t *testing.T) {
	t.Run("uses plain output for non-terminal writers", func(t *testing.T) {
		assert.Equal(t, Terminal{}, DetectTerminal(&bytes.Buffer{}))
	})
}

func TestTerminalCapabilities(t *testing.T) {
	t.Run("keeps Unicode symbols when no color is requested", func(t *testing.T) {
		assert.Equal(t, Terminal{Unicode: true}, terminalCapabilities("xterm-256color", "yes"))
	})

	t.Run("uses plain output for dumb terminals", func(t *testing.T) {
		assert.Equal(t, Terminal{}, terminalCapabilities("dumb", ""))
	})

	t.Run("enables Unicode and styles on capable terminals", func(t *testing.T) {
		assert.Equal(t, Terminal{Unicode: true, Styled: true}, terminalCapabilities("xterm-256color", ""))
	})
}
