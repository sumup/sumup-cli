package commands

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/urfave/cli/v3"

	"github.com/sumup/sumup-cli/internal/apicommands"
	"github.com/sumup/sumup-cli/internal/display"
)

func newSearchCommand() *cli.Command {
	return &cli.Command{
		Name:      "search",
		Usage:     "Find commands by task.",
		ArgsUsage: "<query>",
		Action:    searchCommands,
	}
}

func newSchemaCommand() *cli.Command {
	return &cli.Command{
		Name:      "schema",
		Usage:     "Show command inputs and API metadata as JSON.",
		ArgsUsage: "<command> [subcommand...]",
		Action:    showSchema,
	}
}

type searchMatch struct {
	Command string `json:"command"`
	Summary string `json:"summary"`
	score   int
}

func searchCommands(_ context.Context, cmd *cli.Command) error {
	query := searchWords(strings.Join(cmd.Args().Slice(), " "))
	if len(query) == 0 {
		return errors.New("provide a search query, for example 'sumup search refund'")
	}

	root := cmd.Root()
	matches := []searchMatch{}
	var walk func(*cli.Command, string)
	walk = func(parent *cli.Command, path string) {
		for _, child := range parent.VisibleCommands() {
			childPath := path + " " + child.Name
			if len(child.VisibleCommands()) > 0 {
				walk(child, childPath)
				continue
			}

			id, _ := apicommands.OperationID(child)
			operation, _ := apicommands.Lookup(id)
			score := 5 * countSearchMatches(query, searchWords(childPath))
			score += 2 * countSearchMatches(query, searchWords(child.Usage+" "+operation.Summary))
			score += countSearchMatches(query, searchWords(child.Description+" "+operation.Path+" "+operation.Description))
			if score > 0 {
				matches = append(matches, searchMatch{Command: childPath, Summary: child.Usage, score: score})
			}
		}
	}
	walk(root, root.Name)

	slices.SortFunc(matches, func(a, b searchMatch) int {
		if score := cmp.Compare(b.score, a.score); score != 0 {
			return score
		}
		return cmp.Compare(a.Command, b.Command)
	})
	return display.PrintJSON(root.Writer, matches[:min(5, len(matches))])
}

func searchWords(value string) []string {
	return strings.FieldsFunc(strings.ToLower(value), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

func countSearchMatches(query, words []string) int {
	count := 0
	for _, term := range query {
		switch term {
		case "a", "an", "the", "of", "for", "to", "my", "i", "how", "with":
			continue
		}
		if slices.ContainsFunc(words, func(word string) bool { return strings.HasPrefix(word, term) }) {
			count++
		}
	}
	return count
}

type commandSchema struct {
	Command     string     `json:"command"`
	Summary     string     `json:"summary"`
	Description string     `json:"description,omitempty"`
	Arguments   string     `json:"arguments,omitempty"`
	Flags       []flagInfo `json:"flags"`
	API         *apiSchema `json:"api,omitempty"`
}

type flagInfo struct {
	Name        string   `json:"name"`
	Aliases     []string `json:"aliases,omitempty"`
	Description string   `json:"description,omitempty"`
	Type        string   `json:"type,omitempty"`
	Required    bool     `json:"required"`
}

type apiSchema struct {
	OperationID string                   `json:"operation_id"`
	Method      string                   `json:"method"`
	Path        string                   `json:"path"`
	Parameters  []apicommands.Parameter  `json:"parameters,omitempty"`
	Scopes      [][]string               `json:"oauth_scope_alternatives,omitempty"`
	RequestBody *apicommands.RequestBody `json:"request_body,omitempty"`
}

func showSchema(_ context.Context, cmd *cli.Command) error {
	args := cmd.Args().Slice()
	if len(args) == 0 {
		return errors.New("provide a command, for example 'sumup schema transactions refund'")
	}

	root := cmd.Root()
	target, commandPath := root, root.Name
	for _, name := range args {
		child := target.Command(name)
		if child == nil || !slices.Contains(target.VisibleCommands(), child) {
			return fmt.Errorf("unknown command %q", strings.Join(args, " "))
		}
		target = child
		commandPath += " " + target.Name
	}
	if len(target.VisibleCommands()) > 0 {
		return fmt.Errorf("specify a subcommand of %q", commandPath)
	}

	schema := commandSchema{
		Command: commandPath, Summary: target.Usage, Description: target.Description, Arguments: target.ArgsUsage,
		Flags: make([]flagInfo, 0, len(target.Flags)),
	}
	for _, flag := range target.VisibleFlags() {
		names := flag.Names()
		info := flagInfo{Name: names[0], Aliases: names[1:]}
		if docs, ok := flag.(cli.DocGenerationFlag); ok {
			info.Description = docs.GetUsage()
		}
		if typed, ok := flag.(cli.SchemaTyper); ok {
			info.Type = typed.SchemaType()
		}
		if required, ok := flag.(cli.RequiredFlag); ok {
			info.Required = required.IsRequired()
		}
		schema.Flags = append(schema.Flags, info)
	}
	if id, ok := apicommands.OperationID(target); ok {
		operation, _ := apicommands.Lookup(id)
		schema.API = &apiSchema{
			OperationID: id, Method: operation.HTTPMethod, Path: operation.Path,
			Parameters: operation.Parameters, Scopes: operation.Scopes, RequestBody: operation.RequestBody,
		}
	}
	return display.PrintJSON(root.Writer, schema)
}
