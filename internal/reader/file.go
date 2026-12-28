package reader

import "github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"

// File is one file of the index. It must not be changed. Files that are not
// source code have no language, tree, symbols or imports.
type File struct {
	Path     string
	Hash     string // of the raw content
	Language syntax.Language
	// Package is the Java package, the dotted Python module, or the
	// TypeScript and JavaScript path without extension.
	Package string
	Tree    *syntax.Tree
	Symbols []Symbol // in source order
	Imports []Import
	// Default is the name a TypeScript or JavaScript file exports by default.
	Default string

	content []byte
}
