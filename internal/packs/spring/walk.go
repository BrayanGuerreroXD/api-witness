package spring

import (
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/brayanguerrero/apiwitness/internal/reader/syntax"
)

// maxCallDepth bounds how far calls are followed.
const maxCallDepth = 8

// walk collects what one operation can reach from its handler.
type walk struct {
	a         *analysis
	operation string
	stack     map[string]bool // the bodies being walked, by receiver and method
	done      map[string]bool

	thrown   []thrown
	entities []statusSite // statuses of response entities
	problems []statusSite // statuses of problem details
	servlet  []statusSite // statuses set on the servlet response
	// viaInternal is set when a status goes through the library handler.
	viaInternal bool
}

// statusSite is a place that states a status; unknown when it is computed.
type statusSite struct {
	status  int
	unknown bool
	// passed marks the status that the framework or the exception already had.
	passed bool
	ref    knowledge.SourceRef
}

// frame is the method being walked.
type frame struct {
	m *method
	// self is the class the method runs on, which "this" calls dispatch to.
	self   *class
	locals map[string]localVar
	caught []string
	depth  int
}

type localVar struct {
	typ syntax.Node // zero when it cannot be told
}

func (a *analysis) newWalk(operation string) *walk {
	return &walk{a: a, operation: operation, stack: map[string]bool{}, done: map[string]bool{}}
}

// method walks a method that runs on an instance of self.
func (w *walk) method(self *class, m *method, depth int, caught []string) {
	if w.a.ctx.Err() != nil {
		return
	}
	limit := func(why string) {
		w.a.gap(knowledge.GapLimitReached, m.symbol(), why, w.operation,
			w.a.ref(m.owner.file, m.node.Field("name"), m.symbol()))
	}
	if depth > maxCallDepth {
		limit("Calls go deeper than the limit and are not followed further.")
		return
	}
	body := self.qualified + " " + m.owner.qualified + " " + signature(m)
	// A recursion adds nothing: this body is being walked for this receiver, and
	// a call inside it catches no less than the call that started it. Another
	// receiver dispatches elsewhere, so it is walked.
	if w.stack[body] {
		return
	}
	key := body + " " + strings.Join(caught, ",")
	if w.done[key] {
		return
	}
	w.done[key] = true
	w.stack[body] = true
	defer delete(w.stack, body)

	f := frame{m: m, self: self, locals: map[string]localVar{}, caught: caught, depth: depth}
	for _, p := range m.params {
		f.locals[p.name] = localVar{p.typ}
	}
	w.node(m.node.Field("body"), f)
}

func (w *walk) node(n syntax.Node, f frame) {
	switch n.Kind() {
	case "local_variable_declaration", "enhanced_for_statement":
		typ := n.Field("type")
		if n.Kind() == "enhanced_for_statement" {
			f.locals[n.Field("name").Text()] = localVar{typ}
			break
		}
		for _, d := range n.NamedChildren() {
			if d.Kind() != "variable_declarator" {
				continue
			}
			declared := typ
			if typ.Text() == "var" {
				declared = d.Field("value").Field("type")
			}
			f.locals[d.Field("name").Text()] = localVar{declared}
		}
	case "lambda_expression":
		params := n.Field("parameters")
		if params.Kind() == "identifier" {
			f.locals[params.Text()] = localVar{}
		}
		for _, p := range params.NamedChildren() {
			if p.Kind() == "identifier" {
				f.locals[p.Text()] = localVar{}
			} else {
				f.locals[p.Field("name").Text()] = localVar{p.Field("type")}
			}
		}
	case "try_statement", "try_with_resources_statement":
		w.try(n, f)
		return
	case "object_creation_expression":
		w.creation(n, n.Field("type"), f)
	case "method_invocation":
		w.invocation(n, f)
	case "method_reference":
		w.reference(n, f)
	case "assignment_expression":
		w.assignment(n, f)
	}
	for _, c := range n.NamedChildren() {
		w.node(c, f)
	}
}

// try walks a block whose exceptions may be caught. A clause that throws its
// parameter again catches nothing.
func (w *walk) try(n syntax.Node, f frame) {
	inner := f
	inner.caught = slices.Clone(f.caught)
	for _, c := range n.NamedChildren() {
		if c.Kind() != "catch_clause" {
			continue
		}
		clause := child(c, "catch_formal_parameter")
		if strings.Contains(c.Field("body").Text(), "throw "+clause.Field("name").Text()+";") {
			continue
		}
		for _, t := range child(clause, "catch_type").NamedChildren() {
			inner.caught = append(inner.caught, simpleName(t.Text()))
		}
	}
	for _, c := range n.NamedChildren() {
		if c.Kind() == "block" || c.Kind() == "resource_specification" {
			w.node(c, inner)
		} else {
			w.node(c, f)
		}
	}
}
