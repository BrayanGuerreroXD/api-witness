// Package syntax hides the source parser from the rest of the code. It is the
// only package that imports gotreesitter.
package syntax

import (
	"fmt"
	"path/filepath"
	"strings"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/java"
	"github.com/odvcencio/gotreesitter/grammars/javascript"
	"github.com/odvcencio/gotreesitter/grammars/python"
	"github.com/odvcencio/gotreesitter/grammars/tsx"
	"github.com/odvcencio/gotreesitter/grammars/typescript"
)

// Language identifies a source language the reader can parse.
type Language string

// Supported languages.
const (
	Java       Language = "java"
	Python     Language = "python"
	TypeScript Language = "typescript"
	TSX        Language = "tsx"
	JavaScript Language = "javascript"
)

// ForFile returns the language of a file, decided by its extension. The second
// result is false when the extension is not supported.
func ForFile(path string) (Language, bool) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".java":
		return Java, true
	case ".py":
		return Python, true
	case ".ts", ".mts", ".cts":
		return TypeScript, true
	case ".tsx":
		return TSX, true
	case ".js", ".mjs", ".cjs", ".jsx":
		return JavaScript, true
	default:
		return "", false
	}
}

// grammar returns the parser grammar of a language. Grammars are loaded on
// first use and cached by the parser module.
func grammar(lang Language) (*ts.Language, error) {
	var g *ts.Language
	switch lang {
	case Java:
		g = java.Language()
	case Python:
		g = python.Language()
	case TypeScript:
		g = typescript.Language()
	case TSX:
		g = tsx.Language()
	case JavaScript:
		g = javascript.Language()
	default:
		return nil, fmt.Errorf("syntax: unsupported language %q", lang)
	}
	if g == nil {
		return nil, fmt.Errorf("syntax: grammar for %q did not load", lang)
	}
	return g, nil
}
