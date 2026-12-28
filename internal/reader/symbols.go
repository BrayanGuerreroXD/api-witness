package reader

import (
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// SymbolKind says what a symbol declares.
type SymbolKind string

// The symbol kinds.
const (
	KindClass     SymbolKind = "class"
	KindInterface SymbolKind = "interface"
	KindRecord    SymbolKind = "record"
	KindEnum      SymbolKind = "enum"
	KindMethod    SymbolKind = "method"
	KindFunction  SymbolKind = "function"
	KindField     SymbolKind = "field"
	KindConstant  SymbolKind = "constant"
	KindVariable  SymbolKind = "variable"
)

func (k SymbolKind) isType() bool {
	return k == KindClass || k == KindInterface || k == KindRecord || k == KindEnum
}

// Symbol is a declaration of the project.
//
// Qualified is "package.Type.member" in Java, "module.path.Type.member" in
// Python (the file path with dots) and "dir/file#Type.member" in TypeScript and
// JavaScript (the file path without extension). Overloads share one name.
//
// Node is the declaration itself. Decorators of Python and TypeScript are
// outside it, on its parent or before it.
type Symbol struct {
	Name      string
	Qualified string
	Kind      SymbolKind
	File      string
	Node      syntax.Node
	Owner     string // qualified name of the enclosing type, if any
	// Supertypes are the extended and implemented types as written.
	Supertypes []string
	// TypeName is the type of a field or variable and the return type of a
	// method or function, as written. Without an annotation it is the name of
	// what is called to build the value, such as "express.Router".
	TypeName string
	Abstract bool // an abstract class
}

// Import is one name a file brings in.
//
// Module is the Java package or type, the Python module (with its leading dots
// when relative) or the TypeScript and JavaScript specifier. Name is what is
// taken from it: empty for a whole module, "default" for a default import. An
// export of a local name has an empty Module.
type Import struct {
	Local    string // name used in this file; empty for a wildcard
	Module   string
	Name     string
	Wildcard bool
	Reexport bool // exported again by this TypeScript or JavaScript file
}

// extraction collects the declarations of one file.
type extraction struct{ file *File }

// add records a symbol of the given owner, or of the module when owner is nil,
// and returns it.
func (x extraction) add(owner *Symbol, s Symbol) *Symbol {
	s.File = x.file.Path
	switch {
	case owner != nil:
		s.Owner = owner.Qualified
		s.Qualified = owner.Qualified + "." + s.Name
	default:
		s.Qualified = x.qualify(s.Name)
	}
	x.file.Symbols = append(x.file.Symbols, s)
	return &s
}

// qualify returns the qualified name of a top-level declaration of the file.
func (x extraction) qualify(name string) string { return x.file.qualify(name) }

func (f *File) qualify(name string) string {
	switch {
	case f.Package == "":
		return name
	case f.Language == syntax.Java || f.Language == syntax.Python:
		return f.Package + "." + name
	default:
		return f.Package + "#" + name
	}
}

// extract fills the package, symbols and imports of a parsed file.
func extract(f *File) {
	x := extraction{file: f}
	switch f.Language {
	case syntax.Java:
		x.java(f.Tree.Root())
	case syntax.Python:
		x.python(f.Tree.Root())
	default:
		x.ecma(f.Tree.Root())
	}
}

// childOfKind returns the first child of one of the kinds.
func childOfKind(n syntax.Node, kinds ...string) syntax.Node {
	for _, c := range n.Children() {
		for _, k := range kinds {
			if c.Kind() == k {
				return c
			}
		}
	}
	return syntax.Node{}
}

// typeText returns the text of a type annotation without its colon.
func typeText(n syntax.Node) string {
	return strings.TrimSpace(strings.TrimPrefix(n.Text(), ":"))
}

func unquote(s string) string { return strings.Trim(s, "\"'`") }
