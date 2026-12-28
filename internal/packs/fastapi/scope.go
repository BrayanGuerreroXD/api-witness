package fastapi

import "github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"

// scope is where a name is read: a module, or a function inside it.
type scope struct {
	file   string
	fn     syntax.Node // zero for the module
	class  *def        // enclosing class of a method
	parent *scope
	locals map[string]*def
}

// defKind says what a definition is.
type defKind int

const (
	defClass defKind = iota
	defFunction
	defVariable
	defParam
	defLibrary // imported from outside the project, name holds the dotted path
)

// def is what a name denotes. node is the class_definition,
// function_definition, assignment or parameter.
type def struct {
	kind  defKind
	name  string
	file  string
	node  syntax.Node
	scope *scope // where it is written
	owner *def   // class of a method or field
}

// key identifies a definition of the project.
type key struct {
	file string
	at   int
}

func (d *def) key() key { return key{d.file, d.node.Range().StartByte} }

// symbol is the name used in facts: "function" or "Class.method".
func (d *def) symbol() string {
	if d.owner != nil {
		return d.owner.name + "." + d.name
	}
	return d.name
}

// value returns the right side of a variable.
func (d *def) value() expr {
	if d.kind != defVariable {
		return expr{}
	}
	return convert(d.node.Field("right"))
}

// local looks a name up in the function scopes.
func (s *scope) local(name string) (*def, bool) {
	for ; s != nil && !s.fn.IsZero(); s = s.parent {
		if s.locals == nil {
			s.collect()
		}
		if d, ok := s.locals[name]; ok {
			return d, true
		}
	}
	return nil, false
}

// collect records the parameters and local declarations of a function.
func (s *scope) collect() {
	s.locals = map[string]*def{}
	for _, p := range parameters(s.fn) {
		s.locals[p.name] = &def{kind: defParam, name: p.name, file: s.file, node: p.node, scope: s}
	}
	s.collectIn(s.fn.Field("body"))
}

func (s *scope) collectIn(n syntax.Node) {
	for _, c := range namedChildren(n) {
		switch c.Kind() {
		case "class_definition", "function_definition":
			kind := defClass
			if c.Kind() == "function_definition" {
				kind = defFunction
			}
			name := c.Field("name").Text()
			s.locals[name] = &def{kind: kind, name: name, file: s.file, node: c, scope: s}
		case "assignment":
			if left := c.Field("left"); left.Kind() == "identifier" {
				if _, seen := s.locals[left.Text()]; !seen {
					s.locals[left.Text()] = &def{kind: defVariable, name: left.Text(), file: s.file, node: c, scope: s}
				}
			}
		case "lambda":
		default:
			s.collectIn(c)
		}
	}
}

// child opens the scope of a function written in s.
func (s *scope) child(fn syntax.Node, class *def) *scope {
	return &scope{file: s.file, fn: fn, class: class, parent: s}
}

// parameter is one declared parameter of a function.
type parameter struct {
	name       string
	annotation expr // zero when not annotated
	value      expr // default, zero when absent
	node       syntax.Node
}

// parameters lists the named parameters, without *args and **kwargs.
func parameters(fn syntax.Node) []parameter {
	var out []parameter
	for _, p := range namedChildren(fn.Field("parameters")) {
		x := parameter{node: p}
		switch p.Kind() {
		case "identifier":
			x.name = p.Text()
		case "typed_parameter":
			c := namedChildren(p)
			if len(c) == 0 || c[0].Kind() != "identifier" {
				continue
			}
			x.name, x.annotation = c[0].Text(), convert(p.Field("type"))
		case "default_parameter", "typed_default_parameter":
			x.name, x.value = p.Field("name").Text(), convert(p.Field("value"))
			if t := p.Field("type"); !t.IsZero() {
				x.annotation = convert(t)
			}
		default:
			continue
		}
		out = append(out, x)
	}
	return out
}
