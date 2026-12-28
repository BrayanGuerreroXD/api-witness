package express

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// router is an application or a router, identified by the call that makes it.
type router struct {
	app     bool
	file    *file
	node    node
	regs    []registration
	visited bool
	mounted bool
}

// registration is one call that adds a route or middleware to a router.
type registration struct {
	file     *file
	at       node   // the name of the method, where the line is cited
	method   string // a verb, "all" or "use"
	path     node   // zero for "use" without a path
	handlers []node
	cond     bool
}

var verbs = []string{"get", "post", "put", "delete", "patch", "head", "options"}

func (a *analysis) routerAt(f *file, n node, app bool) *router {
	key := fmt.Sprintf("%s:%d", f.path, n.Range().StartByte)
	r := a.routers[key]
	if r == nil {
		r = &router{app: app, file: f, node: n}
		a.routers[key] = r
		a.ordered = append(a.ordered, r)
	}
	return r
}

// collect finds the registrations of every file of the Express modules.
func (a *analysis) collect() {
	var files []*file
	for _, p := range a.idx.Files() {
		if a.ctx.Err() != nil {
			return
		}
		if text, _ := a.idx.TextFile(p); a.moduleOf(p) != nil && strings.Contains(text, "express-async-errors") {
			a.wrappedAll = true
		}
		if f := a.file(p); f != nil && a.moduleOf(p) != nil {
			files = append(files, f)
		}
	}
	for _, f := range files {
		if a.ctx.Err() != nil {
			return
		}
		each(f.root, func(n node) bool {
			if n.Kind() == "call_expression" {
				a.registration(files, f, n)
			}
			return true
		})
	}
	for _, r := range a.ordered {
		slices.SortStableFunc(r.regs, func(x, y registration) int {
			return cmp.Or(cmp.Compare(x.file.path, y.file.path), cmp.Compare(x.at.Range().StartByte, y.at.Range().StartByte))
		})
	}
}

func (a *analysis) registration(files []*file, f *file, n node) {
	fn := n.Field("function")
	args := arguments(n)
	if fn.Kind() == "subscript_expression" {
		if r, _ := a.receiver(files, f, fn.Field("object")); r != nil && len(args) > 1 {
			a.gap(knowledge.GapDynamicRoute, fn.Field("object").Text(), "The method of this route is computed.", "",
				a.ref(f, n, fn.Field("object").Text()))
		}
		return
	}
	if fn.Kind() != "member_expression" {
		return
	}
	method := fn.Field("property").Text()
	if method != "use" && method != "all" && !slices.Contains(verbs, method) {
		return
	}
	r, path := a.receiver(files, f, fn.Field("object"))
	if r == nil {
		a.orphan(f, n, fn, method, args)
		return
	}
	reg := registration{file: f, at: fn.Field("property"), method: method, path: path, handlers: args}
	switch {
	case method == "use":
		if len(args) > 0 && a.isPath(f, args[0]) {
			reg.path, reg.handlers = args[0], args[1:]
		}
	case path.IsZero():
		if len(args) < 2 { // "app.get('env')" reads a setting
			return
		}
		reg.path, reg.handlers = args[0], args[1:]
	}
	if len(reg.handlers) == 0 {
		return
	}
	switch loop, cond := surrounding(n); {
	case loop && method != "use" && a.eval(f, reg.path, nil, 0).kind != vString, loop && method == "use":
		a.gap(knowledge.GapDynamicRoute, fn.Text(), "Routes registered in a loop are not listed.", "", a.ref(f, reg.at, fn.Text()))
		return
	default:
		reg.cond = cond
	}
	r.regs = append(r.regs, reg)
}

// orphan reports a route registered on a router that cannot be determined.
func (a *analysis) orphan(f *file, n, fn node, method string, args []node) {
	name := fn.Field("object").Text()
	short := strings.ToLower(name[strings.LastIndex(name, ".")+1:])
	if method == "use" || len(args) < 2 || !strings.HasPrefix(literal(args[0]), "/") ||
		short != "app" && !strings.HasSuffix(short, "router") {
		return
	}
	if last := args[len(args)-1]; isFunction(last) {
		a.gap(knowledge.GapDynamicRoute, fn.Text(), "The router of this route could not be determined.", "",
			a.ref(f, n, fn.Text()))
	}
}

