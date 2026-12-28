package spring

import (
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// annotation is one annotation as written.
type annotation struct {
	name string // simple name
	full string // as written
	node syntax.Node
	args map[string]syntax.Node // a single unnamed argument is "value"
}

type annotations []annotation

func simpleName(s string) string {
	if i := strings.IndexByte(s, '<'); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s[strings.LastIndex(s, ".")+1:])
}

func child(n syntax.Node, kind string) syntax.Node {
	for _, c := range n.Children() {
		if c.Kind() == kind {
			return c
		}
	}
	return syntax.Node{}
}

// annotationsOf returns the annotations in the modifiers of a declaration.
func annotationsOf(n syntax.Node) annotations {
	var out annotations
	for _, c := range child(n, "modifiers").NamedChildren() {
		if c.Kind() != "annotation" && c.Kind() != "marker_annotation" {
			continue
		}
		full := c.Field("name").Text()
		an := annotation{name: simpleName(full), full: full, node: c, args: map[string]syntax.Node{}}
		for _, arg := range c.Field("arguments").NamedChildren() {
			switch arg.Kind() {
			case "element_value_pair":
				an.args[arg.Field("key").Text()] = arg.Field("value")
			case "line_comment", "block_comment":
			default:
				an.args["value"] = arg
			}
		}
		out = append(out, an)
	}
	return out
}

// find returns the first annotation with one of the names.
func (as annotations) find(names ...string) (annotation, bool) {
	for _, a := range as {
		if slices.Contains(names, a.name) {
			return a, true
		}
	}
	return annotation{}, false
}

func (as annotations) has(names ...string) bool {
	_, ok := as.find(names...)
	return ok
}

// arg returns the first argument present among the keys.
func (a annotation) arg(keys ...string) (syntax.Node, bool) {
	for _, k := range keys {
		if n, ok := a.args[k]; ok {
			return n, true
		}
	}
	return syntax.Node{}, false
}

// elements returns the values of a single value or of an array value.
func elements(n syntax.Node) []syntax.Node {
	if n.Kind() != "element_value_array_initializer" && n.Kind() != "array_initializer" {
		return []syntax.Node{n}
	}
	var out []syntax.Node
	for _, c := range n.NamedChildren() {
		if !strings.HasSuffix(c.Kind(), "comment") {
			out = append(out, c)
		}
	}
	return out
}
