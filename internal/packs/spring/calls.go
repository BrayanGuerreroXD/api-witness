package spring

import (
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/brayanguerrero/apiwitness/internal/reader"
	"github.com/brayanguerrero/apiwitness/internal/reader/syntax"
)

// target is the receiver of a call.
type target struct {
	class    *class
	dispatch bool   // an interface or abstract type: an implementation runs
	injected *field // set when the receiver is an injected component
	owner    *class // declares the injected field
}

// receiver finds the project type a call is made on. A zero object is a call
// on the class itself.
func (w *walk) receiver(object syntax.Node, f frame) (target, bool) {
	a, own := w.a, f.m.owner
	switch object.Kind() {
	case "", "this":
		return target{class: f.self}, true
	case "super":
		if len(own.extends) == 0 {
			break
		}
		c := a.resolve(own.file, own.extends[0].Text())
		return target{class: c}, c != nil
	case "object_creation_expression":
		c := a.resolve(own.file, object.Field("type").Text())
		return target{class: c}, c != nil
	case "identifier":
		name := object.Text()
		if local, ok := f.locals[name]; ok {
			c := a.resolve(own.file, local.typ.Text())
			return target{class: c, dispatch: c != nil && (c.abstract || c.kind == reader.KindInterface)}, c != nil
		}
		if field, owner := a.fieldOf(own, name); field != nil {
			return a.component(field, owner)
		}
		c := a.resolve(own.file, name)
		return target{class: c}, c != nil
	case "field_access":
		if object.Field("object").Kind() == "this" {
			if field, owner := a.fieldOf(own, object.Field("field").Text()); field != nil {
				return a.component(field, owner)
			}
		}
	}
	return target{}, false
}

func (a *analysis) component(f *field, owner *class) (target, bool) {
	c := a.resolve(owner.file, f.typ.Text())
	if c == nil || f.static || c.kind != reader.KindClass && c.kind != reader.KindInterface {
		return target{}, false
	}
	return target{class: c, injected: f, owner: owner}, true
}

func (w *walk) invocation(n syntax.Node, f frame) {
	object, name := n.Field("object"), n.Field("name").Text()
	if w.statusCall(n, f) {
		return
	}
	t, ok := w.receiver(object, f)
	if !ok {
		return
	}
	start := n
	if !object.IsZero() {
		start = object
	}
	ref := w.a.span(f.m.owner.file, start, n.Field("name"), f.m.symbol())
	w.follow(t, name, len(n.Field("arguments").NamedChildren()), ref, f)
}

func (w *walk) reference(n syntax.Node, f frame) {
	parts := n.NamedChildren()
	if len(parts) == 0 {
		return
	}
	object := parts[0]
	name := ""
	if len(parts) > 1 {
		name = parts[len(parts)-1].Text()
	}
	if name == "" { // "X::new"
		w.creation(n, object, f)
		return
	}
	if simpleName(object.Text()) == "ResponseEntity" {
		w.entity(n, name, syntax.Node{}, f)
		return
	}
	if t, ok := w.receiver(object, f); ok {
		w.follow(t, name, -1, w.a.ref(f.m.owner.file, n, f.m.symbol()), f)
	}
}

// follow walks into the method that a call reaches, when one implementation
// exists.
func (w *walk) follow(t target, name string, args int, ref knowledge.SourceRef, f frame) {
	a := w.a
	if t.injected == nil && !t.dispatch {
		self := t.class
		found := a.methodsNamed(t.class, name, args)
		if len(found) == 0 && t.class == f.self {
			self, found = a.staticImport(f.m.owner, name, args)
		}
		for _, m := range found {
			w.method(self, m, f.depth+1, f.caught)
		}
		return
	}
	impls := a.implementations(t.class)
	symbol := a.typeName(t.class) + "." + name
	if len(impls) > 1 {
		a.gap(knowledge.GapMultipleImplementations, symbol,
			"Several classes implement this call; none is assumed.", w.operation, ref, a.candidates(impls, name, args)...)
		return
	}
	to := t.class
	if len(impls) == 1 {
		to = impls[0]
	}
	found := a.methodsNamed(to, name, args)
	if len(impls) == 0 && len(found) == 0 && !a.generatedByLibrary(to) {
		a.gap(knowledge.GapDynamicDispatch, symbol, "No class of the project implements this call.", w.operation, ref)
	}
	if t.injected != nil {
		w.callFact(t, to, name, ref, f)
	}
	for _, m := range found {
		w.a.methodValidation(to, m, w.operation)
		w.method(to, m, f.depth+1, f.caught)
	}
}

