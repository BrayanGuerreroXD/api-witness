package fastapi

import "github.com/BrayanGuerreroXD/api-witness/internal/knowledge"

// handlerReg is a registration of an exception handler.
type handlerReg struct{ reg *registration }

// answer is what an exception handler does to the status.
type answer struct {
	status      int
	passthrough bool // the status of the exception or of the default handler
	unreadable  bool
	refs        []knowledge.SourceRef
	node        nodeT
	file        string
}

// handlerTable maps exception identities to what their handler answers.
type handlerTable struct {
	by      map[string]answer
	unknown *answer // a registration whose exception cannot be read
}

const validationError = "RequestValidationError"

// handlersOf reads the exception handlers of an application. Without one, those
// of every application and router are used.
func (a *analysis) handlersOf(app *router, routers []*router) handlerTable {
	t := handlerTable{by: map[string]answer{}}
	if app != nil {
		routers = []*router{app}
	}
	for _, r := range routers {
		if list, ok := r.call.arg("exception_handlers"); ok {
			scope := r.scope
			if list.kind == exprName {
				if v, in, found := a.code.constant(scope, list.text); found {
					list, scope = v, in
				}
			}
			if list.kind != exprDict {
				t.unknown = &answer{node: list.node, file: scope.file}
				continue
			}
			for i := 0; i+1 < len(list.args); i += 2 {
				a.register(&t, scope, list.args[i], scope, list.args[i+1], nil)
			}
		}
		for _, h := range a.handlers[r] {
			class, ok := h.reg.call.argAt(0, "exc_class_or_status_code")
			if !ok {
				continue
			}
			if h.reg.fn != nil {
				a.register(&t, h.reg.scope, class, h.reg.scope, expr{}, h.reg.fn)
				continue
			}
			handler, _ := h.reg.call.argAt(1, "handler")
			if handler.zero() {
				continue
			}
			a.register(&t, h.reg.scope, class, h.reg.scope, handler, nil)
		}
	}
	return t
}

func (a *analysis) register(t *handlerTable, s *scope, class expr, hs *scope, handler expr, fn *def) {
	if class.kind == exprNumber {
		return // a handler for a status code keeps the status
	}
	var d *def
	ok := false
	if class.kind == exprName {
		if n, isStatus := a.code.status(s, class, 0); isStatus && n > 0 {
			return
		}
		d, ok = a.code.denote(s, class.text)
	}
	if !ok || d.kind != defClass && d.kind != defLibrary {
		t.unknown = &answer{node: class.node, file: s.file}
		return
	}
	if fn == nil {
		fn = a.code.callable(hs, handler, 0)
	}
	out := answer{node: class.node, file: s.file, unreadable: true}
	switch {
	case fn != nil:
		out = a.answerOf(fn)
	case handler.kind == exprName:
		// The default handlers of FastAPI keep the status.
		if h, found := a.code.denote(hs, handler.text); found && libraryName(h, webPackages...) != "" {
			out.unreadable, out.passthrough = false, true
		}
	}
	t.by[identity(d)] = out
}

// answerOf reads the statuses a handler function answers with. All of its
// returns must agree for the status to be known.
func (a *analysis) answerOf(fn *def) answer {
	s := fn.scope.child(fn.node, fn.owner)
	out := answer{node: fn.node.Field("name"), file: fn.file}
	seen := 0
	add := func(status int, passthrough, unreadable bool, at nodeT) {
		if seen > 0 && (out.status != status || out.passthrough != passthrough) {
			out.unreadable = true
		}
		seen++
		out.status, out.passthrough = status, passthrough
		out.unreadable = out.unreadable || unreadable
		out.refs = append(out.refs, a.ix.Ref(fn.file, at, fn.symbol()))
	}
	walkBody(fn.node.Field("body"), func(n nodeT) {
		if n.Kind() != "return_statement" && n.Kind() != "raise_statement" {
			return
		}
		for _, v := range namedChildren(n) {
			e := convert(v)
			if res, ok := a.code.response(s, e, 0); ok {
				passthrough := res.status == 0 && res.statusExpr.kind == exprName && last(res.statusExpr.text) == "status_code"
				add(res.status, passthrough, res.status == 0 && !passthrough, res.node)
				continue
			}
			if e.kind == exprCall && e.base.kind == exprName {
				if d, ok := a.code.denote(s, e.base.text); ok {
					if libraryName(d, webPackages...) == httpException {
						v, _ := e.argAt(0, "status_code")
						status, _ := a.code.status(s, v, 0)
						add(status, false, status == 0, v.node)
						continue
					}
					if d.kind == defLibrary && libraryName(d, webPackages...) != "" { // default handlers
						add(0, true, false, v)
						continue
					}
				}
			}
			add(0, false, true, v)
		}
	})
	if seen == 0 {
		out.unreadable = true
	}
	return out
}

// lookup finds the handler of an exception, the nearest class first.
func (a *analysis) lookup(t handlerTable, r exception) (answer, bool) {
	for _, id := range a.identities(r.class) {
		// HTTPException has a default handler, which wins over a catch-all.
		if r.http && (id == "Exception" || id == "BaseException") {
			break
		}
		if h, ok := t.by[id]; ok {
			return h, true
		}
	}
	return answer{}, false
}
