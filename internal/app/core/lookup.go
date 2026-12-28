package core

import (
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// lookup reads the current sources of a project from its index.
type lookup struct{ index *reader.Index }

var _ knowledge.SnippetLookup = lookup{}

// Symbol returns the declarations in a file whose name is symbol, written in
// full or from any of its enclosing names.
func (l lookup) Symbol(path, symbol string) []knowledge.Snippet {
	file, ok := l.index.File(path)
	if !ok || symbol == "" {
		return nil
	}
	var out []knowledge.Snippet
	for _, s := range file.Symbols {
		if !namedBy(s, symbol) {
			continue
		}
		start, end := declarationLines(s.Node)
		if text, ok := l.index.Snippet(path, start, end); ok {
			out = append(out, knowledge.Snippet{StartLine: start, EndLine: end, Text: text})
		}
	}
	return out
}

// Lines returns lines start to end of a file.
func (l lookup) Lines(path string, start, end int) (string, bool) {
	return l.index.Snippet(path, start, end)
}

func namedBy(s reader.Symbol, symbol string) bool {
	return s.Qualified == symbol || s.Name == symbol ||
		strings.HasSuffix(s.Qualified, "."+symbol) || strings.HasSuffix(s.Qualified, "#"+symbol)
}

// declarationLines returns the lines of a declaration, extended over its
// decorators. Java annotations are part of the node; Python and TypeScript
// keep decorators on a wrapping node or before the declaration.
func declarationLines(node syntax.Node) (start, end int) {
	if node.Kind() == "variable_declarator" {
		node = node.Parent()
	}
	switch parent := node.Parent(); parent.Kind() {
	case "decorated_definition", "export_statement":
		node = parent
	}
	r := node.Range()
	start, end = r.StartLine, r.EndLine
	siblings := node.Parent().Children()
	for i, sibling := range siblings {
		at := sibling.Range()
		if at.StartByte != r.StartByte || at.EndByte != r.EndByte || sibling.Kind() != node.Kind() {
			continue
		}
		for j := i - 1; j >= 0; j-- {
			switch siblings[j].Kind() {
			case "decorator":
				start = siblings[j].Range().StartLine
				continue
			case "comment":
				continue
			}
			break
		}
		break
	}
	return start, end
}
