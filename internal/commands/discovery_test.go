package commands

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearchCommands(t *testing.T) {
	t.Parallel()

	t.Run("finds the command for a task", func(t *testing.T) {
		t.Parallel()

		var stdout, stderr bytes.Buffer
		code := Run(t.Context(), []string{"sumup", "search", "refund a payment"}, strings.NewReader(""), &stdout, &stderr)
		require.Zero(t, code, stderr.String())

		var matches []searchMatch
		require.NoError(t, json.Unmarshal(stdout.Bytes(), &matches))
		require.NotEmpty(t, matches)
		assert.Equal(t, "sumup transactions refund", matches[0].Command)
		assert.Empty(t, stderr.String())
	})

	t.Run("does not list hidden commands", func(t *testing.T) {
		t.Parallel()

		var stdout, stderr bytes.Buffer
		code := Run(t.Context(), []string{"sumup", "search", "manpages"}, strings.NewReader(""), &stdout, &stderr)
		require.Zero(t, code, stderr.String())
		assert.JSONEq(t, "[]", stdout.String())
		assert.Empty(t, stderr.String())
	})
}

func TestShowSchema(t *testing.T) {
	t.Parallel()

	t.Run("shows CLI inputs and API metadata", func(t *testing.T) {
		t.Parallel()

		var stdout, stderr bytes.Buffer
		code := Run(t.Context(), []string{"sumup", "schema", "transactions", "refund"}, strings.NewReader(""), &stdout, &stderr)
		require.Zero(t, code, stderr.String())

		var schema commandSchema
		require.NoError(t, json.Unmarshal(stdout.Bytes(), &schema))
		assert.Equal(t, "sumup transactions refund", schema.Command)
		assert.Equal(t, "<transaction-id>", schema.Arguments)
		assert.True(t, slices.ContainsFunc(schema.Flags, func(flag flagInfo) bool {
			return flag.Name == "amount" && flag.Type == "integer" && flag.Description != ""
		}))
		require.NotNil(t, schema.API)
		assert.Equal(t, "RefundTransaction", schema.API.OperationID)
		assert.Equal(t, "POST", schema.API.Method)
		assert.Equal(t, "/v1.0/merchants/{merchant_code}/payments/{transaction_id}/refunds", schema.API.Path)
		require.NotNil(t, schema.API.RequestBody)
		assert.False(t, schema.API.RequestBody.Required)
		assert.Empty(t, stderr.String())
	})

	t.Run("writes unknown command errors to stderr", func(t *testing.T) {
		t.Parallel()

		var stdout, stderr bytes.Buffer
		code := Run(t.Context(), []string{"sumup", "schema", "transactions", "missing"}, strings.NewReader(""), &stdout, &stderr)
		require.NotZero(t, code)
		assert.Empty(t, stdout.String())
		assert.Contains(t, stderr.String(), `unknown command "transactions missing"`)
	})
}
