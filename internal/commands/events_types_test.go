package commands

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sumup/sumup-cli/internal/apicommands"
)

func TestEventsTypes(t *testing.T) {
	t.Parallel()

	var stdout, stderr bytes.Buffer
	args := []string{"sumup", "--base-url", "http://localhost:0", "events", "types"}

	require.Zero(t, Run(t.Context(), args, strings.NewReader(""), &stdout, &stderr), stderr.String())
	assert.Empty(t, stderr.String())

	var events []apicommands.EventType
	require.NoError(t, json.Unmarshal(stdout.Bytes(), &events))
	assert.True(t, slices.IsSortedFunc(events, func(a, b apicommands.EventType) int {
		return strings.Compare(a.Name, b.Name)
	}))
	assert.True(t, slices.ContainsFunc(events, func(event apicommands.EventType) bool {
		return event.Name == "sales.completed" && event.ObjectType == "sale" && event.Description != ""
	}))
}
