package fastapi

import (
	"slices"
	"strings"
)

// response is a response object built in code.
type response struct {
	status     int // 0 when it is given but cannot be read
	statusExpr expr
	node       nodeT // where the status is written
}

// statusPosition is where each response class takes its status.
var statusPosition = map[string]int{"RedirectResponse": 1}

// response reads an expression that builds a Response.
func (c *code) response(s *scope, e expr, depth int) (response, bool) {
	if depth > maxDepth {
		return response{}, false
	}
	if e.kind == exprName {
		if d, ok := s.local(e.text); ok && d.kind == defVariable {
			return c.response(d.scope, d.value(), depth+1)
		}
		return response{}, false
	}
	if e.kind != exprCall || e.base.kind != exprName {
		return response{}, false
	}
	name, ok := c.responseClass(s, e.base.text)
	if !ok {
		return response{}, false
	}
	position := 1 // most take (content, status_code)
	if p, ok := statusPosition[name]; ok {
		position = p
	}
	out := response{status: 200, node: e.node}
	if name == "RedirectResponse" {
		out.status = 307
	}
	if v, ok := e.argAt(position, "status_code"); ok {
		out.statusExpr, out.node = v, v.node
		out.status, _ = c.status(s, v, 0)
		for _, k := range e.kw {
			if k.name == "status_code" {
				out.node = k.node
			}
		}
	}
	return out, true
}

// responseClass reports whether a name is a response class of the framework or
// a project subclass of one.
func (c *code) responseClass(s *scope, name string) (string, bool) {
	d, ok := c.denote(s, name)
	if !ok {
		return "", false
	}
	chain := []*def{d}
	if d.kind == defClass {
		chain = c.lineage(d)
	}
	for _, x := range chain {
		if n := libraryName(x, webPackages...); strings.HasSuffix(n, "Response") {
			return n, true
		}
	}
	return "", false
}

// answers is how a handler sets its status in code.
type answers struct {
	set     []response // responses and assignments with a status
	always  bool       // every return is a response object
	runtime []nodeT    // statuses computed while running
}

func (c *code) answersOf(fn *def) answers {
	s := fn.scope.child(fn.node, fn.owner)
	var out answers
	returns, objects := 0, 0
	var responseParams []string
	for _, p := range parameters(fn.node) {
		if !p.annotation.zero() && c.typeOf(s, p.annotation, nil, 0).display == "Response" {
			responseParams = append(responseParams, p.name+".status_code")
		}
	}
	add := func(r response) {
		if r.status == 0 {
			out.runtime = append(out.runtime, r.node)
			return
		}
		out.set = append(out.set, r)
	}
	walkBody(fn.node.Field("body"), func(n nodeT) {
		switch n.Kind() {
		case "return_statement":
			returns++
			for _, v := range namedChildren(n) {
				if r, ok := c.response(s, convert(v), 0); ok {
					objects++
					add(r)
				}
			}
		case "assignment":
			if slices.Contains(responseParams, n.Field("left").Text()) {
				r := response{node: n}
				r.status, _ = c.status(s, convert(n.Field("right")), 0)
				add(r)
			}
		}
	})
	out.always = returns > 0 && returns == objects
	return out
}
