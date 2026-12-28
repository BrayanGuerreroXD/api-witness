package fastapi

import (
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// mount adds a sub-application, which keeps its own handlers and dependencies.
func (w *walk) mount(reg *registration, prefix string, parts []knowledge.SourceRef, depth int) {
	p, ok := reg.call.argAt(0, "path")
	child, has := reg.call.argAt(1, "app")
	if !ok || !has {
		return
	}
	targets := w.code.routersOf(w.col, reg.scope, child, 0)
	if len(targets) == 0 {
		return // static files and other applications
	}
	added, readable := w.code.text(reg.scope, p, 0)
	if !readable {
		w.dynamicGap(reg.scope.file, p)
		return
	}
	parts = append(slices.Clip(parts), w.ix.Ref(reg.scope.file, p.node, ""))
	for _, t := range targets {
		w.router(t, prefix+strings.TrimRight(added, "/"), nil, parts, t, depth+1)
	}
}

func (a *analysis) dynamicGap(file string, e expr) {
	a.dynamic = true
	a.gap(knowledge.GapDynamicRoute, e.node.Text(), file, e.node,
		"The path cannot be read from the source; the routes under it are not listed.")
}

func (w *walk) route(reg *registration, prefix string, deps []depUse, parts []knowledge.SourceRef, app *router) {
	p, ok := reg.call.argAt(0, "path")
	if !ok {
		return
	}
	path, readable := w.code.text(reg.scope, p, 0)
	if !readable {
		w.dynamicGap(reg.scope.file, p)
		return
	}
	full := converter.ReplaceAllString(prefix+path, "{$1}")
	if !strings.HasPrefix(full, "/") {
		full = "/" + full
	}
	handler := reg.fn
	if reg.method == "add_api_route" {
		endpoint, ok := reg.call.argAt(1, "endpoint")
		if ok {
			handler = w.callable(reg.scope, endpoint)
		}
		if handler == nil {
			w.gap(knowledge.GapDynamicDispatch, full, reg.scope.file, reg.node,
				"The function that serves this route cannot be resolved.")
			return
		}
	}
	var methods []string
	if verb, ok := verbs[reg.method]; ok {
		methods = []string{verb}
	} else if list, ok := reg.call.arg("methods"); ok {
		for _, m := range list.args {
			name, readable := w.code.text(reg.scope, m, 0)
			if !readable {
				w.dynamicGap(reg.scope.file, list)
				return
			}
			methods = append(methods, strings.ToUpper(name))
		}
		slices.Sort(methods)
	} else {
		methods = []string{"GET"}
	}
	for _, method := range methods {
		id := knowledge.OperationID(method, full)
		if w.seen[id] {
			continue
		}
		w.seen[id] = true
		w.out = append(w.out, &route{
			method: method, path: full, handler: handler, call: reg.call, node: reg.node,
			scope: reg.scope, file: reg.scope.file, parts: parts, app: app,
			deps: append(slices.Clip(deps), w.dependencyList(reg.scope, reg.call)...),
		})
	}
}

// dependencyList reads "dependencies=[Depends(x)]".
func (a *analysis) dependencyList(s *scope, call expr) []depUse {
	list, ok := call.arg("dependencies")
	if !ok {
		return nil
	}
	if list.kind == exprName {
		if value, at, found := a.code.constant(s, list.text); found {
			list, s = value, at
		}
	}
	var out []depUse
	for _, e := range list.args {
		if a.code.isDepends(s, e) {
			out = append(out, depUse{e: e, s: s, where: a.ix.Ref(s.file, e.node, "")})
		}
	}
	return out
}

// libraryRouter reports a route decorator on a router a library builds, such as
// a subclass shipped by an extension.
func (a *analysis) libraryRouter(reg *registration, d *def) (string, bool) {
	path, ok := reg.call.argAt(0, "path")
	if !ok || !isRoute(reg) || path.kind != exprString || !strings.HasPrefix(path.text, "/") || d == nil {
		return "", false
	}
	if d.kind == defLibrary {
		return reg.target, true
	}
	value := d.value()
	if value.kind != exprCall || !strings.Contains(last(value.base.text), "Router") {
		return "", false
	}
	built, ok := a.code.denote(d.scope, value.base.text)
	return last(value.base.text), ok && built.kind == defLibrary
}