// receiver returns the router a method is called on, and the path when the
// chain goes through route(path).
func (a *analysis) receiver(files []*file, f *file, n node) (*router, node) {
	if n.Kind() == "call_expression" {
		if fn := n.Field("function"); fn.Kind() == "member_expression" {
			property := fn.Field("property").Text()
			args := arguments(n)
			switch {
			case property == "route" && len(args) == 1:
				r, _ := a.receiver(files, f, fn.Field("object"))
				return r, args[0]
			case property == "use" || property == "all" || slices.Contains(verbs, property):
				if r, path := a.receiver(files, f, fn.Field("object")); r != nil {
					return r, path
				}
			}
		}
	}
	v := a.eval(f, n, nil, 0)
	if v.kind == vUnknown && n.Kind() == "identifier" {
		v = a.fromCallers(files, f, n)
	}
	if v.kind != vRouter {
		return nil, node{}
	}
	return v.router, node{}
}

// fromCallers binds a parameter of a registering function to the router its
// callers pass, when they all pass the same one.
func (a *analysis) fromCallers(files []*file, f *file, n node) value {
	var fn node
	index := -1
	for p := n.Parent(); !p.IsZero() && index < 0; p = p.Parent() {
		if !isFunction(p) {
			continue
		}
		for i, param := range parameters(p) {
			if id, _, _ := pattern(param); id.Text() == n.Text() {
				fn, index = p, i
			}
		}
	}
	if index < 0 {
		return unknown()
	}
	key := fmt.Sprintf("%s:%d", f.path, fn.Range().StartByte)
	bound, ok := a.callers[key]
	if !ok {
		a.callers[key] = env{} // guards recursion
		bound = a.bind(files, f, fn)
		a.callers[key] = bound
	}
	return bound[n.Text()]
}

func (a *analysis) bind(files []*file, f *file, fn node) env {
	found := map[string][]value{}
	for _, caller := range files {
		each(caller.root, func(c node) bool {
			if c.Kind() != "call_expression" {
				return true
			}
			callee := c.Field("function")
			if k := callee.Kind(); k != "identifier" && k != "member_expression" && k != "call_expression" {
				return true
			}
			v := a.eval(caller, callee, nil, 0)
			if v.kind != vFunc || v.file != f || v.node.Range() != fn.Range() {
				return true
			}
			args := arguments(c)
			for i, p := range parameters(fn) {
				if id, _, _ := pattern(p); i < len(args) {
					if got := a.eval(caller, args[i], nil, 0); got.kind == vRouter {
						found[id.Text()] = append(found[id.Text()], got)
					}
				}
			}
			return true
		})
	}
	out := env{}
	for name, values := range found {
		if !slices.ContainsFunc(values, func(v value) bool { return v.router != values[0].router }) {
			out[name] = values[0]
		}
	}
	return out
}

var pathWords = []string{"path", "prefix", "base", "url", "mount", "root"}

// isPath reports whether the first argument of use is a path, not middleware.
func (a *analysis) isPath(f *file, n node) bool {
	switch v := a.eval(f, n, nil, 0); v.kind {
	case vString:
		return true
	case vArray:
		items := a.elements(v, 0)
		return len(items) > 0 && items[0].kind == vString
	case vUnknown:
		text := strings.ToLower(n.Text())
		return v.setting != "" || n.Kind() == "template_string" || n.Kind() == "binary_expression" ||
			(n.Kind() == "identifier" || n.Kind() == "member_expression") &&
				slices.ContainsFunc(pathWords, func(w string) bool { return strings.Contains(text, w) })
	}
	return false
}

// surrounding reports whether a call runs in a loop or under a condition.
func surrounding(n node) (loop, cond bool) {
	for p := n.Parent(); !p.IsZero(); p = p.Parent() {
		switch p.Kind() {
		case "for_statement", "for_in_statement", "while_statement", "do_statement":
			loop = true
		case "if_statement", "switch_statement", "ternary_expression":
			cond = true
		case "call_expression":
			fn := p.Field("function")
			switch fn.Field("property").Text() {
			case "forEach", "map", "reduce", "flatMap":
				loop = true
			}
		}
	}
	return loop, cond
}
