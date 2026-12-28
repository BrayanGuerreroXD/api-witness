package express

import (
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// The budgets are counted in steps, not time, so that results do not depend on
// the machine.
const (
	// maxEvaluation bounds the expressions read to answer one question.
	maxEvaluation = 20000
	// maxFollowed bounds the functions followed for one operation.
	maxFollowed = 2000
	// maxErrors bounds the errors followed for one operation.
	maxErrors = 500
)

// spot identifies a node of a file.
type spot struct {
	path       string
	start, end int
	kind       string
}

func spotOf(f *file, n node) spot {
	r := n.Range()
	return spot{f.path, r.StartByte, r.EndByte, n.Kind()}
}

// eval reads an expression in the scope it is written in. An expression read
// without bindings is read once; one that depends on itself is unknown.
func (a *analysis) eval(f *file, n node, e env, depth int) value {
	if f == nil || n.IsZero() || depth > maxDepth {
		return unknown()
	}
	var at spot
	if len(e) == 0 {
		at = spotOf(f, n)
		if v, ok := a.memo[at]; ok {
			return v
		}
	}
	if a.active == 0 {
		a.steps = 0
	}
	if a.steps++; a.steps > maxEvaluation {
		a.gap(knowledge.GapLimitReached, excerpt(n), "This expression takes too many steps to read.", "", a.line(f, n, ""))
		return unknown()
	}
	if len(e) == 0 {
		a.memo[at] = unknown() // guards cycles
	}
	a.active++
	v := a.evaluate(f, n, e, depth)
	a.active--
	if len(e) == 0 {
		if a.steps > maxEvaluation {
			delete(a.memo, at)
		} else {
			a.memo[at] = v
		}
	}
	return v
}

// excerpt is the first line of an expression, shortened.
func excerpt(n node) string {
	text, _, _ := strings.Cut(n.Text(), "\n")
	return text[:min(len(text), 40)]
}

// declaring returns the statements of a block that introduce each name.
func (a *analysis) declaring(f *file, block node) map[string][]node {
	at := spotOf(f, block)
	if found, ok := a.scopes[at]; ok {
		return found
	}
	out := map[string][]node{}
	for _, s := range block.NamedChildren() {
		d := s
		if d.Kind() == "export_statement" {
			d = d.Field("declaration")
		}
		add := func(name string) { out[name] = append(out[name], s) }
		switch d.Kind() {
		case "function_declaration", "generator_function_declaration", "class_declaration", "abstract_class_declaration":
			add(d.Field("name").Text())
		case "import_statement":
			each(child(d, "import_clause"), func(n node) bool {
				if n.Kind() == "identifier" {
					add(n.Text())
				}
				return true
			})
		case "lexical_declaration", "variable_declaration":
			for _, v := range d.NamedChildren() {
				each(v.Field("name"), func(n node) bool {
					switch n.Kind() {
					case "identifier", "shorthand_property_identifier_pattern":
						add(n.Text())
					}
					return true
				})
			}
		}
	}
	a.scopes[at] = out
	return out
}

// site is one call of a function of the project.
type site struct {
	file *file
	args []node
}

// sites returns the calls of a function. Every call of the project is resolved
// once, the first time one is asked for.
func (a *analysis) sites(files []*file, fn spot) []site {
	if a.calls == nil {
		a.calls = map[spot][]site{}
		for _, caller := range files {
			each(caller.root, func(c node) bool {
				if c.Kind() != "call_expression" || a.ctx.Err() != nil {
					return true
				}
				callee := c.Field("function")
				k := callee.Kind()
				args := arguments(c)
				if len(args) == 0 || k != "identifier" && k != "member_expression" {
					return true
				}
				if v := a.eval(caller, callee, nil, 0); v.kind == vFunc {
					at := spotOf(v.file, v.node)
					a.calls[at] = append(a.calls[at], site{caller, args})
				}
				return true
			})
		}
	}
	return a.calls[fn]
}
