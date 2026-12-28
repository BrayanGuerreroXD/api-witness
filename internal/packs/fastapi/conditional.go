package fastapi

import (
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// conditionalValue records an assignment under an "if" that changes where an
// application serves its routes.
func (c *code) conditionalValue(out *collection, n nodeT, file string) {
	left := n.Field("left").Text()
	for p := n.Parent(); !p.IsZero() && p.Kind() != "function_definition"; p = p.Parent() {
		if p.Kind() != "if_statement" {
			continue
		}
		test := p.Field("condition").Text()
		switch {
		case strings.Contains(test, "__name__") || strings.Contains(test, "TYPE_CHECKING"):
		case strings.HasSuffix(left, `"root_path"]`) || strings.HasSuffix(left, `'root_path']`) ||
			strings.HasSuffix(left, ".root_path"):
			out.rootPaths = append(out.rootPaths, condition{file: file, node: n})
		default:
			out.reassigned[file+":"+left] = condition{file: file, node: n}
		}
		return
	}
}

// rootPathCondition records "FastAPI(root_path=a if b else c)".
func (out *collection) rootPathCondition(call expr, file string) {
	for _, k := range call.kw {
		if k.name == "root_path" && k.value.node.Kind() == "conditional_expression" {
			out.rootPaths = append(out.rootPaths, condition{file: file, node: k.node})
		}
	}
}

// assumeRootPaths reports a path that depends on a condition.
func (a *analysis) assumeRootPaths(operation string) {
	for _, c := range a.rootPaths {
		a.assume("root_path:"+c.file, operation, knowledge.Gap{
			Reason: knowledge.GapDynamicRoute, Symbol: "root_path",
			Message: "The application is served under a path that depends on a condition.",
			Source:  a.ix.Ref(c.file, c.node, "root_path"),
		}, c.file)
	}
}

// reassignedUnder returns the conditions that may give a constant used as a
// prefix another value.
func (w *walk) reassignedUnder(s *scope, e expr) []condition {
	if e.kind != exprName {
		return nil
	}
	d, ok := w.code.denote(s, e.text)
	if !ok || d.kind != defVariable {
		return nil
	}
	if c, ok := w.col.reassigned[d.file+":"+d.name]; ok {
		return []condition{c}
	}
	return nil
}
