// Package openapi supplies the pinned public specification to the generators.
package openapi

import (
	_ "embed"
	"fmt"
	"os"
)

const Revision = "45acb49732b6cdec060cd1c258152dde61010f61"

//go:embed openapi31.json
var snapshot string

// Read returns the pinned document or an explicitly supplied local document.
func Read(path string) ([]byte, error) {
	if path == "" {
		return []byte(snapshot), nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read OpenAPI document: %w", err)
	}
	return data, nil
}
