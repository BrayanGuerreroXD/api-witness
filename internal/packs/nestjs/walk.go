package nestjs

import (
	"regexp"
	"slices"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/brayanguerrero/apiwitness/internal/reader"
	"github.com/brayanguerrero/apiwitness/internal/reader/syntax"
)

// walk follows what one operation runs.
type walk struct {
	a         *analysis
	operation string
	thrown    []thrown
	visited   map[string]bool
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
	return &walk{a: a, operation: operation, visited: map[string]bool{}}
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
	if body.IsZero() || f.depth > maxDepth || w.visited[key] {
		return
	}
	w.visited[key] = true
	f.locals = localsOf(body)
	w.node(body, f)
}

func (w *walk) node(n syntax.Node, f frame) {
	switch n.Kind() {
	case "try_statement":
		handler := n.Field("handler")
		inner := f
		inner.swallowed = f.swallowed || !handler.IsZero() && !rethrows(handler)
		if inner.swallowed && !f.swallowed && handsOn(handler) {
			w.a.unsupported(f.symbol, "A catch clause hands the error to a function; what the request then answers is not read.",
				w.operation, w.a.ref(f.file, handler, f.symbol))
		}
		w.node(n.Field("body"), inner)
		if !handler.IsZero() {
			w.node(handler, f)
		}
		if finally := n.Field("finalizer"); !finally.IsZero() {
			w.node(finally, f)
		}
		return
	case "new_expression":
		w.creation(n, f)
	case "call_expression":
		w.invocation(n, f)
	}
	for _, c := range n.NamedChildren() {
		w.node(c, f)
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
	w.thrown = append(w.thrown, thrown{
		name: exported, class: c, args: arguments(n), file: f.file, ref: a.ref(f.file, site, f.symbol), call: f.call,
	})
}

func (w *walk) invocation(n syntax.Node, f frame) {
	a := w.a
	fn := n.Field("function")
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

// dependency is a field a constructor receives.
type dependency struct {
	owner     *class
	typ, node syntax.Node
	token     syntax.Node // of @Inject
}

// dependency finds an injected field of a class or of its parents.
func (a *analysis) dependency(c *class, name string) (dependency, bool) {
	for _, t := range a.lineage(c) {
		for _, m := range a.members(t, "method_definition", "public_field_definition") {
			if m.node.Kind() == "public_field_definition" {
				d, injected := m.decorators.find("Inject", "InjectRepository", "InjectModel")
				if m.name == name && injected {
					return dependency{t, annotation(m.node.Field("type")), m.node, d.arg(0)}, true
				}
				continue
			}
			if m.name != "constructor" {
				continue
			}
			for _, p := range m.node.Field("parameters").NamedChildren() {
				if p.Field("pattern").Text() != name {
					continue
				}
				out := dependency{owner: t, typ: annotation(p.Field("type")), node: p}
				for _, n := range childrenOfKind(p, "decorator") {
					if d := a.decorator(t.file, n); d.name == "Inject" {
						out.token = d.arg(0)
					}
				}
				return out, true
			}
		}
	}
	return dependency{}, false
}

// injected follows a call on an injected component.
func (w *walk) injected(f frame, field, name string, ref knowledge.SourceRef) {
	a := w.a
	d, ok := a.dependency(f.self, field)
	if !ok {
		return
	}
	typeName := d.typ.Text()
	if d.typ.Kind() == "generic_type" {
		typeName = d.typ.NamedChildren()[0].Text()
	}
	if module, exported := a.origin(d.owner.file, typeName); module == "@nestjs/cqrs" && name == "execute" {
		a.gap(knowledge.GapDynamicDispatch, exported+".execute",
			"The handler of the message is chosen at run time and is not followed.", w.operation, ref)
		return
	}
	to := w.target(d, typeName, name, ref)
	if to == nil {
		return
	}
	m, ok := a.method(to, name)
	if !ok {
		return
	}
	from := a.schemaName(f.self) + "." + f.name
	value := knowledge.Value{From: from, To: a.schemaName(to) + "." + name}
	declaration := a.ref(m.owner.file, m.node.Field("name"), m.symbol())
	a.fact(knowledge.KindCall, "", from, value, chain(ref, declaration)...)
	w.method(m, to, f.depth+1, f.swallowed, ref)
}

// target returns the class of the project that runs a call on a dependency.
func (w *walk) target(d dependency, typeName, name string, ref knowledge.SourceRef) *class {
	a := w.a
	typ := a.resolve(d.owner.file, typeName)
	key := ""
	switch {
	case !d.token.IsZero():
		key = a.token(d.owner.file, d.token)
	case typ != nil:
		key = typ.qualified
	}
	if p, ok := a.graph.providers[key]; ok && key != "" {
		if p.opaque {
			if typ != nil {
				a.gap(knowledge.GapDynamicDispatch, typ.name+"."+name,
					"A value or a factory provides this component; its class is not known.", w.operation, ref)
			}
			return nil
		}
		return p.class
	}
	if typ == nil || !typ.abstract && !typ.iface {
		return typ
	}
	if _, ok := a.method(typ, name); ok && typ.abstract && len(a.idx.Implementations(typ.qualified)) == 0 {
		return typ
	}
	var found []*class
	var candidates []knowledge.SourceRef
	for _, s := range a.idx.Implementations(typ.qualified) {
		if c := a.classes[classKey(s.File, s.Node)]; c != nil {
			found = append(found, c)
			candidates = append(candidates, a.ref(c.file, c.node.Field("name"), c.name))
		}
	}
	symbol := typ.name + "." + name
	switch {
	case len(found) == 1:
		return found[0]
	case len(found) > 1:
		slices.SortFunc(candidates, compareRefs)
		a.gap(knowledge.GapMultipleImplementations, symbol,
			"Several classes implement this call; none is assumed.", w.operation, ref, candidates...)
	default:
		a.gap(knowledge.GapDynamicDispatch, symbol, "No class of the project implements this call.", w.operation, ref)
	}
	return nil
}
