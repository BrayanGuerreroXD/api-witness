package fastapi

import (
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// exprKind is the shape of a Python expression.
type exprKind int

const (
	exprOther     exprKind = iota
	exprName               // identifier or dotted attribute chain, in text
	exprAttr               // attribute of something that is not a name
	exprSubscript          // base[args]
	exprUnion              // a | b
	exprCall               // base(args, kw)
	exprString             // literal, in text
	exprNumber             // literal, in text
	exprBool               // True or False, in text
	exprNone
	exprList     // list, tuple or set, elements in args
	exprDict     // pairs as args: key, value, key, value
	exprEllipsis // ...
	exprConcat   // a + b
)

// expr is a parsed expression. Its node gives the lines it was written on.
type expr struct {
	kind exprKind
	text string
	base *expr
	args []expr
	kw   []keyword
	node syntax.Node
}

// keyword is one "name=value" argument.
type keyword struct {
	name  string
	value expr
	node  syntax.Node
}

func (e expr) zero() bool { return e.node.IsZero() }

// arg returns the value of a keyword argument.
func (e expr) arg(name string) (expr, bool) {
	for _, k := range e.kw {
		if k.name == name {
			return k.value, true
		}
	}
	return expr{}, false
}

// argAt returns a keyword argument, else the positional argument at position.
// A negative position means the argument is keyword only.
func (e expr) argAt(position int, name string) (expr, bool) {
	if v, ok := e.arg(name); ok {
		return v, true
	}
	if position >= 0 && position < len(e.args) {
		return e.args[position], true
	}
	return expr{}, false
}

// last is the final part of a dotted name.
func last(name string) string { return name[strings.LastIndex(name, ".")+1:] }

// convert builds an expression from a syntax node.
func convert(n syntax.Node) expr {
	e := expr{node: n}
	switch n.Kind() {
	case "identifier", "dotted_name":
		e.kind, e.text = exprName, n.Text()
	case "type", "parenthesized_expression", "await", "as_pattern_target":
		if c := namedChildren(n); len(c) > 0 {
			return convert(c[0])
		}
	case "attribute":
		object := convert(n.Field("object"))
		attribute := n.Field("attribute").Text()
		if object.kind == exprName {
			e.kind, e.text = exprName, object.text+"."+attribute
		} else {
			e.kind, e.text, e.base = exprAttr, attribute, &object
		}
	case "subscript", "generic_type":
		children := namedChildren(n)
		if len(children) == 0 {
			return e
		}
		base := convert(children[0])
		e.kind, e.base = exprSubscript, &base
		for _, c := range children[1:] {
			if c.Kind() == "type_parameter" {
				for _, inner := range namedChildren(c) {
					e.args = append(e.args, convert(inner))
				}
				continue
			}
			e.args = append(e.args, convert(c))
		}
	case "union_type", "binary_operator":
		operator := "|"
		for _, c := range n.Children() {
			if c.Kind() == "+" {
				operator = "+"
			} else if n.Kind() == "binary_operator" && c.Kind() == "-" {
				operator = "-"
			}
		}
		children := namedChildren(n)
		if operator == "-" || len(children) != 2 {
			return e
		}
		e.kind = exprUnion
		if operator == "+" {
			e.kind = exprConcat
		}
		for _, c := range children {
			side := convert(c)
			if side.kind == e.kind {
				e.args = append(e.args, side.args...)
			} else {
				e.args = append(e.args, side)
			}
		}
	case "call":
		convertCall(n, &e)
	case "string", "concatenated_string":
		return convertString(n)
	case "integer", "float":
		e.kind, e.text = exprNumber, strings.ReplaceAll(n.Text(), "_", "")
	case "unary_operator":
		if c := namedChildren(n); len(c) == 1 && strings.HasPrefix(n.Text(), "-") {
			if v := convert(c[0]); v.kind == exprNumber {
				e.kind, e.text = exprNumber, "-"+v.text
			}
		}
	case "true", "false":
		e.kind, e.text = exprBool, n.Text()
	case "none":
		e.kind, e.text = exprNone, "None"
	case "ellipsis":
		e.kind = exprEllipsis
	case "list", "tuple", "set", "expression_list":
		e.kind = exprList
		for _, c := range namedChildren(n) {
			e.args = append(e.args, convert(c))
		}
	case "dictionary":
		e.kind = exprDict
		for _, c := range namedChildren(n) {
			if c.Kind() == "pair" {
				e.args = append(e.args, convert(c.Field("key")), convert(c.Field("value")))
			}
		}
	}
	return e
}

func convertCall(n syntax.Node, e *expr) {
	function := convert(n.Field("function"))
	e.kind, e.base = exprCall, &function
	arguments := n.Field("arguments")
	if arguments.Kind() != "argument_list" { // a generator expression
		return
	}
	for _, c := range namedChildren(arguments) {
		if c.Kind() == "keyword_argument" {
			e.kw = append(e.kw, keyword{name: c.Field("name").Text(), value: convert(c.Field("value")), node: c})
			continue
		}
		e.args = append(e.args, convert(c))
	}
}

// convertString reads a literal. An f-string with substitutions becomes a
// concatenation of its parts.
func convertString(n syntax.Node) expr {
	e := expr{node: n, kind: exprString}
	if n.Kind() == "concatenated_string" {
		for _, c := range namedChildren(n) {
			part := convertString(c)
			if part.kind != exprString {
				return expr{node: n}
			}
			e.text += part.text
		}
		return e
	}
	var parts []expr
	formatted := false
	for _, c := range namedChildren(n) {
		switch c.Kind() {
		case "string_content":
			e.text += c.Text()
			parts = append(parts, expr{node: c, kind: exprString, text: c.Text()})
		case "interpolation":
			formatted = true
			inner := namedChildren(c)
			if len(inner) == 0 {
				return expr{node: n}
			}
			parts = append(parts, convert(inner[0]))
		}
	}
	if formatted {
		return expr{node: n, kind: exprConcat, args: parts}
	}
	return e
}

// namedChildren returns the named children that are not comments.
func namedChildren(n syntax.Node) []syntax.Node {
	children := n.NamedChildren()
	out := children[:0:0]
	for _, c := range children {
		if c.Kind() != "comment" {
			out = append(out, c)
		}
	}
	return out
}
