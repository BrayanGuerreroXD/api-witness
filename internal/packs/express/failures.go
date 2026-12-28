package express

import (
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// failures follows every error of the operation to what answers it.
func (r *run) failures() {
	for _, t := range r.thrown {
		if !t.forwarded && r.unhandled() {
			r.a.unsupported(r.op.id, "An error thrown in an async handler does not reach the error middleware in Express 4.", r.op.id, t.ref)
			continue
		}
		r.failure(t)
	}
}

// unhandled reports whether rejections of async handlers are lost.
func (r *run) unhandled() bool {
	return !r.a.wrappedAll && strings.HasPrefix(r.op.major, "4")
}

func (r *run) failure(t thrown) {
	a, id := r.a, r.op.id
	for _, s := range r.op.errors {
		if s.fn.kind != vFunc {
			continue
		}
		symbol := s.fn.text
		if symbol == "" {
			symbol = "error handler"
		}
		h := a.errorHandler(s.fn.file, s.fn.env, symbol, t, parameters(s.fn.node))
		out := h.run(s.fn.node.Field("body"))
		switch out.ending {
		case passed:
			t = out.err
			continue
		case answered:
			if condition, ok := t.condition(out.status); ok && out.status != 0 {
				r.outcome(condition, out.status, chain(t.ref, out.ref))
				return
			}
		}
		a.unsupported(symbol, "The status this error handler gives to an error could not be read.", id,
			a.line(s.fn.file, s.fn.node, symbol))
		return
	}
	// Express itself answers with the status of the error.
	if condition, ok := t.condition(t.status); ok && t.status != 0 {
		r.outcome(condition, t.status, chain(t.ref, t.statusRef))
		return
	}
	if t.project || t.schema {
		a.unsupported(t.name, "No error middleware or status property states the status of this error.", id, t.ref)
	}
}

func (a *analysis) errorHandler(f *file, e env, symbol string, t thrown, params []node) *handler {
	h := &handler{a: a, f: f, env: e, symbol: symbol, t: t, numbers: map[string]result{}, aliases: map[string]bool{}}
	names := []*string{&h.err, nil, &h.res, &h.next}
	for i, p := range params {
		if id, _, _ := pattern(p); i < len(names) && names[i] != nil {
			*names[i] = id.Text()
		}
	}
	return h
}

// try reads a try statement: the catch clause treats what the block throws.
func (w *walker) try(f frame, n node) {
	var inside []thrown
	body := f
	body.sink = &inside
	w.visit(body, n.Field("body"))
	clause := n.Field("handler")
	w.visit(f, n.Field("finalizer"))
	if clause.IsZero() {
		*f.sink = append(*f.sink, inside...)
		return
	}
	name := clause.Field("parameter").Text()
	caught := f
	caught.caught = append(append([]string{}, f.caught...), name)
	w.visit(caught, clause.Field("body"))
	next, res := "", ""
	for variable, role := range f.roles {
		switch role {
		case "next":
			next = variable
		case "res":
			res = variable
		}
	}
	for _, t := range inside {
		h := &handler{a: w.r.a, f: f.f, env: f.env, symbol: f.symbol, t: t, err: name, res: res, next: next,
			numbers: map[string]result{}, aliases: map[string]bool{}}
		out := h.run(clause.Field("body"))
		switch out.ending {
		case passed:
			t = out.err
			t.forwarded = t.forwarded || strings.Contains(clause.Text(), "next(")
			*f.sink = append(*f.sink, t)
		case answered:
			if condition, ok := t.condition(out.status); ok && out.status != 0 && (t.project || t.schema) {
				w.r.outcome(condition, out.status, chain(t.ref, out.ref))
			}
		case unreadable:
			if t.project || t.schema {
				w.r.a.gap(knowledge.GapUnsupportedSyntax, f.symbol, "What this catch clause answers could not be read.",
					w.r.op.id, w.r.a.line(f.f, clause, f.symbol))
			}
		}
	}
}
