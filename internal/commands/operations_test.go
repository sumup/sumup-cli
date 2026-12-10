package commands

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/apicommands"
)

func TestCommandsCoverOpenAPICatalog(t *testing.T) {
	t.Parallel()

	apiGroups := make(map[string]struct{})
	for _, operation := range apicommands.Operations {
		require.NotEmpty(t, operation.CommandPath, operation.ID)
		apiGroups[operation.CommandPath[0]] = struct{}{}
	}

	commandsByOperation := make(map[string][]string)
	unbound := make([]string, 0)
	walkLeafCommands(All(), func(path string, command *cli.Command) {
		group, _, _ := strings.Cut(path, " ")
		if _, ok := apiGroups[group]; !ok {
			return
		}

		operationID, ok := apicommands.OperationID(command)
		if !ok {
			unbound = append(unbound, path)
			return
		}
		commandsByOperation[operationID] = append(commandsByOperation[operationID], path)
	})
	slices.Sort(unbound)

	missing := make([]string, 0)
	exposedUnsupported := make([]string, 0)
	for _, operation := range apicommands.Operations {
		paths, ok := commandsByOperation[operation.ID]
		if operation.Unsupported {
			exposedUnsupported = append(exposedUnsupported, paths...)
			continue
		}
		if !ok {
			missing = append(missing, operation.Resource+"."+operation.MethodName+" ("+operation.ID+")")
			continue
		}
		assert.Contains(t, paths, strings.Join(operation.CommandPath, " "), operation.ID)
	}
	slices.Sort(missing)
	slices.Sort(exposedUnsupported)

	duplicates := make([]string, 0)
	for operationID, paths := range commandsByOperation {
		if len(paths) < 2 {
			continue
		}
		slices.Sort(paths)
		duplicates = append(duplicates, operationID+": "+strings.Join(paths, ", "))
	}
	slices.Sort(duplicates)

	require.Empty(t, unbound, "API commands without an OpenAPI operation binding")
	require.Empty(t, duplicates, "OpenAPI operations exposed by more than one CLI command")
	require.Empty(t, exposedUnsupported, "unsupported OpenAPI operations exposed by a CLI command")
	assert.Empty(t, missing, "OpenAPI operations without a CLI command")
}

func walkLeafCommands(commands []*cli.Command, visit func(string, *cli.Command)) {
	var walk func([]string, *cli.Command)
	walk = func(parents []string, command *cli.Command) {
		path := append(parents, command.Name)
		if len(command.Commands) == 0 {
			visit(strings.Join(path, " "), command)
			return
		}
		for _, child := range command.Commands {
			walk(path, child)
		}
	}

	for _, command := range commands {
		walk(nil, command)
	}
}
