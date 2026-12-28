package fastapi

import (
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

const httpException = "HTTPException"

var webPackages = []string{framework, "starlette"}

// raised is an exception that can leave a function.
type exception struct {
	name   string
	class  *def // project or library class, nil when unknown
	http   bool // an HTTPException, which carries its status
	status int  // 0 when it cannot be read
	at     knowledge.SourceRef
	// defaults are the settings the status rests on
	defaults []setting
	calls    []knowledge.SourceRef // call sites, nearest to the raise first
	symbol   string
	file     string
	node     nodeT
	// outside says that the status is the one a library raised
	outside bool
}

// raisedBy reads a raise statement. A bare raise and unknown values give
// nothing.
func (a *analysis) raisedBy(fn *def, s *scope, n nodeT) (exception, bool) {
	children := namedChildren(n)
	if len(children) == 0 {
		return exception{}, false
	}
	r := exception{at: a.ix.Ref(fn.file, n, fn.symbol()), symbol: fn.symbol(), file: fn.file, node: n}
	mark := len(a.code.used)
	ok := a.raisedException(&r, s, convert(children[0]), 0)
	r.defaults = slices.Clone(a.code.used[mark:])
	r.outside = a.code.passesLibraryStatus(s, n)
	return r, ok
}

func (a *analysis) raisedException(r *exception, s *scope, e expr, depth int) bool {
	c := a.code
	if depth > maxDepth {
		return false
	}
	callee, call := e, false
	if e.kind == exprCall {
		callee, call = *e.base, true
	}
	if callee.kind != exprName {
		return false
	}
	d, ok := c.denote(s, callee.text)
	if !ok {
		return false
	}
	switch d.kind {
	case defVariable:
		return a.raisedException(r, d.scope, d.value(), depth+1)
	case defFunction:
		if !call {
			return false
		}
		inner := d.scope.child(d.node, d.owner)
		found := false
		walkBody(d.node.Field("body"), func(x nodeT) {
			if x.Kind() == "return_statement" && !found && len(namedChildren(x)) == 1 {
				found = a.raisedException(r, inner, convert(namedChildren(x)[0]), depth+1)
			}
		})
		return found
	case defClass, defLibrary:
		r.class, r.name = d, d.name
		if d.kind == defLibrary {
			r.name = last(d.name)
		}
		_, sub := "", false
		if d.kind == defClass {
			_, sub = c.extends(d, webPackages, httpException)
		}
		r.http = sub || libraryName(d, webPackages...) == httpException
		if !r.http {
			return true
		}
		if call {
			if v, ok := e.argAt(0, "status_code"); ok && (d.kind == defLibrary || isKeyword(e, "status_code")) {
				r.status, _ = c.status(s, v, 0)
				return true
			}
		}
		if d.kind == defClass {
			r.status = c.classStatus(d, e, s)
		}
		return true
	}
	return false
}

func isKeyword(call expr, name string) bool {
	_, ok := call.arg(name)
	return ok
}

// classStatus reads the status a subclass of HTTPException passes on.
func (c *code) classStatus(class *def, call expr, at *scope) int {
	init, ok := c.member(class, "__init__", 0)
	if !ok || init.kind != defFunction {
		if v, ok := call.argAt(0, "status_code"); ok {
			n, _ := c.status(at, v, 0)
			return n
		}
		return 0
	}
	s := init.scope.child(init.node, init.owner)
	status := 0
	walkBody(init.node.Field("body"), func(n nodeT) {
		if n.Kind() != "call" {
			return
		}
		e := convert(n)
		if e.base.kind != exprAttr && e.base.kind != exprName || last(e.base.text) != "__init__" {
			return
		}
		if v, ok := e.argAt(0, "status_code"); ok {
			status, _ = c.status(s, v, 0)
			for _, p := range parameters(init.node) {
				// The status is a parameter: its argument, else its default.
				if status == 0 && v.kind == exprName && p.name == v.text {
					if given, ok := call.arg(p.name); ok {
						status, _ = c.status(at, given, 0)
					} else {
						status, _ = c.status(s, p.value, 0)
					}
				}
			}
		}
	})
	return status
}

// identities are the names a handler may use to catch an exception class.
func (a *analysis) identities(d *def) []string {
	if d == nil {
		return nil
	}
	var out []string
	for _, x := range a.code.lineage(d) {
		out = append(out, identity(x))
	}
	return out
}

func identity(d *def) string {
	if d.kind == defLibrary {
		return last(d.name)
	}
	return d.file + ":" + d.name
}

// caught reports whether an except clause stops an exception.
func (a *analysis) caught(r exception, guards []guard) bool {
	names := a.identities(r.class)
	for _, g := range guards {
		if len(g.classes) == 0 {
			return true
		}
		for _, written := range g.classes {
			d, ok := a.code.denote(g.s, written)
			if ok && (identity(d) == "Exception" || identity(d) == "BaseException" || slices.Contains(names, identity(d))) {
				return true
			}
		}
	}
	return false
}
