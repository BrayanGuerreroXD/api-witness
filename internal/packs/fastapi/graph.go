package fastapi

import (
	"regexp"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// depUse is one dependency attached to an application, router, inclusion,
// route or parameter.
type depUse struct {
	e     expr   // the Depends(...) or Security(...) call
	s     *scope // where it is read
	where knowledge.SourceRef
}

// route is one operation as registered.
type route struct {
	method, path string
	handler      *def
	call         expr        // decorator or add_api_route call
	node         syntax.Node // the decorator or the call
	scope        *scope
	file         string
	parts        []knowledge.SourceRef // prefixes and defaults written elsewhere
	settings     []setting             // defaults its path rests on
	conditions   []condition           // conditions its registration rests on
	deps         []depUse
	app          *router // nil when no application reaches the router
}

var converter = regexp.MustCompile(`\{(\w+):[^}]*\}`)

// routes resolves every registration and returns the operations, in order of
// registration. The first registration of a method and path wins, as in
// FastAPI.
func (a *analysis) routes() []*route {
	col := a.code.collectRouters()
	a.rootPaths = col.rootPaths
	a.handlers = map[*router][]handlerReg{}
	for _, reg := range col.regs {
		a.attach(col, reg)
	}
	var roots []*router
	for _, r := range col.routers {
		if r.isApp && !r.nested {
			roots = append(roots, r)
		}
	}
	appless := len(roots) == 0
	if appless {
		for _, r := range col.routers {
			if !r.nested {
				roots = append(roots, r)
			}
		}
	}
	w := &walk{analysis: a, col: col, seen: map[string]bool{}, visited: map[*router]bool{}}
	for _, r := range roots {
		app := r
		if appless {
			app = nil
		}
		w.router(r, "", nil, via{}, app, 0)
	}
	// A router nothing registers is served only if something dynamic adds it.
	if !a.dynamic {
		for _, r := range col.routers {
			if !w.visited[r] && slices.ContainsFunc(r.regs, isRoute) {
				a.gap(knowledge.GapDynamicRoute, r.name, r.file, r.at,
					"Routes of this router are not listed: nothing that could be read includes it.")
			}
		}
	}
	return w.out
}

func isRoute(reg *registration) bool {
	_, verb := verbs[reg.method]
	return verb || reg.method == "api_route" || reg.method == "add_api_route"
}

// attach gives a registration to the routers it is called on.
func (a *analysis) attach(col *collection, reg *registration) {
	targets := a.code.routersOf(col, reg.scope, expr{kind: exprName, text: reg.target, node: reg.node}, 0)
	if reg.loop && (reg.method == "include_router" || reg.method == "add_api_route") {
		if len(targets) > 0 {
			a.dynamic = true
			a.gap(knowledge.GapDynamicRoute, reg.method, reg.scope.file, reg.node,
				"Routes registered in a loop cannot be listed.")
		}
		return
	}
	if len(targets) == 0 {
		a.unattached(reg)
		return
	}
	for _, t := range targets {
		switch reg.method {
		case "exception_handler", "add_exception_handler":
			a.handlers[t] = append(a.handlers[t], handlerReg{reg})
		default:
			t.regs = append(t.regs, reg)
		}
		if reg.method == "include_router" || reg.method == "mount" {
			position, name := 0, "router"
			if reg.method == "mount" {
				position, name = 1, "app"
			}
			if child, ok := reg.call.argAt(position, name); ok {
				for _, c := range a.code.routersOf(col, reg.scope, child, 0) {
					c.nested = c.nested || c != t
				}
			}
		}
	}
}

// unattached reports a registration on an object that cannot be resolved, when
// it clearly belongs to the framework.
func (a *analysis) unattached(reg *registration) {
	d, ok := a.code.denote(reg.scope, reg.target)
	param := ok && d.kind == defParam
	if name, ok := a.libraryRouter(reg, d); ok {
		a.dynamic = true
		a.gap(knowledge.GapExternalType, name, reg.scope.file, reg.node,
			"Routes added to a router of a library are not listed.")
		return
	}
	if reg.method == "include_router" || reg.method == "add_api_route" || param && isRoute(reg) {
		a.dynamic = true
		a.gap(knowledge.GapDynamicRoute, reg.method, reg.scope.file, reg.node,
			"The object these routes are added to cannot be resolved.")
	}
}

type walk struct {
	*analysis
	col     *collection
	out     []*route
	seen    map[string]bool
	visited map[*router]bool
}

func (w *walk) router(r *router, prefix string, deps []depUse, from via, app *router, depth int) {
	if depth > maxDepth {
		w.gap(knowledge.GapLimitReached, r.name, r.file, r.at, "Routers are included too deeply.")
		return
	}
	w.visited[r] = true
	own := ""
	if p, ok := r.call.arg("prefix"); ok && !r.isApp {
		var used []setting
		if own, used, ok = w.read(r.scope, p); !ok {
			w.dynamicGap(r.file, p)
			return
		}
		from = from.with(used...)
		if own != "" {
			from = from.at(w.ix.Ref(r.file, p.node, r.name))
		}
	}
	prefix += own
	deps = append(slices.Clip(deps), w.dependencyList(r.scope, r.call)...)
	deps = append(deps, r.extra...)
	for _, reg := range r.regs {
		switch reg.method {
		case "include_router":
			w.include(reg, prefix, deps, from.under(reg), app, depth)
		case "mount":
			w.mount(reg, prefix, from.under(reg), depth)
		default:
			w.route(reg, prefix, deps, from.under(reg), app)
		}
	}
}

func (w *walk) include(reg *registration, prefix string, deps []depUse, from via, app *router, depth int) {
	child, ok := reg.call.argAt(0, "router")
	if !ok {
		return
	}
	targets := w.code.routersOf(w.col, reg.scope, child, 0)
	if len(targets) == 0 {
		w.dynamic = true
		if name, library := w.libraryCall(reg.scope, child); library {
			w.gap(knowledge.GapExternalType, name, reg.scope.file, reg.node,
				"The routes of this router come from a library and are not listed.")
			return
		}
		w.gap(knowledge.GapDynamicRoute, "include_router", reg.scope.file, reg.node,
			"The included router cannot be resolved; its routes are not listed.")
		return
	}
	if p, ok := reg.call.arg("prefix"); ok {
		added, used, readable := w.read(reg.scope, p)
		from.conditions = append(slices.Clip(from.conditions), w.reassignedUnder(reg.scope, p)...)
		if !readable {
			w.dynamicGap(reg.scope.file, p)
			for _, t := range targets {
				w.visited[t] = true
			}
			return
		}
		if added != "" {
			prefix += added
			from = from.with(used...)
			from = from.at(w.ix.Ref(reg.scope.file, p.node, ""))
		}
	}
	deps = append(slices.Clip(deps), w.dependencyList(reg.scope, reg.call)...)
	for _, t := range targets {
		w.router(t, prefix, deps, from, app, depth+1)
	}
}

// libraryCall reports whether an expression is a call into a library, or on an
// object a library builds.
func (w *walk) libraryCall(s *scope, e expr) (string, bool) {
	if e.kind != exprCall || e.base.kind != exprName {
		if e.kind == exprName {
			if d, ok := w.code.denote(s, e.text); ok && d.kind == defLibrary {
				return e.text, true
			}
		}
		return "", false
	}
	d, ok := w.code.denote(s, e.base.text)
	if !ok {
		head, _, _ := strings.Cut(e.base.text, ".")
		d, ok = w.code.denote(s, head)
	}
	return e.base.text, ok && (d.kind == defLibrary || d.kind == defVariable)
}
