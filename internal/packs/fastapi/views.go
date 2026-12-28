package fastapi

import (
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// A class based view declares routes as methods of a class that a decorator
// binds to a router. FastAPI then fills the annotated attributes of the class,
// inherited ones included, on every request, as it does parameters.

// viewPackages ship a "cbv" decorator.
var viewPackages = []string{"fastapi_utils", "fastapi_restful", "fastapi_class", "fastapi_cbv"}

// viewDependencies reads what the class of a method brings to its routes.
func (a *analysis) viewDependencies(r *route, sig *signature) {
	class := r.handler.owner
	if class == nil || class.node.Parent().Kind() != "decorated_definition" {
		return
	}
	call, ok := a.viewDecorator(class)
	if !ok {
		return
	}
	if len(call.args) > 1 {
		a.gap(knowledge.GapDynamicRoute, class.name, class.file, call.node,
			"Routes named after methods of this class are not listed.")
	}
	lineage := a.code.lineage(class)
	var names []string
	found := map[string]*def{}
	for _, x := range slices.Backward(lineage) {
		if x.kind != defClass {
			continue
		}
		for _, n := range namedChildren(x.node.Field("body")) {
			if c := namedChildren(n); n.Kind() == "expression_statement" && len(c) == 1 {
				n = c[0]
			}
			name := n.Field("left").Text()
			if n.Kind() != "assignment" || n.Field("type").IsZero() || strings.HasPrefix(name, "_") ||
				strings.Contains(n.Field("type").Text(), "ClassVar") {
				continue
			}
			if _, seen := found[name]; !seen {
				names = append(names, name)
			}
			found[name] = &def{kind: defVariable, name: name, file: x.file, node: n, scope: x.scope, owner: x}
		}
	}
	for _, name := range names {
		field := found[name]
		p := parameter{name: name, node: field.node, annotation: convert(field.node.Field("type"))}
		if right := field.node.Field("right"); !right.IsZero() {
			p.value = convert(right)
		}
		at := &def{kind: defClass, name: field.owner.name, file: field.file, node: field.owner.node}
		a.parameter(r, at, field.scope, p, nil, sig, 0)
	}
}

// viewDecorator returns the decorator that binds a class to a router. Any
// other decorator with a router among its arguments is reported.
func (a *analysis) viewDecorator(class *def) (expr, bool) {
	for _, d := range namedChildren(class.node.Parent()) {
		if d.Kind() != "decorator" || len(namedChildren(d)) == 0 {
			continue
		}
		call := convert(namedChildren(d)[0])
		if call.kind != exprCall || call.base.kind != exprName || len(call.args) == 0 {
			continue
		}
		callee, ok := a.code.denote(class.scope, call.base.text)
		switch {
		case !ok:
		case callee.kind == defLibrary && libraryName(callee, viewPackages...) == "cbv":
			return call, true
		case callee.kind == defFunction && a.code.bindsViews(callee):
			return call, true
		}
		a.gap(knowledge.GapUnsupportedSyntax, call.base.text, class.file, d,
			"This decorator may give the routes of the class dependencies that are not read.")
	}
	return expr{}, false
}

// bindsViews recognises a project copy of the class based view decorator: its
// module rewrites the signature of the endpoints.
func (c *code) bindsViews(fn *def) bool {
	text, ok := c.ix.TextFile(fn.file)
	return ok && strings.Contains(text, "__signature__")
}
