package express

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

const maxCallDepth = 8

// response is one status a function sends; status 0 means none is stated.
type response struct {
	status   int
	computed bool
	pending  bool // set by res.status without sending
	caught   bool // inside a catch clause
	ref      knowledge.SourceRef
}

// read is a property of the request that a function reads; name is "" when
// the whole part is read.
type read struct {
	part, name, symbol string
	ref                knowledge.SourceRef
}

// walker reads one function of the chain and those it calls.
type walker struct {
	r         *run
	s         step
	symbol    string
	final     bool
	responses []response
	forwarded bool // calls next
	// validated is set after a schema check that does not throw.
	validated bool
}

// frame is the function being read.
type frame struct {
	f      *file
	env    env
	symbol string
	// roles names what variables hold: "req", "res", "next", "req.body"...
	roles  map[string]string
	depth  int
	stack  []string
	caught []string // names of the catch parameters in scope
	sink   *[]thrown
}

var requestRoles = []string{"req", "res", "next"}

func (r *run) walk(s step, symbol string, final bool) *walker {
	w := &walker{r: r, s: s, symbol: symbol, final: final}
	f := frame{f: s.fn.file, env: env{}, symbol: symbol, roles: map[string]string{}, sink: &r.thrown}
	maps.Copy(f.env, s.fn.env)
	for i, p := range parameters(s.fn.node) {
		if i >= len(requestRoles) {
			break
		}
		id, _, _ := pattern(p)
		if id.Kind() == "object_pattern" && i == 0 {
			w.destructure(f, id, "req")
			continue
		}
		f.roles[id.Text()] = requestRoles[i]
	}
	before := len(r.thrown)
	w.visit(f, s.fn.node.Field("body"))
	if !isAsync(s.fn.node) || s.fn.wrapped {
		for i := before; i < len(r.thrown); i++ {
			r.thrown[i].forwarded = true
		}
	}
	return w
}

// path returns the request path an expression names, such as "req.body.id".
func (w *walker) path(f frame, n node) string {
	switch n.Kind() {
	case "identifier":
		return f.roles[n.Text()]
	case "member_expression":
		if base := w.path(f, n.Field("object")); base != "" {
			return base + "." + n.Field("property").Text()
		}
	case "subscript_expression":
		if base := w.path(f, n.Field("object")); base != "" {
			index := w.r.a.eval(f.f, n.Field("index"), f.env, 0)
			if index.kind != vString {
				return base + ".*"
			}
			return base + "." + index.text
		}
	case "parenthesized_expression", "as_expression", "non_null_expression", "satisfies_expression", "await_expression":
		for _, c := range n.NamedChildren() {
			return w.path(f, c)
		}
	case "binary_expression":
		if op := n.Field("operator").Text(); op == "||" || op == "??" {
			return w.path(f, n.Field("left"))
		}
	}
	return ""
}

func (w *walker) read(f frame, path string, at node) {
	parts := strings.Split(path, ".")
	if len(parts) < 2 || parts[0] != "req" || !slices.Contains([]string{"body", "query", "headers"}, parts[1]) {
		return
	}
	out := read{part: parts[1], symbol: f.symbol, ref: w.r.a.line(f.f, at, f.symbol)}
	if len(parts) > 2 {
		out.name = parts[2]
	}
	w.r.reads = append(w.r.reads, out)
}

func (w *walker) destructure(f frame, objectPattern node, base string) {
	for _, p := range objectPattern.NamedChildren() {
		var key, local node
		switch p.Kind() {
		case "shorthand_property_identifier_pattern":
			key, local = p, p
		case "pair_pattern":
			key, local = p.Field("key"), p.Field("value")
		case "object_assignment_pattern":
			key, local = p.Field("left"), p.Field("left")
		default:
			continue
		}
		path := base + "." + strings.Trim(key.Text(), "\"'")
		if local.Kind() == "object_pattern" {
			w.destructure(f, local, path)
			continue
		}
		f.roles[local.Text()] = path
		w.read(f, path, p)
	}
}

func (w *walker) visit(f frame, n node) {
	if n.IsZero() || w.r.a.ctx.Err() != nil {
		return
	}
	switch n.Kind() {
	case "variable_declarator":
		name, value := n.Field("name"), n.Field("value")
		if base := w.path(f, value); base != "" {
			switch name.Kind() {
			case "identifier":
				f.roles[name.Text()] = base
			case "object_pattern":
				w.destructure(f, name, base)
			}
		}
		w.visit(f, value)
		return
	case "assignment_expression":
		left := n.Field("left")
		if w.path(f, left.Field("object")) == "res" && left.Field("property").Text() == "statusCode" {
			w.status(f, n.Field("right"), n, true)
		}
		if w.path(f, left) != "" {
			w.visit(f, n.Field("right"))
			return
		}
	case "member_expression", "subscript_expression":
		if path := w.path(f, n); path != "" {
			w.read(f, path, n)
			return
		}
	case "call_expression":
		if w.invocation(f, n) {
			return
		}
	case "throw_statement":
		for _, c := range n.NamedChildren() {
			w.throw(f, c, n, false)
		}
	case "try_statement":
		w.try(f, n)
		return
	case "if_statement":
		if w.never(f, n.Field("condition")) {
			w.visit(f, n.Field("alternative"))
			return
		}
	}
	for _, c := range n.NamedChildren() {
		w.visit(f, c)
	}
}

