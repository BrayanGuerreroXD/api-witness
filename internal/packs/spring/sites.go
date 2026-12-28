package spring

import (
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// thrown is a place that creates an exception.
type thrown struct {
	name  string
	class *class // nil for a library exception
	node  syntax.Node
	in    *method
	ref   knowledge.SourceRef
}

var entityStatuses = map[string]int{
	"ok": 200, "created": 201, "accepted": 202, "noContent": 204, "badRequest": 400,
	"notFound": 404, "unprocessableEntity": 422, "unprocessableContent": 422, "internalServerError": 500,
}

func (w *walk) creation(n, typ syntax.Node, f frame) {
	a := w.a
	if typ.Kind() == "generic_type" {
		typ = typ.NamedChildren()[0]
	}
	name := simpleName(typ.Text())
	if name == "ResponseEntity" {
		w.entityConstructor(n, f)
		return
	}
	c := a.resolve(f.m.owner.file, typ.Text())
	if !a.isException(name, c) || a.isCause(n, f.m.owner) {
		return
	}
	for _, super := range a.ancestors(name, c) {
		if slices.Contains(f.caught, super) {
			return
		}
	}
	site := n
	if p := n.Parent(); p.Kind() == "throw_statement" {
		site = p
	}
	w.raise(thrown{
		name: name, class: c, node: n, in: f.m, ref: a.ref(f.m.owner.file, site, f.m.symbol()),
	})
}

// isCause reports an exception created as an argument of another one.
func (a *analysis) isCause(n syntax.Node, scope *class) bool {
	outer := n.Parent()
	if outer.Kind() != "argument_list" || outer.Parent().Kind() != "object_creation_expression" {
		return false
	}
	typ := outer.Parent().Field("type").Text()
	return a.isException(simpleName(typ), a.resolve(scope.file, typ))
}

// returnsEntity reports whether the statuses built in a method can reach the
// response.
func returnsEntity(m *method) bool { return strings.Contains(m.ret.Text(), "ResponseEntity") }

func (w *walk) site(n syntax.Node, status int, known bool, f frame) statusSite {
	return statusSite{status: status, unknown: !known, ref: w.a.ref(f.m.owner.file, n, f.m.symbol())}
}

// statusOf is the site of a status given by an expression.
func (w *walk) statusOf(n, expression syntax.Node, f frame) statusSite {
	status, known := w.a.status(f.m.owner, expression)
	s := w.site(n, status, known, f)
	if !known && passesStatus(expression, f.m) {
		s.unknown, s.passed = false, true
	}
	return s
}

// passesStatus reports an expression that hands on the status a handler was
// given, as a parameter or inside the exception.
func passesStatus(n syntax.Node, m *method) bool {
	name := n.Text()
	if n.Kind() == "method_invocation" {
		if !strings.HasPrefix(n.Field("name").Text(), "getStatus") {
			return false
		}
		name = n.Field("object").Text()
	}
	return slices.ContainsFunc(m.params, func(p param) bool {
		return p.name == name && (n.Kind() == "method_invocation" || strings.Contains(p.typ.Text(), "HttpStatus"))
	})
}

// entity records a static builder of ResponseEntity.
func (w *walk) entity(n syntax.Node, name string, arguments syntax.Node, f frame) {
	if f.depth > 0 && !returnsEntity(f.m) {
		return
	}
	args := arguments.NamedChildren()
	switch {
	case name == "status" && len(args) == 1:
		w.entities = append(w.entities, w.statusOf(n, args[0], f))
	case name == "of" || name == "ofNullable":
		w.entities = append(w.entities, w.site(n, 200, true, f), w.site(n, 404, true, f))
	case entityStatuses[name] != 0:
		w.entities = append(w.entities, w.site(n, entityStatuses[name], true, f))
	}
}

func (w *walk) entityConstructor(n syntax.Node, f frame) {
	if f.depth > 0 && !returnsEntity(f.m) {
		return
	}
	args := n.Field("arguments").NamedChildren()
	if len(args) == 0 {
		return
	}
	w.entities = append(w.entities, w.statusOf(n, args[len(args)-1], f))
}

// statusCall records calls that state a status: entity builders, problem
// details and the servlet response.
func (w *walk) statusCall(n syntax.Node, f frame) bool {
	object, name := n.Field("object"), n.Field("name").Text()
	args := n.Field("arguments").NamedChildren()
	at, library := statusArgument[name]
	switch {
	case library && len(args) > at && slices.Contains([]string{"", "this", "super"}, object.Text()):
		w.viaInternal = true
		w.entities = append(w.entities, w.statusOf(n, args[at], f))
		return true
	case simpleName(object.Text()) == "ResponseEntity":
		w.entity(n, name, n.Field("arguments"), f)
		return true
	case simpleName(object.Text()) == "ProblemDetail" && strings.HasPrefix(name, "forStatus") && len(args) > 0:
		status, ok := w.a.status(f.m.owner, args[0])
		w.problems = append(w.problems, w.site(n, status, ok, f))
		return true
	case (name == "setStatus" || name == "sendError") && len(args) > 0 &&
		strings.HasSuffix(f.locals[object.Text()].typ.Text(), "HttpServletResponse"):
		status, ok := w.a.status(f.m.owner, args[0])
		w.servlet = append(w.servlet, w.site(n, status, ok, f))
		return true
	}
	return false
}

func (w *walk) assignment(n syntax.Node, f frame) {
	left := n.Field("left")
	if local, ok := f.locals[left.Text()]; ok && local.typ.IsZero() {
		f.locals[left.Text()] = localVar{n.Field("right").Field("type")}
	}
}

// raise records an exception once; a method walked twice throws it again.
func (w *walk) raise(t thrown) {
	if !slices.ContainsFunc(w.thrown, func(have thrown) bool { return have.ref == t.ref && have.name == t.name }) {
		w.thrown = append(w.thrown, t)
	}
}
