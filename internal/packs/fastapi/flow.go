package fastapi

import (
	"slices"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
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
}

// follow emits the calls reachable from a function and returns what can reach
// its caller.
func (a *analysis) follow(fn *def, stack map[key]bool, depth int) outcome {
	if done, ok := a.memo[fn.key()]; ok {
		return done
	}
	f := a.flowOf(fn)
	var out outcome
	stack[fn.key()] = true
	defer delete(stack, fn.key())
	for _, ev := range f.events {
		if ev.raise {
			if r, ok := a.raisedBy(fn, f.s, ev.node); ok && !a.caught(r, ev.guards) {
				out.raised = append(out.raised, r)
			}
			continue
		}
		call := convert(ev.node)
		target := a.code.callable(f.s, *call.base, 0)
		if target == nil || a.isRaiser(ev.node) {
			continue
		}
		targets := []*def{target}
		if found, abstract := a.code.implementations(target); abstract {
			if len(found) != 1 {
				if len(found) > 1 {
					a.severalImplementations(target, found, fn, ev.node)
				}
				continue
			}
			targets = found
		}
		target = targets[0]
		at := a.ix.Ref(fn.file, ev.node, fn.symbol())
		if site := (callKey{fn.key(), ev.node.Range().StartByte, target.key()}); !a.calls[site] {
			a.calls[site] = true
			a.fact(knowledge.KindCall, "", fn.symbol(), knowledge.Value{From: fn.symbol(), To: target.symbol()},
				sources(at, a.ix.Ref(target.file, target.node.Field("name"), target.symbol()))...)
		}
		if stack[target.key()] {
			continue
		}
		if depth >= maxDepth {
			a.gap(knowledge.GapLimitReached, target.symbol(), fn.file, ev.node, "Calls are nested too deeply to follow.")
			continue
		}
		for _, r := range a.follow(target, stack, depth+1).raised {
			if !a.caught(r, ev.guards) {
				r.calls = append(slices.Clip(r.calls), at)
				out.raised = append(out.raised, r)
			}
		}
	}
	a.memo[fn.key()] = out
	return out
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