// invocation reads a call. It reports whether its parts were read.
func (w *walker) invocation(f frame, n node) bool {
	fn, args := n.Field("function"), arguments(n)
	if w.responseChain(f, n) {
		return true
	}
	if fn.Kind() == "identifier" && f.roles[fn.Text()] == "next" {
		w.forwarded = true
		if len(args) == 1 && args[0].Kind() != "string" && !slices.Contains(f.caught, args[0].Text()) {
			w.throw(f, args[0], n, true)
		}
		return false
	}
	if fn.Kind() == "identifier" && fn.Text() == "reject" && len(args) == 1 && args[0].Kind() == "new_expression" {
		w.throw(f, args[0], n, true)
	}
	if fn.Kind() == "member_expression" {
		property := fn.Field("property").Text()
		if w.path(f, fn.Field("object")) == "req" && (property == "get" || property == "header") && len(args) == 1 {
			if name := w.r.a.eval(f.f, args[0], f.env, 0); name.kind == vString {
				w.read(f, "req.headers."+name.text, n)
			}
		}
		// "fn(req).catch(next)" forwards what is rejected.
		if property == "catch" && len(args) == 1 && f.roles[args[0].Text()] == "next" {
			w.forwarded = true
		}
	}
	if logs(fn) {
		return true
	}
	if w.schemaCall(f, n) {
		return false
	}
	w.follow(f, n)
	return false
}

// follow walks into the function of the project that a call reaches.
func (w *walker) follow(f frame, n node) {
	a := w.r.a
	fn, args := n.Field("function"), arguments(n)
	callee := a.eval(f.f, fn, f.env, 0)
	if callee.kind == vLib && strings.HasPrefix(callee.text, injected+".") {
		a.gap(knowledge.GapDynamicDispatch, "Container.get", "Services that a container hands out are not followed; their errors are not known.",
			w.r.op.id, a.line(f.f, n, f.symbol))
	}
	if callee.kind != vFunc || callee.node.IsZero() {
		return
	}
	body := callee.node.Field("body")
	if body.IsZero() {
		w.abstract(f, n, callee)
		return
	}
	if strings.Contains(callee.text, ".") || callee.file != f.f && callee.text != "" {
		value := knowledge.Value{From: f.symbol, To: callee.text}
		a.fact(knowledge.KindCall, "", f.symbol, value,
			chain(a.line(f.f, n, f.symbol), a.line(callee.file, callee.node, callee.text)))
	}
	at := spotOf(callee.file, callee.node)
	key := fmt.Sprint(at.path, at.start)
	if i := slices.Index(f.stack, key); i >= 0 {
		w.r.cut = min(w.r.cut, i)
		return
	}
	inner := frame{
		f: callee.file, env: env{}, symbol: callee.text, roles: map[string]string{}, depth: f.depth + 1,
		stack: append(slices.Clone(f.stack), key), sink: f.sink,
	}
	if inner.symbol == "" {
		inner.symbol = f.symbol
	}
	maps.Copy(inner.env, callee.env)
	for i, p := range parameters(callee.node) {
		id, _, _ := pattern(p)
		if i >= len(args) {
			continue
		}
		if path := w.path(f, args[i]); path != "" {
			if id.Kind() == "object_pattern" {
				w.destructure(inner, id, path)
			} else {
				inner.roles[id.Text()] = path
			}
			continue
		}
		if v := a.eval(f.f, args[i], f.env, 0); v.kind != vUnknown {
			inner.env[id.Text()] = v
		}
	}
	w.enter(f, n, inner, body)
}

// abstract reports a call on an interface that several classes implement.
func (w *walker) abstract(f frame, n node, callee value) {
	a := w.r.a
	owner, method, ok := strings.Cut(callee.text, ".")
	if !ok {
		return
	}
	symbol, found := a.idx.Resolve(callee.file.path, owner)
	if !found {
		return
	}
	impls := a.idx.Implementations(symbol.Qualified)
	switch {
	case len(impls) > 1:
		var candidates []knowledge.SourceRef
		for _, impl := range impls {
			candidates = append(candidates, a.line(a.file(impl.File), impl.Node, impl.Name))
		}
		a.gap(knowledge.GapMultipleImplementations, callee.text, "Several classes implement this call; none is assumed.",
			w.r.op.id, a.line(f.f, n, f.symbol), candidates...)
	case len(impls) == 1:
		if target := a.file(impls[0].File); target != nil {
			member := a.classMember(value{kind: vInstance, text: impls[0].Name, file: target, node: impls[0].Node}, method, 0)
			if member.kind == vFunc {
				w.visit(frame{f: member.file, env: env{}, symbol: member.text, roles: map[string]string{},
					depth: f.depth + 1, stack: f.stack, sink: f.sink}, member.node.Field("body"))
			}
		}
	}
}

// never reports the length of an empty rest parameter, which is never true.
func (w *walker) never(f frame, condition node) bool {
	for _, c := range condition.NamedChildren() {
		if c.Kind() == "member_expression" && c.Field("property").Text() == "length" {
			v := f.env[c.Field("object").Text()]
			return v.kind == vArray && v.node.IsZero()
		}
	}
	return false
}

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
	if raised, ok := r.walked[key]; ok {
		r.raise(f.sink, raised...)
		return
	}
	if r.followed >= maxFollowed || inner.depth > maxCallDepth {
		r.a.gap(knowledge.GapLimitReached, inner.symbol, "This call was not followed: the limit of calls was reached.",
			r.op.id, r.a.line(f.f, call, f.symbol))
		return
	}
	r.followed++
	var raised []thrown
	sink := inner.sink
	inner.sink = &raised
	outer := r.cut
	r.cut = math.MaxInt
	w.visit(inner, body)
	// What was cut short by a recursion into a caller is not the whole answer
	// of this function: it is read again where it is called from elsewhere.
	if own := len(inner.stack) - 1; r.cut >= own {
		r.walked[key] = raised
		r.cut = outer
	} else {
		r.cut = min(outer, r.cut)
	}
	r.raise(sink, raised...)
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
