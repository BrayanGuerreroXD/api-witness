package express

import (
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// enter reads a called function once per operation, within the budget. Its
// errors are raised again wherever it is called.
func (w *walker) enter(f frame, call node, inner frame, body node) {
	r := w.r
	bindings := make([]string, 0, len(inner.roles)+len(inner.env))
	for name, role := range inner.roles {
		bindings = append(bindings, name+"="+role)
	}
	for name, v := range inner.env {
		bindings = append(bindings, fmt.Sprint(name, ":", v.kind, v.text, v.node.Range().StartByte))
	}
	slices.Sort(bindings)
	key := fmt.Sprint(inner.f.path, body.Range().StartByte, bindings, len(f.caught) > 0)
	at := fmt.Sprint(inner.f.path, body.Range().StartByte)
	// What was cut short by the depth limit is read again from a shallower
	// caller, which sees further below it.
	if have, ok := r.walked[key]; ok && (!have.truncated || inner.depth >= have.depth) {
		r.truncated = r.truncated || have.truncated
		r.raise(f.sink, have.raised...)
		return
	}
	if inner.depth > maxCallDepth {
		r.truncated = true
		r.tooDeep[at] = tooDeep{inner.symbol, r.a.line(f.f, call, f.symbol)}
		return
	}
	if r.followed >= maxFollowed {
		r.a.gap(knowledge.GapLimitReached, inner.symbol, "This call was not followed: the limit of calls was reached.",
			r.op.id, r.a.line(f.f, call, f.symbol))
		return
	}
	r.followed++
	r.reached[at] = true
	var raised []thrown
	sink := inner.sink
	inner.sink = &raised
	outer, truncated := r.cut, r.truncated
	r.cut, r.truncated = math.MaxInt, false
	w.visit(inner, body)
	// What was cut short by a recursion into a caller is not the whole answer
	// of this function: it is read again where it is called from elsewhere.
	if own := len(inner.stack) - 1; r.cut >= own {
		r.walked[key] = walkedBody{raised, inner.depth, r.truncated}
		r.cut = outer
	} else {
		r.cut = min(outer, r.cut)
	}
	r.truncated = truncated || r.truncated
	r.raise(sink, raised...)
}

// walkedBody is what reading a function gave.
type walkedBody struct {
	raised    []thrown
	depth     int
	truncated bool // something below it lies past the depth limit
}

// tooDeep is a call that the depth limit stopped at.
type tooDeep struct {
	symbol string
	at     knowledge.SourceRef
}

// reportDepth reports the functions that were never read for this operation
// because of the depth limit.
func (r *run) reportDepth() {
	for _, at := range slices.Sorted(maps.Keys(r.tooDeep)) {
		if !r.reached[at] {
			r.a.gap(knowledge.GapLimitReached, r.tooDeep[at].symbol,
				"This call was not followed: the limit of calls was reached.", r.op.id, r.tooDeep[at].at)
		}
	}
}

// raise adds errors to those that leave a function, without repeating one.
func (r *run) raise(sink *[]thrown, errors ...thrown) {
	for _, t := range errors {
		same := func(have thrown) bool {
			return have.name == t.name && have.status == t.status && have.ref == t.ref && have.forwarded == t.forwarded
		}
		if slices.ContainsFunc(*sink, same) {
			continue
		}
		if len(*sink) >= maxErrors {
			r.a.gap(knowledge.GapLimitReached, t.name, "Errors were not followed: the limit of errors was reached.", r.op.id, t.ref)
			return
		}
		*sink = append(*sink, t)
	}
}
