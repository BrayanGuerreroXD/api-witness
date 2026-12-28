package nestjs

import (
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// decorator is one "@name(args)".
type decorator struct {
	name   string // as exported by its library, else as written
	module string // the library it is imported from; empty for the project
	args   []syntax.Node
	node   syntax.Node
}

type decorators []decorator

// find returns the first decorator of the framework with one of the names.
func (d decorators) find(names ...string) (decorator, bool) {
	for _, x := range d {
		if strings.HasPrefix(x.module, "@nestjs/") && slices.Contains(names, x.name) {
			return x, true
		}
	}
	return decorator{}, false
}

func (d decorator) arg(i int) syntax.Node {
	if i >= 0 && i < len(d.args) {
		return d.args[i]
	}
	return syntax.Node{}
}

// arguments returns the arguments of a call or of "new".
func arguments(n syntax.Node) []syntax.Node {
	var out []syntax.Node
	for _, c := range n.Field("arguments").NamedChildren() {
		if c.Kind() != "comment" {
			out = append(out, c)
		}
	}
	return out
}

// decorator reads a decorator node of a file.
func (a *analysis) decorator(file string, n syntax.Node) decorator {
	children := n.NamedChildren()
	if len(children) == 0 {
		return decorator{node: n}
	}
	expression, out := children[0], decorator{node: n}
	if expression.Kind() == "call_expression" {
		out.args = arguments(expression)
		expression = expression.Field("function")
	}
	out.module, out.name = a.origin(file, expression.Text())
	return out
}

func childrenOfKind(n syntax.Node, kind string) []syntax.Node {
	var out []syntax.Node
	for _, c := range n.NamedChildren() {
		if c.Kind() == kind {
			out = append(out, c)
		}
	}
	return out
}

func childOf(n syntax.Node, kind string) syntax.Node {
	for _, c := range n.NamedChildren() {
		if c.Kind() == kind {
			return c
		}
	}
	return syntax.Node{}
}

func hasToken(n syntax.Node, token string) bool {
	return slices.ContainsFunc(n.Children(), func(c syntax.Node) bool { return c.Kind() == token })
}

func unquote(s string) string { return strings.Trim(s, "\"'`") }

// callee returns what a call calls. "await a.b<T>()" parses with the await on
// the function.
func callee(n syntax.Node) syntax.Node { return unwrap(n.Field("function")) }

// unwrap removes what does not change a value.
func unwrap(n syntax.Node) syntax.Node {
	for {
		switch n.Kind() {
		case "as_expression", "satisfies_expression", "parenthesized_expression", "non_null_expression", "await_expression":
			if c := n.NamedChildren(); len(c) > 0 {
				n = c[0]
				continue
			}
		}
		return n
	}
}

// pair returns the value of a property of an object literal, and whether the
// literal has parts that cannot be read.
func property(object syntax.Node, key string) (value syntax.Node, open bool) {
	for _, c := range object.NamedChildren() {
		switch c.Kind() {
		case "pair":
			if unquote(c.Field("key").Text()) == key {
				value = c.Field("value")
			}
		case "shorthand_property_identifier":
			if c.Text() == key {
				value = c
			}
		case "spread_element":
			open = true
		}
	}
	return value, open
}

// visit calls fn for a node and everything below it, until fn says no.
func visit(n syntax.Node, fn func(syntax.Node) bool) {
	if n.IsZero() || !fn(n) {
		return
	}
	for _, c := range n.NamedChildren() {
		visit(c, fn)
	}
}
