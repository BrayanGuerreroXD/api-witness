package fastapi

import (
	"math"
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// guard is the except clauses around a statement that stop an exception there.
type guard struct {
	classes []string // as written; empty for a bare except
	s       *scope
}

// event is a call or a raise in the body of a function.
type event struct {
	node   nodeT
	raise  bool
	guards []guard
}

// flow is what the body of one function does.
type flow struct {
	s      *scope
	events []event
}

func (a *analysis) flowOf(fn *def) *flow {
	if f, ok := a.flows[fn.key()]; ok {
		return f
	}
	f := &flow{s: fn.scope.child(fn.node, fn.owner)}
	a.collect(f, fn.node.Field("body"), nil)
	a.flows[fn.key()] = f
	return f
}

func (a *analysis) collect(f *flow, n nodeT, guards []guard) {
	switch n.Kind() {
	case "function_definition", "class_definition", "decorated_definition":
		return
	case "try_statement":
		inner := slices.Clip(guards)
		for _, c := range namedChildren(n) {
			if g, ok := exceptGuard(f.s, c); ok {
				inner = append(inner, g)
			}
		}
		body := n.Field("body").Range()
		for _, c := range namedChildren(n) {
			if c.Range() == body {
				a.collect(f, c, inner)
			} else {
				a.collect(f, c, guards)
			}
		}
		return
	case "raise_statement":
		f.events = append(f.events, event{node: n, raise: true, guards: guards})
	case "call":
		f.events = append(f.events, event{node: n, guards: guards})
	}
	for _, c := range namedChildren(n) {
		a.collect(f, c, guards)
	}
}

// exceptGuard reads an except clause that does not raise again.
func exceptGuard(s *scope, n nodeT) (guard, bool) {
	if n.Kind() != "except_clause" {
		return guard{}, false
	}
	g := guard{s: s}
	for _, c := range namedChildren(n) {
		if c.Kind() == "block" {
			raises := false
			walkBody(c, func(x nodeT) { raises = raises || x.Kind() == "raise_statement" })
			return g, !raises
		}
		e := convert(c)
		if c.Kind() == "as_pattern" && len(namedChildren(c)) > 0 {
			e = convert(namedChildren(c)[0])
		}
		list := []expr{e}
		if e.kind == exprList {
			list = e.args
		}
		for _, x := range list {
			g.classes = append(g.classes, x.text)
		}
	}
	return guard{}, false
}

// callKey is one call site and what it calls.
type callKey struct {
	from key
	at   int
	to   key
}

// outcome is what one analysed function and what it calls can raise.
type outcome struct {
	raised []exception
	cut    bool // something below was not read for the depth limit
	depth  int  // it was read at, which matters when cut
}

// pending is a function whose calls are not all resolved yet: it calls, or is
// called by, one that is still being read.
type pending struct {
	raised     []exception
	calls      []edge
	index, low int
	depth      int
	cut        bool // something below it was not read for the depth limit
}

// edge is a call with what stops an exception there.
type edge struct {
	to     key
	guards []guard
	at     knowledge.SourceRef
}

// reach is the functions being read for one operation, in the order they were
// entered.
type reach struct {
	open  map[key]*pending
	order []key
}

// tooDeep is a call the depth limit stopped at.
type tooDeep struct {
	to     key
	symbol string
	file   string
	node   nodeT
}

// follow emits the calls reachable from a function and returns what can reach
// its caller. Only complete results are kept: functions that call each other
// are completed together, so that none misses what another raises.
func (a *analysis) follow(fn *def, depth int) outcome {
	out, _ := a.visit(fn, &reach{open: map[key]*pending{}}, depth)
	return out
}

// reportCuts reports the functions that were never read for this operation
// because of the depth limit.
func (a *analysis) reportCuts() {
	for _, c := range a.cuts {
		if _, read := a.memo[c.to]; !read {
			a.gap(knowledge.GapLimitReached, c.symbol, c.file, c.node, "Calls are nested too deeply to follow.")
		}
	}
	a.cuts = nil
}

// visit returns what a function raises as far as it is known, and the position
// of the earliest function still open that the result depends on.
func (a *analysis) visit(fn *def, r *reach, depth int) (outcome, int) {
	// What was cut short is read again from a shallower caller, which sees
	// further below it.
	if done, ok := a.memo[fn.key()]; ok && (!done.cut || depth >= done.depth) {
		return done, math.MaxInt
	}
	if p, ok := r.open[fn.key()]; ok {
		return outcome{raised: p.raised}, p.index
	}
	f := a.flowOf(fn)
	p := &pending{index: len(r.order), low: math.MaxInt, depth: depth}
	r.open[fn.key()] = p
	r.order = append(r.order, fn.key())
	for _, ev := range f.events {
		if ev.raise {
			if x, ok := a.raisedBy(fn, f.s, ev.node); ok && !a.caught(x, ev.guards) {
				p.raised = append(p.raised, x)
			}
			continue
		}
		call := convert(ev.node)
		target := a.code.callable(f.s, *call.base, 0)
		if target == nil || a.isRaiser(ev.node) {
			continue
		}
		if found, abstract := a.code.implementations(target); abstract {
			if len(found) != 1 {
				if len(found) > 1 {
					a.severalImplementations(target, found, fn, ev.node)
				}
				continue
			}
			target = found[0]
		}
		at := a.ix.Ref(fn.file, ev.node, fn.symbol())
		if site := (callKey{fn.key(), ev.node.Range().StartByte, target.key()}); !a.calls[site] {
			a.calls[site] = true
			a.fact(knowledge.KindCall, "", fn.symbol(), knowledge.Value{From: fn.symbol(), To: target.symbol()},
				sources(at, a.ix.Ref(target.file, target.node.Field("name"), target.symbol()))...)
		}
		if _, open := r.open[target.key()]; !open && depth >= maxDepth {
			a.cuts = append(a.cuts, tooDeep{target.key(), target.symbol(), fn.file, ev.node})
			p.cut = true
			continue
		}
		called, low := a.visit(target, r, depth+1)
		p.low = min(p.low, low)
		p.cut = p.cut || called.cut
		p.calls = append(p.calls, edge{target.key(), ev.guards, at})
		for _, x := range called.raised {
			if !a.caught(x, ev.guards) {
				p.raised = append(p.raised, through(x, at))
			}
		}
	}
	if p.low < p.index {
		return outcome{raised: p.raised, cut: p.cut}, p.low
	}
	a.complete(r, p.index)
	return a.memo[fn.key()], math.MaxInt
}

// through adds the call site an exception passes on its way up.
func through(x exception, at knowledge.SourceRef) exception {
	x.calls = append(slices.Clip(x.calls), at)
	return x
}

// complete passes exceptions around the functions entered since a position,
// which call each other, until none gains one, and keeps their results.
func (a *analysis) complete(r *reach, from int) {
	members := r.order[from:]
	same := func(x exception) func(exception) bool {
		return func(y exception) bool { return x.at == y.at && x.status == y.status && x.name == y.name }
	}
	for changed := true; changed; {
		changed = false
		for _, member := range members {
			p := r.open[member]
			for _, call := range p.calls {
				var raised []exception
				if other, open := r.open[call.to]; open {
					raised = other.raised
				}
				for _, x := range raised {
					if !a.caught(x, call.guards) && !slices.ContainsFunc(p.raised, same(x)) {
						p.raised, changed = append(p.raised, through(x, call.at)), true
					}
				}
			}
		}
	}
	cut := slices.ContainsFunc(members, func(member key) bool { return r.open[member].cut })
	for _, member := range members {
		p := r.open[member]
		a.memo[member] = outcome{raised: p.raised, cut: cut, depth: p.depth}
		delete(r.open, member)
	}
	r.order = r.order[:from]
}

func (a *analysis) severalImplementations(method *def, found []*def, from *def, node nodeT) {
	g := knowledge.Gap{
		Reason: knowledge.GapMultipleImplementations, Symbol: method.symbol(),
		Message: "Several classes implement this method; which one runs is not known.",
		Source:  a.ix.Ref(from.file, node, from.symbol()),
	}
	for _, m := range found {
		g.Candidates = append(g.Candidates, a.ix.Ref(m.file, m.node.Field("name"), m.symbol()))
	}
	a.addGap(g, from.file)
}

// isRaiser reports a call that only builds the exception of a raise statement.
func (a *analysis) isRaiser(call nodeT) bool { return call.Parent().Kind() == "raise_statement" }
