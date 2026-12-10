package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode"
)

type openAPITag struct {
	Name        string `json:"name"`
	DisplayName string `json:"x-displayName"`
}

type openAPITagGroup struct {
	Name string   `json:"name"`
	Tags []string `json:"tags"`
}

func setCommandPaths(document *openAPIDocument, operations []operation) error {
	labels := make(map[string]string, len(document.Tags))
	for _, tag := range document.Tags {
		labels[tag.Name] = kebab(cmp.Or(tag.DisplayName, tag.Name))
	}
	parents := make(map[string]string)
	for _, group := range document.TagGroups {
		// Documentation-only groups have no corresponding resource tag.
		if _, ok := labels[group.Name]; !ok {
			continue
		}
		for _, child := range group.Tags {
			if _, ok := labels[child]; ok && child != group.Name && parents[child] == "" {
				parents[child] = group.Name
			}
		}
	}

	childNames := make(map[string]string)
	collections := make(map[collection]int)
	for _, operation := range operations {
		tag := operation.Resource
		if parents[tag] != "" {
			label := labels[tag]
			for segment := range strings.SplitSeq(operation.Path, "/") {
				if segment == label || (childNames[tag] == "" && sameResourceName(segment, label)) {
					childNames[tag] = segment
				}
			}
		} else if group, _ := nestedCollection(operation); group.segment != "" && !operation.Unsupported {
			collections[group]++
		}
	}

	for i := range operations {
		operation := &operations[i]
		method := kebab(operation.MethodName)
		var path []string
		for tag := operation.Resource; tag != ""; tag = parents[tag] {
			if len(path) > len(parents) {
				return fmt.Errorf("tag hierarchy contains a cycle for %q", operation.Resource)
			}
			if parents[tag] == "" {
				path = append(path, kebab(tag))
			} else {
				path = append(path, cmp.Or(childNames[tag], labels[tag]))
			}
		}
		slices.Reverse(path)
		if len(path) == 1 {
			// Several methods sharing a child collection form a group even
			// when the spec documents them under the parent's tag.
			if group, verb := nestedCollection(*operation); collections[group] > 1 {
				path = append(path, group.segment)
				method = verb
			}
		}
		operation.CommandPath = append(path, method)
	}
	return nil
}

type collection struct {
	tag     string
	segment string
}

func nestedCollection(operation operation) (collection, string) {
	verb, subject, found := strings.Cut(kebab(operation.MethodName), "-")
	if !found {
		return collection{}, ""
	}
	segments := strings.Split(operation.Path, "/")
	resource := kebab(operation.Resource)
	for i := 0; i+2 < len(segments); i++ {
		if segments[i] != resource || !strings.HasPrefix(segments[i+1], "{") {
			continue
		}
		if child := segments[i+2]; child != "" && sameResourceName(child, subject) {
			return collection{tag: operation.Resource, segment: child}, verb
		}
	}
	return collection{}, ""
}

func sameResourceName(a, b string) bool {
	return strings.TrimSuffix(a, "s") == strings.TrimSuffix(b, "s")
}

func kebab(name string) string {
	var result strings.Builder
	for i, char := range upperCamel(name) {
		if unicode.IsUpper(char) && i > 0 {
			result.WriteByte('-')
		}
		result.WriteRune(unicode.ToLower(char))
	}
	return result.String()
}