// candidates cites the method of each implementation.
func (a *analysis) candidates(impls []*class, name string, args int) []knowledge.SourceRef {
	var out []knowledge.SourceRef
	for _, impl := range impls {
		file, node, symbol := impl.file, impl.node.Field("name"), impl.short
		if found := a.methodsNamed(impl, name, args); len(found) > 0 {
			file, node, symbol = found[0].owner.file, found[0].node.Field("name"), found[0].symbol()
		}
		out = append(out, a.ref(file, node, symbol))
	}
	return out
}

// callFact records a call on an injected component, once.
func (w *walk) callFact(t target, to *class, name string, ref knowledge.SourceRef, f frame) {
	a := w.a
	from := a.typeName(f.m.owner) + "." + f.m.name
	value := knowledge.Value{From: from, To: a.typeName(to) + "." + name}
	id := knowledge.FactID(knowledge.KindCall, "", from, value)
	if a.seen[id] {
		return
	}
	a.seen[id] = true
	// The other link is the declaration of the called method, or of the field
	// when the method comes from a library.
	declaration := a.span(t.owner.file, t.injected.typ, t.injected.ident, t.owner.short+"."+t.injected.name)
	for _, c := range a.lineage(to) {
		if i := slices.IndexFunc(c.methods, func(m *method) bool { return m.name == name }); i >= 0 {
			declaration = a.ref(c.file, c.methods[i].node.Field("name"), c.methods[i].symbol())
			break
		}
	}
	a.fact(knowledge.KindCall, "", from, value, chain(ref, declaration)...)
}

// staticImport finds a method that a file imports by name.
func (a *analysis) staticImport(c *class, name string, args int) (*class, []*method) {
	f, ok := a.idx.File(c.file)
	if !ok {
		return nil, nil
	}
	for _, imp := range f.Imports {
		if imp.Local == name || imp.Wildcard {
			if owner := a.classes[imp.Module]; owner != nil {
				if found := a.methodsNamed(owner, name, args); len(found) > 0 {
					return owner, found
				}
			}
		}
	}
	return nil, nil
}

// providedAnnotations mark interfaces that a library implements at run time or
// while compiling.
var providedAnnotations = []string{
	"Repository", "RepositoryDefinition", "Mapper", "FeignClient", "HttpExchange", "RegisterRestClient",
}

// generatedByLibrary reports an interface with a known provider of its
// implementation, such as a data repository, a mapper or an HTTP client.
func (a *analysis) generatedByLibrary(c *class) bool {
	for _, t := range a.lineage(c) {
		if t.anns.has(providedAnnotations...) {
			return true
		}
		for _, m := range t.methods {
			if m.anns.has("GetExchange", "PostExchange", "PutExchange", "DeleteExchange", "HttpExchange") {
				return true
			}
		}
		for _, s := range t.supers {
			name := simpleName(s.Text())
			if a.resolve(t.file, s.Text()) == nil && (strings.HasSuffix(name, "Repository") || strings.HasSuffix(name, "Mapper")) {
				return true
			}
		}
	}
	return false
}

// methodValidation reports arguments that are checked when a method of a
// validated component is called, which adds a failure the outcomes do not show.
func (a *analysis) methodValidation(c *class, m *method, operation string) {
	if !c.anns.has("Validated") {
		return
	}
	checked := slices.ContainsFunc(m.params, func(p param) bool {
		return slices.ContainsFunc(p.anns, func(an annotation) bool {
			_, known := knownConstraints[an.name]
			custom := a.resolve(m.owner.file, an.full)
			return an.name == "Valid" || known || custom != nil && custom.anns.has("Constraint")
		})
	})
	if checked && operation != "" {
		a.unsupported(m.symbol(), "Arguments are validated when this is called; the failure is not recorded.",
			operation, a.ref(m.owner.file, m.node.Field("name"), m.symbol()))
	}
}
