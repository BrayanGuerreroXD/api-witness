package nestjs

import (
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// dependency is a field a constructor receives.
type dependency struct {
	owner     *class
	typ, node syntax.Node
	token     syntax.Node // of @Inject
}

type fieldKey struct {
	class *class
	name  string
}

type fieldOf struct {
	dependency dependency
	found      bool
}

// dependency finds an injected field of a class or of its parents.
func (a *analysis) dependency(c *class, name string) (dependency, bool) {
	key := fieldKey{c, name}
	out, ok := a.fieldMemo[key]
	if !ok {
		out.dependency, out.found = a.findDependency(c, name)
		a.fieldMemo[key] = out
	}
	return out.dependency, out.found
}

func (a *analysis) findDependency(c *class, name string) (dependency, bool) {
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
	if p, ok := a.graph.providers[key]; ok && key != "" && (!p.choice || typ == nil || !typ.abstract && !typ.iface) {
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
