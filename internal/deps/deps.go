//go:build deps

// Package deps keeps pinned dependencies in go.mod until product code imports
// them. It is never compiled into a binary. Remove an import once a real
// package uses the module.
package deps

import (
	_ "github.com/getkin/kin-openapi/openapi3"
	_ "github.com/goccy/go-yaml"
	_ "github.com/modelcontextprotocol/go-sdk/mcp"
	_ "github.com/odvcencio/gotreesitter"
	_ "github.com/odvcencio/gotreesitter/grammars/java"
	_ "github.com/odvcencio/gotreesitter/grammars/javascript"
	_ "github.com/odvcencio/gotreesitter/grammars/python"
	_ "github.com/odvcencio/gotreesitter/grammars/typescript"
	_ "github.com/santhosh-tekuri/jsonschema/v6"
	_ "github.com/spf13/cobra"
	_ "github.com/wailsapp/wails/v3/pkg/application"
	_ "github.com/zalando/go-keyring"
	_ "modernc.org/sqlite"
)
