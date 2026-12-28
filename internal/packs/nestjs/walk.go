package nestjs

import (
	"maps"
	"regexp"
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// walk follows what one operation runs.
type walk struct {
	a         *analysis
	operation string
	thrown    []thrown
	// visited holds the depth each body was last read at: it is read again when
	// reached from a shallower caller, which sees further below it.
	visited map[string]int
	cut     map[string]cut // bodies the depth limit stopped at
	read    int            // bodies read
}

// frame is the function being read.
type frame struct {
	file, symbol string
	self         *class // nil in a function
	name         string // of the method
	locals       map[string]syntax.Node
	depth        int
	swallowed    bool                // what is thrown here is caught
	call         knowledge.SourceRef // the call that led here
}

func (a *analysis) newWalk(operation string) *walk {
	return &walk{a: a, operation: operation, visited: map[string]int{}, cut: map[string]cut{}}
}

func (w *walk) method(m member, self *class, depth int, swallowed bool, call knowledge.SourceRef) {
	w.body(m.node.Field("body"), frame{
		file: m.owner.file, symbol: m.symbol(), self: self, name: m.name,
		depth: depth, swallowed: swallowed, call: call,
	})
}

func (w *walk) body(body syntax.Node, f frame) {
	key := classKey(f.file, body)
	if f.swallowed {
		key += " caught"
	}
	if body.IsZero() {
		return
	}
	if f.depth > maxDepth {
		w.cut[key] = cut{f.symbol, w.a.ref(f.file, body, f.symbol)}
		return
	}
	before, again := w.visited[key]
	if again && before <= f.depth {
		return
	}
	w.visited[key] = f.depth
	if !again {
		if w.read >= maxBodiesPerOperation || w.a.calls >= maxCalls {
			w.a.limited("calls", limitedCalls, w.operation, w.a.ref(f.file, body, f.symbol))
			return
		}
		w.read++
	}
	read := w.a.readBody(f.file, body)
	f.locals = read.locals
	for _, s := range read.sites {
		w.site(s, f)
	}
}

// bodySite is a place of a body that matters to a walk.
type bodySite struct {
	node      syntax.Node
	swallowed bool // a catch clause around it keeps what it throws
	handler   bool // a catch clause that hands its error to a function
}

type bodyRead struct {
	locals map[string]syntax.Node
	sites  []bodySite
}

// readBody lists the sites of a body, once: every walk reads the same tree.
func (a *analysis) readBody(file string, body syntax.Node) bodyRead {
	key := classKey(file, body)
	if out, ok := a.bodyMemo[key]; ok {
		return out
	}
	out := bodyRead{locals: localsOf(body)}
	var scan func(n syntax.Node, swallowed bool)
	scan = func(n syntax.Node, swallowed bool) {
		switch n.Kind() {
		case "try_statement":
			handler := n.Field("handler")
			inner := swallowed || !handler.IsZero() && !rethrows(handler)
			if inner && !swallowed && handsOn(handler) {
				out.sites = append(out.sites, bodySite{node: handler, handler: true})
			}
			scan(n.Field("body"), inner)
			if !handler.IsZero() {
				scan(handler, swallowed)
			}
			if finally := n.Field("finalizer"); !finally.IsZero() {
				scan(finally, swallowed)
			}
			return
		case "new_expression", "call_expression":
			out.sites = append(out.sites, bodySite{node: n, swallowed: swallowed})
		}
		for _, c := range n.NamedChildren() {
			scan(c, swallowed)
		}
	}
	scan(body, false)
	a.bodyMemo[key] = out
	return out
}

func (w *walk) site(s bodySite, f frame) {
	f.swallowed = f.swallowed || s.swallowed
	switch {
	case s.handler:
		if !f.swallowed {
			w.a.unsupported(f.symbol, "A catch clause hands the error to a function; what the request then answers is not read.",
				w.operation, w.a.ref(f.file, s.node, f.symbol))
		}
	case s.node.Kind() == "new_expression":
		w.creation(s.node, f)
	case w.a.calls >= maxCalls:
		w.a.limited("calls", limitedCalls, w.operation, w.a.ref(f.file, s.node, f.symbol))
	default:
		w.a.calls++
		w.invocation(s.node, f)
	}
}

// rethrows reports a catch clause that lets what it caught go on.
func rethrows(handler syntax.Node) bool {
	caught, found := handler.Field("parameter").Text(), false
	visit(handler.Field("body"), func(n syntax.Node) bool {
		if n.Kind() == "throw_statement" && len(n.NamedChildren()) > 0 {
			found = found || n.NamedChildren()[0].Text() == caught
		}
		return !found
	})
	return found
}

// handsOn reports a catch clause that passes what it caught to something other
// than a log.
func handsOn(handler syntax.Node) bool {
	caught, found := handler.Field("parameter").Text(), false
	visit(handler.Field("body"), func(n syntax.Node) bool {
		if n.Kind() == "call_expression" && !logging.MatchString(n.Field("function").Text()) {
			found = found || slices.ContainsFunc(arguments(n), func(x syntax.Node) bool { return x.Text() == caught })
		}
		return !found
	})
	return found && caught != ""
}

var logging = regexp.MustCompile(`(?i)log|console|warn|debug|trace`)

func (w *walk) creation(n syntax.Node, f frame) {
	a := w.a
	if f.swallowed {
		return
	}
	name := n.Field("constructor").Text()
	module, exported := a.origin(f.file, name)
	var c *class
	switch {
	case module == "@nestjs/common" && (builtins[exported] != 0 || exported == httpException):
	case module != "":
		return
	default:
		if c = a.resolve(f.file, name); c == nil || !a.isException(c) {
			return
		}
		exported = c.name
	}
	// An exception given to another one is its cause.
	for p := n.Parent(); p.Kind() == "arguments" || p.Kind() == "object" || p.Kind() == "pair"; p = p.Parent() {
		if p.Kind() == "arguments" && p.Parent().Kind() == "new_expression" {
			return
		}
	}
	site := n
	if p := n.Parent(); p.Kind() == "throw_statement" {
		site = p
	}
	ref := a.ref(f.file, site, f.symbol)
	// A body read twice throws the same again.
	if slices.ContainsFunc(w.thrown, func(t thrown) bool { return t.ref == ref && t.name == exported }) {
		return
	}
	w.thrown = append(w.thrown, thrown{name: exported, class: c, args: arguments(n), file: f.file, ref: ref, call: f.call})
}

func (w *walk) invocation(n syntax.Node, f frame) {
	a := w.a
	fn := callee(n)
	ref := a.ref(f.file, fn, f.symbol)
	if fn.Kind() == "identifier" {
		w.function(fn.Text(), f, ref)
		return
	}
	if fn.Kind() != "member_expression" {
		return
	}
	object, name := fn.Field("object"), fn.Field("property").Text()
	ref = a.span(f.file, object, fn.Field("property"), f.symbol)
	follow := func(c, self *class) {
		if c == nil {
			return
		}
		if m, ok := a.method(c, name); ok {
			w.method(m, self, f.depth+1, f.swallowed, ref)
		}
	}
	switch {
	case object.Kind() == "this":
		follow(f.self, f.self)
	case object.Kind() == "super" && f.self != nil:
		parent := a.parent(f.self)
		follow(parent, f.self)
	case object.Kind() == "member_expression" && object.Field("object").Kind() == "this" && f.self != nil:
		w.injected(f, object.Field("property").Text(), name, ref)
	case object.Kind() == "identifier":
		if v, ok := f.locals[object.Text()]; ok {
			if v = unwrap(v); v.Kind() == "new_expression" {
				c := a.resolve(f.file, v.Field("constructor").Text())
				follow(c, c)
			}
			return
		}
		c := a.resolve(f.file, object.Text())
		follow(c, c)
	}
}

// function reads a function of the project.
func (w *walk) function(name string, f frame, ref knowledge.SourceRef) {
	s, ok := w.a.idx.Resolve(f.file, name)
	if !ok || s.Kind != reader.KindFunction || isTestFile(s.File) {
		return
	}
	n := s.Node
	if v := n.Field("value"); !v.IsZero() {
		n = v
	}
	w.body(n.Field("body"), frame{file: s.File, symbol: s.Name, depth: f.depth + 1, swallowed: f.swallowed, call: ref})
}

// cut is a body that was not read because it lies too deep.
type cut struct {
	symbol string
	at     knowledge.SourceRef
}

// finish reports the bodies that were never read because of the depth limit.
func (w *walk) finish() {
	for _, key := range slices.Sorted(maps.Keys(w.cut)) {
		if _, read := w.visited[key]; !read {
			w.a.limited(w.cut[key].symbol, "Calls go deeper than the limit and are not followed further.",
				w.operation, w.cut[key].at)
		}
	}
}
