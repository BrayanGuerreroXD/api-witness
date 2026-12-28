package fastapi

import (
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// maxDepth bounds chains of aliases, includes, dependencies and calls.
const maxDepth = 8

// code is the Python part of an index.
type code struct {
	ix      *reader.Index
	modules map[string]*scope
	strings map[string]*syntax.Tree // parsed forward references
	schemas map[string]*schema      // models to describe, by name
	byName  bool                    // models are read without their aliases
	used    []setting               // defaults taken for settings, in order
	v1      bool                    // the project uses Pydantic 1
	names   map[string]string       // schema name of each model
}

func newCode(ix *reader.Index) *code {
	return &code{ix: ix, modules: map[string]*scope{}, strings: map[string]*syntax.Tree{}}
}

// module returns the top scope of a file.
func (c *code) module(file string) *scope {
	s, ok := c.modules[file]
	if !ok {
		s = &scope{file: file}
		c.modules[file] = s
	}
	return s
}

// files returns the Python files of the application, sorted: tests are not part
// of the API.
func (c *code) files() []string {
	return slices.DeleteFunc(c.ix.Files(), func(p string) bool {
		f, ok := c.ix.File(p)
		return isTestFile(p) || !ok || f.Language != syntax.Python || f.Tree == nil
	})
}

// denote says what a dotted name means in a scope. It reports false for a name
// that is neither declared in the project nor imported.
func (c *code) denote(s *scope, name string) (*def, bool) {
	head, rest, dotted := strings.Cut(name, ".")
	if head == "self" || head == "cls" {
		if class := s.enclosingClass(); class != nil {
			if !dotted {
				return class, true
			}
			return c.member(class, rest, 0)
		}
	}
	if d, ok := s.local(head); ok {
		if !dotted {
			return d, true
		}
		if d.kind == defClass {
			return c.member(d, rest, 0)
		}
		return nil, false
	}
	if sym, ok := c.ix.Resolve(s.file, name); ok && (dotted || sym.Owner == "") {
		return c.fromSymbol(sym), true
	}
	if full, ok := c.library(s.file, name); ok {
		return &def{kind: defLibrary, name: full}, true
	}
	return nil, false
}

func (s *scope) enclosingClass() *def {
	for ; s != nil; s = s.parent {
		if s.class != nil {
			return s.class
		}
	}
	return nil
}

// fromSymbol turns a symbol of the index into a definition.
func (c *code) fromSymbol(sym reader.Symbol) *def {
	d := &def{name: sym.Name, file: sym.File, node: sym.Node, scope: c.module(sym.File)}
	switch sym.Kind {
	case reader.KindClass, reader.KindEnum:
		d.kind = defClass
	case reader.KindFunction, reader.KindMethod:
		d.kind = defFunction
	default:
		d.kind = defVariable
	}
	if sym.Owner != "" {
		if owner, ok := c.ix.Symbol(sym.Owner); ok {
			d.owner = c.fromSymbol(owner)
		}
	}
	return d
}

// library returns the dotted path of an imported name that the project does
// not declare. A name with no import may come from "from x import *".
func (c *code) library(file, name string) (string, bool) {
	f, ok := c.ix.File(file)
	if !ok {
		return "", false
	}
	var best *reader.Import
	for i, imp := range f.Imports {
		if imp.Local != "" && (name == imp.Local || strings.HasPrefix(name, imp.Local+".")) &&
			(best == nil || len(imp.Local) > len(best.Local)) {
			best = &f.Imports[i]
		}
	}
	if best != nil {
		full := best.Module
		if best.Name != "" {
			full += "." + best.Name
		}
		return full + name[len(best.Local):], true
	}
	if builtins[name] {
		return "builtins." + name, true
	}
	for _, imp := range f.Imports {
		if imp.Wildcard && !strings.HasPrefix(imp.Module, ".") {
			return imp.Module + "." + name, true
		}
	}
	return "", false
}

var builtins = map[string]bool{
	"str": true, "int": true, "float": true, "bool": true, "bytes": true, "dict": true, "list": true,
	"set": true, "tuple": true, "frozenset": true, "object": true, "Exception": true, "ValueError": true,
	"KeyError": true, "RuntimeError": true, "LookupError": true, "PermissionError": true, "TypeError": true,
}

// libraryName is the final name of a definition imported from one of the given
// top packages, or "".
func libraryName(d *def, packages ...string) string {
	if d == nil || d.kind != defLibrary {
		return ""
	}
	top, _, _ := strings.Cut(d.name, ".")
	if !slices.Contains(packages, top) {
		return ""
	}
	return last(d.name)
}

// member finds an attribute of a project class or of its project bases.
func (c *code) member(class *def, name string, depth int) (*def, bool) {
	if depth > maxDepth || class == nil {
		return nil, false
	}
	head, rest, dotted := strings.Cut(name, ".")
	for _, n := range namedChildren(class.node.Field("body")) {
		if n.Kind() == "decorated_definition" {
			n = n.Field("definition")
		}
		if n.Kind() == "expression_statement" {
			if x := namedChildren(n); len(x) > 0 {
				n = x[0]
			}
		}
		d := &def{name: head, file: class.file, node: n, scope: class.scope, owner: class}
		switch {
		case n.Kind() == "function_definition" && n.Field("name").Text() == head:
			d.kind = defFunction
		case n.Kind() == "class_definition" && n.Field("name").Text() == head:
			d.kind, d.owner = defClass, nil
		case n.Kind() == "assignment" && n.Field("left").Text() == head:
			d.kind = defVariable
		default:
			continue
		}
		if !dotted {
			return d, true
		}
		if d.kind == defClass {
			return c.member(d, rest, depth+1)
		}
		return nil, false
	}
	for _, base := range c.bases(class) {
		if base.kind == defClass {
			if d, ok := c.member(base, name, depth+1); ok {
				return d, true
			}
		}
	}
	return nil, false
}

// bases returns what a class extends. "Base[T]" counts as Base.
func (c *code) bases(class *def) []*def {
	var out []*def
	for _, n := range namedChildren(class.node.Field("superclasses")) {
		if n.Kind() == "keyword_argument" {
			continue
		}
		e := convert(n)
		if e.kind == exprSubscript {
			e = *e.base
		}
		if e.kind != exprName {
			continue
		}
		if d, ok := c.denote(class.scope, e.text); ok && (d.kind != defClass || d.key() != class.key()) {
			out = append(out, d)
		}
	}
	return out
}

// lineage returns a class and everything it extends, nearest first. Library
// bases are included as they are named.
func (c *code) lineage(class *def) []*def {
	out := []*def{class}
	seen := map[key]bool{}
	for i := 0; i < len(out) && i < 64; i++ {
		if out[i].kind != defClass {
			continue
		}
		for _, b := range c.bases(out[i]) {
			if b.kind == defClass {
				if seen[b.key()] {
					continue
				}
				seen[b.key()] = true
			}
			out = append(out, b)
		}
	}
	return out
}

// extends reports whether a class derives from a library class of one of the
// packages with one of the names.
func (c *code) extends(class *def, packages []string, names ...string) (string, bool) {
	for _, d := range c.lineage(class) {
		if n := libraryName(d, packages...); n != "" && slices.Contains(names, n) {
			return n, true
		}
	}
	return "", false
}

// isTestFile reports whether a path holds test code.
func isTestFile(file string) bool {
	parts := strings.Split(file, "/")
	for _, dir := range parts[:len(parts)-1] {
		if dir == "tests" || dir == "test" {
			return true
		}
	}
	base := parts[len(parts)-1]
	return base == "conftest.py" || strings.HasPrefix(base, "test_") || strings.HasSuffix(base, "_test.py")
}
