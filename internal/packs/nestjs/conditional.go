package nestjs

import (
	"maps"
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// branches returns the entries a conditional expression chooses between; nil
// for an expression that is not conditional. A zero node chooses nothing.
func branches(n syntax.Node) []syntax.Node {
	n = unwrap(n)
	var sides []syntax.Node
	switch {
	case n.Kind() == "ternary_expression":
		sides = []syntax.Node{n.Field("consequence"), n.Field("alternative")}
	case n.Kind() == "binary_expression" && n.Field("operator").Text() == "&&":
		sides = []syntax.Node{n.Field("right"), {}}
	default:
		return nil
	}
	var out []syntax.Node
	for _, s := range sides {
		if inner := branches(s); inner != nil {
			out = append(out, inner...)
		} else {
			out = append(out, unwrap(s))
		}
	}
	return out
}

func (g *graph) fork() *graph {
	out := *g
	out.controllers = slices.Clone(g.controllers)
	out.providers, out.prefixes = maps.Clone(g.providers), maps.Clone(g.prefixes)
	out.moduleOf, out.visited = maps.Clone(g.moduleOf), maps.Clone(g.visited)
	out.dynamic = maps.Clone(g.dynamic)
	return &out
}

// conditional registers what every branch registers. The rest depends on the
// running application: a controller is reported and not listed, and a token
// provided differently has no known class.
func (a *analysis) conditional(m *class, file, key string, choice syntax.Node, sides []syntax.Node, depth int) {
	base := a.graph
	var results []*graph
	for _, side := range sides {
		a.graph = base.fork()
		if !side.IsZero() && side.Text() != "undefined" && side.Text() != "null" {
			a.register(m, file, key, side, depth+1)
		}
		results = append(results, a.graph)
	}
	a.graph = base
	source := a.ref(file, choice, m.name)
	for _, r := range results {
		base.open = base.open || r.open
		for _, c := range r.controllers {
			if slices.Contains(base.controllers, c) {
				continue
			}
			if slices.ContainsFunc(results, func(o *graph) bool { return !slices.Contains(o.controllers, c) }) {
				base.chosen = append(base.chosen, choiceOf{c, source})
				continue
			}
			base.controllers = append(base.controllers, c)
			base.moduleOf[c] = r.moduleOf[c]
		}
		for token, p := range r.providers {
			if have, ok := base.providers[token]; ok && (have.choice || have == p) {
				continue
			}
			same := !slices.ContainsFunc(results, func(o *graph) bool { return o.providers[token] != p })
			if !same {
				p = provider{opaque: true, choice: true, ref: source}
			}
			base.providers[token] = p
		}
		maps.Copy(base.prefixes, r.prefixes)
	}
	for c := range results[0].visited {
		if !slices.ContainsFunc(results, func(o *graph) bool { return !o.visited[c] }) {
			base.visited[c] = true
		}
	}
	base.pipes = common(base.pipes, results, func(g *graph) []component { return g.pipes })
	base.filters = common(base.filters, results, func(g *graph) []component { return g.filters })
	base.guards = common(base.guards, results, func(g *graph) []component { return g.guards })
	base.interceptors = common(base.interceptors, results, func(g *graph) []component { return g.interceptors })
}

// common adds the components that every branch adds.
func common(base []component, results []*graph, of func(*graph) []component) []component {
	has := func(list []component, name string) bool {
		return slices.ContainsFunc(list, func(c component) bool { return c.name == name })
	}
	out := slices.Clone(base)
	for _, c := range of(results[0])[len(base):] {
		if !slices.ContainsFunc(results, func(o *graph) bool { return !has(of(o)[len(base):], c.name) }) {
			out = append(out, c)
		}
	}
	return out
}

// choiceOf is a controller registered only under a condition.
type choiceOf struct {
	controller *class
	source     knowledge.SourceRef
}

// chosenGaps reports the controllers that a condition may register.
func (a *analysis) chosenGaps() {
	for _, c := range a.graph.chosen {
		a.seen["registered "+classKey(c.controller.file, c.controller.node)] = true
		if slices.Contains(a.graph.controllers, c.controller) {
			continue
		}
		at := a.ref(c.controller.file, c.controller.node.Field("name"), c.controller.name)
		a.gap(knowledge.GapDynamicDispatch, "conditional registration",
			"A condition chosen at run time decides whether these controllers are registered; their routes are not listed.",
			"", c.source, at)
	}
}
