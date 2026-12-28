package reader

import (
	"path"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// textNames and textExtensions are the build, configuration and description
// files that are read without being source code.
var textNames = []string{"pom.xml", "package.json", "pyproject.toml", "setup.cfg", "setup.py"}

var textExtensions = []string{".gradle", ".properties", ".yml", ".yaml", ".toml"}

// parses reports whether a source file of this language is parsed.
func (o Options) parses(language syntax.Language) bool {
	if len(o.Languages) == 0 || slices.Contains(o.Languages, language) {
		return true
	}
	// TSX is TypeScript to whoever asks for it.
	return language == syntax.TSX && slices.Contains(o.Languages, syntax.TypeScript)
}

// relevant reports whether the product reads a file: a source file of a wanted
// language, or a file on the text list. Every other file is never opened.
func (o Options) relevant(rel string) bool {
	if language, ok := syntax.ForFile(rel); ok && o.parses(language) {
		return true
	}
	name := strings.ToLower(path.Base(rel))
	ext := path.Ext(name)
	switch {
	case slices.Contains(textNames, name), slices.Contains(textExtensions, ext),
		strings.HasSuffix(name, ".gradle.kts"):
		return true
	case ext == ".json":
		return strings.HasPrefix(name, "tsconfig") || isDescription(name)
	case ext == ".txt":
		return strings.HasPrefix(name, "requirements")
	case ext == ".xml":
		return strings.Contains("/"+strings.ToLower(path.Dir(rel))+"/", "/resources/")
	}
	return false
}

// isDescription reports whether a name is that of an API description.
func isDescription(name string) bool {
	return strings.HasPrefix(name, "openapi") || strings.HasPrefix(name, "swagger")
}
