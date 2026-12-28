package spring

import (
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/brayanguerrero/apiwitness/internal/reader/syntax"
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
	w.thrown = append(w.thrown, thrown{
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

// entity records a static builder of ResponseEntity.
func (w *walk) entity(n syntax.Node, name string, arguments syntax.Node, f frame) {
	if f.depth > 0 && !returnsEntity(f.m) {
		return
	}
	args := arguments.NamedChildren()
	switch {
	case name == "status" && len(args) == 1:
		status, ok := w.a.status(f.m.owner, args[0])
		w.entities = append(w.entities, w.site(n, status, ok, f))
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
	status, ok := w.a.status(f.m.owner, args[len(args)-1])
	w.entities = append(w.entities, w.site(n, status, ok, f))
}

// statusCall records calls that state a status: entity builders, problem
// details and the servlet response.
func (w *walk) statusCall(n syntax.Node, f frame) bool {
	object, name := n.Field("object"), n.Field("name").Text()
	args := n.Field("arguments").NamedChildren()
	switch {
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
