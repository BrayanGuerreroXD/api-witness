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
	var out shape
	if depth > maxDepth {
		return out
	}
	rename := ""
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
			s := c.shapeOf(base, inner, sent, depth+1)
			out.fields = append(out.fields, s.fields...)
			out.validators = append(out.validators, s.validators...)
			out.external = append(out.external, s.external...)
			if !s.generator.IsZero() {
				out.generator, out.generated = s.generator, s.generated
			}
		case base.kind == defLibrary && !slices.Contains(modelBases, last(base.name)) &&
			!slices.Contains(plainBases, last(base.name)):
			out.external = append(out.external, last(base.name))
		}
	}
	generator, node := c.aliasGenerator(d)
	switch generator {
	case "":
	case "to_camel", "to_pascal", "to_snake":
		rename = generator
	default:
		out.generator, out.generated = node, d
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
		if f.name == f.declared && rename != "" {
			f.name = renamed(rename, f.declared)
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
					f.name = text
					break
				}
			}
		}
	}
	return f, true
}

// aliasGenerator returns the alias generator a class configures.
func (c *code) aliasGenerator(d *def) (string, nodeT) {
	if m, ok := c.member(d, "model_config", maxDepth); ok && m.kind == defVariable {
		if v, ok := m.value().arg("alias_generator"); ok {
			return last(v.text), v.node
		}
	}
	if config, ok := c.member(d, "Config", maxDepth); ok && config.kind == defClass {
		if m, ok := c.member(config, "alias_generator", maxDepth); ok && m.kind == defVariable {
			v := m.value()
			return last(v.text), v.node
		}
	}
	return "", nodeT{}
}

func renamed(generator, name string) string {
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
