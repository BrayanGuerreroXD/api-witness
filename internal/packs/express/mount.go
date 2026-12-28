package express

import (
	"regexp"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// step is one function of the chain that handles a request.
type step struct {
	fn value
	// applied is the line that puts the function into the chain.
	applied knowledge.SourceRef
	scope   string // paths it applies to, "" for every path
}

// setting is a path taken from a setting, with the gap it needs.
type setting struct {
	name   string
	source knowledge.SourceRef
}

// mounting is what a router inherits from where it is mounted.
type mounting struct {
	root       int
	prefix     string
	middleware []step
	errors     []step
	settings   []setting
	stack      []*router
}

// operation is one method and path with the functions that handle it.
type operation struct {
	id, method, path string
	major            string
	chain, errors    []step
}

func (a *analysis) mount() {
	for _, r := range a.ordered {
		for _, reg := range r.regs {
			if reg.method != "use" {
				continue
			}
			for _, v := range a.handlersOf(reg) {
				if v.fn.kind == vRouter && v.fn.router != r {
					v.fn.router.mounted = true
				}
			}
		}
	}
	claimed := map[string]int{}
	for i, r := range a.ordered {
		if r.app && !r.mounted {
			a.walkRouter(r, mounting{root: i + 1}, claimed)
		}
	}
	for _, r := range a.ordered {
		if !r.visited && slices.ContainsFunc(r.regs, func(g registration) bool { return g.method != "use" }) {
			name := a.routerName(r)
			a.gap(knowledge.GapDynamicRoute, name, "No application that can be read mounts this router, so its routes are not listed.",
				"", a.line(r.file, r.node, name))
		}
	}
	if len(claimed) == 0 && len(a.gapKeys) == 0 {
		for _, m := range a.modules {
			symbol := "express:" + m.Module
			a.unsupported(symbol, "Express is used but no route could be read.", "", m.Evidence)
		}
	}
}

func (a *analysis) routerName(r *router) string {
	if p := r.node.Parent(); p.Kind() == "variable_declarator" {
		return p.Field("name").Text()
	}
	return "router"
}

// handlersOf flattens the handler arguments of a registration.
func (a *analysis) handlersOf(reg registration) []step {
	var out []step
	for _, n := range reg.handlers {
		symbol := n.Text()
		for _, v := range a.elements(a.eval(reg.file, n, reg.env, 0), 0) {
			if v.kind == vUnknown && v.text == "" {
				v.text = symbol
			}
			if v.kind == vUnknown || v.kind == vLib {
				v.file, v.node = reg.file, n
			}
			if v.kind == vModule {
				v.kind = vUnknown
			}
			out = append(out, step{fn: v, applied: a.line(reg.file, n, a.routerSymbol(reg))})
		}
	}
	return out
}

func (a *analysis) routerSymbol(reg registration) string {
	for p := reg.at.Parent(); !p.IsZero(); p = p.Parent() {
		if p.Kind() == "function_declaration" {
			return p.Field("name").Text()
		}
	}
	return ""
}

func isErrorHandler(v value) bool { return v.kind == vFunc && len(parameters(v.node)) == 4 }

// errorsAfter lists the error middleware that follows a registration.
func (a *analysis) errorsAfter(r *router, index int, prefix string) []step {
	var out []step
	for _, reg := range r.regs[index+1:] {
		if reg.method != "use" {
			continue
		}
		paths, _, ok := a.paths(reg)
		if !ok {
			continue
		}
		for _, s := range a.handlersOf(reg) {
			if isErrorHandler(s.fn) {
				for _, p := range paths {
					s.scope = join(prefix, p)
					out = append(out, s)
				}
			}
		}
	}
	return out
}

// paths reads the paths of a registration. ok is false when they cannot be
// known; settings names the settings that may replace them.
func (a *analysis) paths(reg registration) (paths []string, settings []setting, ok bool) {
	if reg.path.IsZero() {
		return []string{""}, nil, true
	}
	source := a.line(reg.file, reg.path, "")
	for _, v := range a.elements(a.eval(reg.file, reg.path, reg.env, 0), 0) {
		if v.setting != "" {
			settings = append(settings, setting{v.setting, source})
		}
		if v.kind != vString {
			if v.setting == "" {
				settings = append(settings, setting{reg.path.Text(), source})
			}
			return nil, settings, false
		}
		paths = append(paths, v.text)
	}
	return paths, settings, true
}

var constraintPattern = regexp.MustCompile(`(:[A-Za-z_]\w*)\([^()]*\)`)

var parameterPattern = regexp.MustCompile(`:([A-Za-z_]\w*)`)

func join(prefix, p string) string {
	out := strings.TrimRight(prefix, "/") + "/" + strings.Trim(p, "/")
	if out = strings.TrimRight(out, "/"); out == "" {
		return "/"
	}
	return out
}

// template converts an Express path to the neutral form. Patterns that stand
// for several paths are not converted.
func template(p string) (string, bool) {
	p = constraintPattern.ReplaceAllString(p, "$1")
	if strings.ContainsAny(p, "*?+(){}[]|^$") {
		return "", false
	}
	return parameterPattern.ReplaceAllString(p, "{$1}"), true
}

func applies(scope, path string) bool {
	return scope == "" || scope == "/" || path == scope || strings.HasPrefix(path, scope+"/")
}

func (a *analysis) walkRouter(r *router, m mounting, claimed map[string]int) {
	if slices.Contains(m.stack, r) || a.ctx.Err() != nil {
		return
	}
	r.visited = true
	m.stack = append(slices.Clone(m.stack), r)
	for i, reg := range r.regs {
		paths, settings, ok := a.paths(reg)
		for _, s := range settings {
			if !ok {
				a.gap(knowledge.GapDynamicRoute, s.name, "This path comes from a value that cannot be read, so its routes are not listed.", "", s.source)
			}
		}
		steps := a.handlersOf(reg)
		if !ok {
			a.markVisited(steps)
			continue
		}
		for _, p := range paths {
			full := join(m.prefix, p)
			if reg.method == "use" {
				a.use(r, i, full, steps, settings, &m, claimed)
				continue
			}
			a.route(r, i, reg, full, steps, settings, m, claimed)
		}
	}
}

// markVisited keeps routers below an unreadable path from a second gap.
func (a *analysis) markVisited(steps []step) {
	for _, s := range steps {
		if s.fn.kind == vRouter && !s.fn.router.visited {
			s.fn.router.visited = true
			for _, reg := range s.fn.router.regs {
				a.markVisited(a.handlersOf(reg))
			}
		}
	}
}

func (a *analysis) use(r *router, index int, full string, steps []step, settings []setting, m *mounting, claimed map[string]int) {
	for _, s := range steps {
		switch {
		case s.fn.kind == vRouter:
			below := *m
			below.prefix = full
			below.settings = append(slices.Clone(m.settings), settings...)
			below.errors = append(a.errorsAfter(r, index, m.prefix), m.errors...)
			below.middleware = slices.Clone(m.middleware)
			a.walkRouter(s.fn.router, below, claimed)
		case isErrorHandler(s.fn):
		case s.fn.kind == vUnknown && full != join(m.prefix, ""):
			a.gap(knowledge.GapDynamicRoute, s.fn.text, "What is mounted here could not be read, so its routes are not listed.", "", s.applied)
		default:
			s.scope = full
			m.middleware = append(slices.Clone(m.middleware), s)
		}
	}
}

func (a *analysis) route(r *router, index int, reg registration, full string, steps []step, settings []setting, m mounting, claimed map[string]int) {
	symbol := a.routerName(r) + "." + reg.method
	at := a.line(reg.file, reg.at, symbol)
	converted, ok := template(full)
	if !ok || reg.method == "all" {
		if !strings.Contains(full, "*") {
			a.gap(knowledge.GapDynamicRoute, symbol, "A pattern that stands for several paths or methods is not listed.", "", at)
		}
		return
	}
	method := strings.ToUpper(reg.method)
	id := knowledge.OperationID(method, converted)
	if root, taken := claimed[id]; taken {
		if root != m.root {
			a.unsupported(id, "Another application lists the same operation; its facts are not mixed in.", id, at)
		}
		return
	}
	claimed[id] = m.root
	op := operation{id: id, method: method, path: converted}
	if module := a.moduleOf(reg.file.path); module != nil {
		op.major = module.Version
	}
	for _, s := range m.middleware {
		if applies(s.scope, full) {
			op.chain = append(op.chain, s)
		}
	}
	for _, s := range steps {
		if s.fn.kind == vRouter {
			continue
		}
		if isErrorHandler(s.fn) {
			op.errors = append(op.errors, s)
			continue
		}
		op.chain = append(op.chain, s)
	}
	for _, s := range append(a.errorsAfter(r, index, m.prefix), m.errors...) {
		if applies(s.scope, full) {
			op.errors = append(op.errors, s)
		}
	}
	a.fact(knowledge.KindOperation, id, "", knowledge.Value{Method: method, Path: converted}, chain(at))
	for _, s := range append(slices.Clone(m.settings), settings...) {
		a.gap(knowledge.GapDynamicRoute, s.name, "The path uses the default of a setting; the environment can change it.", id, s.source)
	}
	if reg.cond {
		a.gap(knowledge.GapDynamicRoute, symbol, "This route is registered only under a condition.", id, at)
	}
	for _, name := range parameterPattern.FindAllStringSubmatch(full, -1) {
		required := true
		a.fact(knowledge.KindParameter, id, "path."+name[1],
			knowledge.Value{Location: "path", Name: name[1], Type: "string", Required: &required}, chain(at))
	}
	a.handle(op, at)
}
