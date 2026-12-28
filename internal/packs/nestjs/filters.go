package nestjs

import (
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// site is a place where a filter states a status.
type site struct {
	status int
	ref    knowledge.SourceRef
}

// filtersOf lists the filters of a route in the order Nest tries them: those of
// the handler, the controller and the application, each from the last one.
func (a *analysis) filtersOf(r route) []component {
	out := a.applied(r, "UseFilters") // the controller first
	slices.Reverse(out)
	global := append(append([]component{}, a.graph.filters...), a.app.filters...)
	slices.Reverse(global)
	return append(out, global...)
}

// filterFor returns the filter that takes something thrown. A filter whose
// class cannot be read is assumed to take it.
func (a *analysis) filterFor(r route, keys []string) (component, bool) {
	for _, f := range a.filtersOf(r) {
		if f.class == nil {
			return f, true
		}
		var d decorator
		for _, t := range a.lineage(f.class) {
			if x, ok := t.decorators.find("Catch"); ok {
				d = x
				break
			}
		}
		if len(d.args) == 0 {
			return f, true
		}
		for _, n := range d.args {
			key := ""
			if c := a.resolve(f.class.file, n.Text()); c != nil {
				key = "p:" + c.qualified
			} else {
				_, key = a.origin(f.class.file, n.Text())
			}
			if slices.Contains(keys, key) {
				return f, true
			}
		}
	}
	return component{}, false
}

// filterStatuses reads the statuses a filter answers. No sites and ok means
// that the status is left as it was.
func (a *analysis) filterStatuses(c *class, x raised) ([]site, knowledge.SourceRef, bool) {
	m, found := a.method(c, "catch")
	if !found {
		return nil, a.ref(c.file, c.node.Field("name"), c.name), !c.super().IsZero()
	}
	symbol := c.name + ".catch"
	file := m.owner.file
	at := a.ref(file, m.node.Field("name"), symbol)
	caught := ""
	if p := m.node.Field("parameters").NamedChildren(); len(p) > 0 {
		caught = p[0].Field("pattern").Text()
	}
	body := m.node.Field("body")
	locals := localsOf(body)
	var out []site
	ok, delegated := true, false
	visit(body, func(n syntax.Node) bool {
		if n.Kind() != "call_expression" {
			return true
		}
		fn, args := n.Field("function"), arguments(n)
		if fn.Field("object").Kind() == "super" {
			delegated = true
			return true
		}
		var expression syntax.Node
		switch name := fn.Field("property").Text(); {
		case (name == "status" || name == "sendStatus" || name == "code") && len(args) == 1:
			expression = args[0]
		case name == "reply" && len(args) == 3:
			expression = args[2]
		default:
			return true
		}
		status, known := a.filterStatus(file, expression, locals, caught, x, 0)
		if !known {
			ok = false
			return true
		}
		out = append(out, site{status, a.ref(file, n, symbol)})
		return true
	})
	if len(out) == 0 && !delegated {
		ok = false
	}
	return out, at, ok
}

// filterStatus computes the status expression of a filter for one exception.
func (a *analysis) filterStatus(file string, n syntax.Node, locals map[string]syntax.Node, caught string,
	x raised, depth int) (int, bool) {
	n = unwrap(n)
	if depth > maxDepth {
		return 0, false
	}
	switch n.Kind() {
	case "identifier":
		if v, ok := locals[n.Text()]; ok {
			return a.filterStatus(file, v, locals, caught, x, depth+1)
		}
	case "call_expression":
		fn := n.Field("function")
		if fn.Field("object").Text() == caught && fn.Field("property").Text() == "getStatus" {
			return x.status, x.known
		}
	case "ternary_expression":
		test := n.Field("condition")
		if test.Kind() == "binary_expression" && test.Field("operator").Text() == "instanceof" &&
			test.Field("left").Text() == caught {
			_, name := a.origin(file, test.Field("right").Text())
			if c := a.resolve(file, test.Field("right").Text()); c != nil {
				name = "p:" + c.qualified
			}
			branch := n.Field("alternative")
			if slices.Contains(x.keys, name) {
				branch = n.Field("consequence")
			}
			return a.filterStatus(file, branch, locals, caught, x, depth+1)
		}
	}
	return a.status(file, n, locals)
}
