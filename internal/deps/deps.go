//go:build deps

// Package deps keeps pinned dependencies in go.mod until product code imports
// them. It is never compiled into a binary. Remove an import once a real
// package uses the module.
package deps

import (
	_ "github.com/getkin/kin-openapi/openapi3"
	_ "github.com/modelcontextprotocol/go-sdk/mcp"
)
