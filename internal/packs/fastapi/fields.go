package fastapi

import (
	"slices"
	"strings"
	"unicode"
)

// field is one attribute of a model.
type field struct {
	name     string // as sent
	declared string // as written
	class    *def   // where it is written
	node     nodeT  // the assignment
	at       nodeT  // the annotation
	t        typeInfo
	required bool
	// uncertain reports that the name sent is not known.
	uncertain bool
	explicit  bool // an alias states the name
}

// validator is a method that checks values in code.
type validator struct {
	class  *def
	method string
	node   nodeT // the decorator
	fields []string
}

// shape is what a class and its project bases declare.
type shape struct {
	fields     []field
	validators []validator
	external   []string // library bases that cannot be read
	generator  nodeT    // an alias generator that is not understood
	generated  *def     // the class that declares it
}

// shapeOf reads a model, base classes first, so that a subclass overrides.
func (c *code) shapeOf(d *def, bound bindings, sent bool, depth int) shape {
	out := c.declared(d, bound, sent, depth)
	naming, node, class := c.aliasGenerator(d)
	if c.byName {
		for i := range out.fields {
			out.fields[i].name = out.fields[i].declared
		}
		return out
	}
	if naming == "" {
		return out
	}
	if naming == unknownGenerator {
		out.generator, out.generated = node, class
	}
	for i := range out.fields {
		switch f := &out.fields[i]; {
		case f.explicit: // a stated alias wins
		case naming == unknownGenerator:
			f.uncertain = true
		default:
			f.name = renamed(naming, f.declared)
		}
	}
	return out
}

// declared collects what a class and its project bases declare.
func (c *code) declared(d *def, bound bindings, sent bool, depth int) shape {
	var out shape
	if depth > maxDepth {
		return out
	}
	for _, n := range slices.Backward(namedChildren(d.node.Field("superclasses"))) {
		if n.Kind() == "keyword_argument" {
			continue
		}
		e := convert(n)
		inner := bindings{}
		if e.kind == exprSubscript {
			base, ok := c.denote(d.scope, e.base.text)
			if ok && base.kind == defClass {
				for i, v := range typeVars(base) {
					if i < len(e.args) {
						inner[v] = c.typeOf(d.scope, e.args[i], bound, 0)
					}
				}
			}
			e = *e.base
		}
		base, ok := c.denote(d.scope, e.text)
		switch {
		case !ok:
		case base.kind == defClass && base.key() != d.key():
			s := c.declared(base, inner, sent, depth+1)
			out.fields = append(out.fields, s.fields...)
			out.validators = append(out.validators, s.validators...)
			out.external = append(out.external, s.external...)
		case base.kind == defLibrary && !slices.Contains(modelBases, last(base.name)) &&
			!slices.Contains(plainBases, last(base.name)):
			out.external = append(out.external, last(base.name))
		}
	}
	for _, n := range namedChildren(d.node.Field("body")) {
		if n.Kind() == "decorated_definition" {
			out.validators = append(out.validators, c.validators(d, n)...)
			continue
		}
		if x := namedChildren(n); n.Kind() == "expression_statement" && len(x) == 1 {
			n = x[0]
		}
		f, ok := c.field(d, n, bound, sent)
		if !ok {
			continue
		}
		out.fields = slices.DeleteFunc(out.fields, func(o field) bool { return o.declared == f.declared })
		out.fields = append(out.fields, f)
	}
	return out
}

func (c *code) field(d *def, n nodeT, bound bindings, sent bool) (field, bool) {
	left, annotation := n.Field("left"), n.Field("type")
	name := left.Text()
	if n.Kind() != "assignment" || left.Kind() != "identifier" || annotation.IsZero() ||
		strings.HasPrefix(name, "_") || name == "model_config" {
		return field{}, false
	}
	e := convert(annotation)
	if e.kind == exprSubscript && last(e.base.text) == "ClassVar" {
		return field{}, false
	}
	f := field{name: name, declared: name, class: d, node: n, at: annotation,
		t: c.typeOf(d.scope, e, bound, 0), required: true}
	var value expr
	if right := n.Field("right"); !right.IsZero() {
		value = convert(right)
	}
	calls := []metadata{}
	for _, m := range f.t.meta {
		if m.e.kind == exprCall && last(m.e.base.text) == "Field" {
			calls = append(calls, m)
		}
	}
	switch {
	case value.zero():
		f.required = !c.v1 || !f.t.nullable
	case value.kind == exprCall && value.base.kind == exprName && last(value.base.text) == "Relationship":
		return field{}, false
	case value.kind == exprCall && value.base.kind == exprName && last(value.base.text) == "Field":
		calls = append(calls, metadata{value, d.scope})
		f.t.rules = append(slices.Clip(f.t.rules), c.keywordConstraints(d.scope, value)...)
		if v, ok := value.argAt(0, "default"); ok && v.kind != exprEllipsis {
			f.required = false
		}
	case value.kind != exprEllipsis:
		f.required = false
	}
	aliases := []string{"alias", "validation_alias"}
	if sent {
		aliases = []string{"alias", "serialization_alias"}
	}
	for _, m := range calls {
		if _, ok := m.e.arg("default_factory"); ok {
			f.required = false
		}
		if v, ok := m.e.arg("default"); ok && v.kind != exprEllipsis {
			f.required = false
		}
		for _, key := range aliases {
			if v, ok := m.e.arg(key); ok {
				if text, readable := c.text(m.s, v, 0); readable {
					f.name, f.explicit = text, true
					break
				}
			}
		}
	}
	return f, true
}

func renamed(generator, name string) string {
	switch generator {
	case "humps.camelize":
		return camelize(name)
	case "humps.pascalize":
		return pascalize(name)
	case "humps.decamelize":
		return decamelize(name)
	}
	if generator == "to_snake" {
		return name
	}
	parts := strings.Split(name, "_")
	for i, p := range parts {
		if (i > 0 || generator == "to_pascal") && p != "" {
			r := []rune(p)
			r[0] = unicode.ToUpper(r[0])
			parts[i] = string(r)
		}
	}
	return strings.Join(parts, "")
}

func (c *code) validators(d *def, n nodeT) []validator {
	method := n.Field("definition").Field("name").Text()
	var out []validator
	for _, decorator := range namedChildren(n) {
		if decorator.Kind() != "decorator" || len(namedChildren(decorator)) == 0 {
			continue
		}
		e := convert(namedChildren(decorator)[0])
		callee := e
		if e.kind == exprCall {
			callee = *e.base
		}
		v := validator{class: d, method: method, node: decorator}
		switch last(callee.text) {
		case "field_validator", "validator":
			for _, a := range e.args {
				v.fields = append(v.fields, a.text)
			}
		case "model_validator", "root_validator":
		default:
			continue
		}
		out = append(out, v)
	}
	return out
}
