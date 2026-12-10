package commands

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sumup/sumup-cli/internal/app"
	"github.com/sumup/sumup-cli/internal/outpututil"
)

func TestFormatAPIError(t *testing.T) {
	t.Parallel()
	problem := &app.APIError{
		StatusCode: http.StatusBadRequest,
		Method:     http.MethodPost,
		Path:       "/prefix/v0.1/checkouts/id%2F123",
		Title:      "Invalid amount",
		Detail:     "Amount must be positive.",
		Code:       "INVALID",
		Param:      "amount",
	}
	assert.Equal(t, "[INVALID] Invalid amount\nAmount must be positive.\nParameter: amount\nHTTP 400 Bad Request · POST /prefix/v0.1/checkouts/id%2F123\n",
		formatAPIError(problem, "", outpututil.Terminal{}))
	assert.Contains(t, formatAPIError(problem, "verify merchant context", outpututil.Terminal{Styled: true}),
		"verify merchant context: [INVALID] Invalid amount\nAmount must be positive.\nParameter: amount\n\x1b[2mHTTP 400 Bad Request")
}
