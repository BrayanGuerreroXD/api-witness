package spring

import (
	"strings"
	"unicode"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// schema emits the fields and constraints of a type and of those it holds.
func (a *analysis) schema(t *rtype, operation string, depth int) {
	switch {
	case t.elem != nil:
		a.schema(t.elem, operation, depth)
		return
	case t.kind != knowledge.TypeRef:
		return
	}
	for _, arg := range t.args {
		a.schema(arg, operation, depth+1)
	}
	if t.class == nil {
		a.externalGap(t, operation)
		return
	}
	name := a.schemaName(t)
	if a.seen["schema "+name] {
		return
	}
	if depth > maxTypeDepth {
		a.gap(knowledge.GapLimitReached, t.class.short, "Nested types go deeper than the limit.", operation,
			a.ref(t.class.file, t.class.node.Field("name"), t.class.short))
		return
	}
	a.seen["schema "+name] = true
	for _, p := range a.propertiesOf(t.class, t.args, 0) {
		a.property(name, p, operation, depth)
	}
}

// property is one JSON property of a type.
type property struct {
	name  string
	owner *class
	ident syntax.Node
	typ   syntax.Node
	anns  annotations
	env   map[string]*rtype
}

// propertiesOf lists the properties of a type, inherited ones first.
func (a *analysis) propertiesOf(c *class, args []*rtype, depth int) []property {
	env := map[string]*rtype{}
	for i, p := range c.params {
		if i < len(args) {
			env[p] = args[i]
		}
	}
	var out []property
	if c.kind == reader.KindClass && len(c.extends) == 1 && depth <= maxTypeDepth {
		super := a.typeOf(c, c.extends[0], env, 0)
		if super.class != nil {
			out = a.propertiesOf(super.class, super.args, depth+1)
		} else if super.external != "" {
			a.externalGap(super, "")
		}
	}
	if an, ok := c.anns.find("JsonNaming"); ok {
		a.unsupported(c.short, "A naming strategy changes the property names.", "", a.ref(c.file, an.node, c.short))
	}
	ignored := map[string]bool{}
	if an, ok := c.anns.find("JsonIgnoreProperties"); ok {
		if value, ok := an.arg("value"); ok {
			for _, n := range elements(value) {
				if s, _, ok := a.text(c, n, 0); ok {
					ignored[s] = true
				}
			}
		}
	}
	declared := map[string]bool{}
	add := func(p property, javaName string) {
		if an, ok := p.anns.find("JsonProperty"); ok {
			if value, ok := an.arg("value"); ok {
				if s, _, ok := a.text(c, value, 0); ok && s != "" {
					p.name = s
				}
			}
		}
		if !p.anns.has("JsonIgnore") && !ignored[javaName] && !ignored[p.name] {
			p.owner, p.env = c, env
			out = append(out, p)
		}
	}
	for _, f := range c.fields {
		declared[f.name] = true
		if f.static || f.isTransient {
			continue
		}
		anns := f.anns
		for _, m := range c.methods {
			if name, ok := getterName(m); ok && name == f.name {
				anns = append(append(annotations{}, anns...), m.anns...)
			}
		}
		add(property{name: f.name, ident: f.ident, typ: f.typ, anns: anns}, f.name)
	}
	for _, m := range c.methods {
		name, ok := getterName(m)
		public := c.kind == reader.KindInterface || strings.Contains(child(m.node, "modifiers").Text(), "public")
		if ok && !declared[name] && public && c.kind != reader.KindRecord {
			add(property{name: name, ident: m.node.Field("name"), typ: m.ret, anns: m.anns}, name)
		}
	}
	return out
}

func getterName(m *method) (string, bool) {
	if len(m.params) != 0 || m.ret.IsZero() || m.ret.Kind() == "void_type" ||
		strings.Contains(child(m.node, "modifiers").Text(), "static") {
		return "", false
	}
	name, ok := strings.CutPrefix(m.name, "get")
	if !ok && (m.ret.Text() == "boolean" || m.ret.Text() == "Boolean") {
		name, ok = strings.CutPrefix(m.name, "is")
	}
	if !ok || name == "" || name == "Class" || !unicode.IsUpper(rune(name[0])) {
		return "", false
	}
	return strings.ToLower(name[:1]) + name[1:], true
}

func (a *analysis) property(schema string, p property, operation string, depth int) {
	c := p.owner
	symbol := c.short + "." + p.name
	ref := a.span(c.file, p.typ, p.ident, symbol)
	t := a.typeOf(c, p.typ, p.env, 0)
	subject := schema + "." + p.name
	value := knowledge.Value{Name: p.name, Type: a.neutral(t), Schema: a.schemaOf(t)}
	if values, _ := a.enumOf(t); values != nil {
		value.Enum = values
	}
	primitive := strings.HasSuffix(p.typ.Kind(), "integral_type") || p.typ.Kind() == "floating_point_type" ||
		p.typ.Kind() == "boolean_type"
	required := p.anns.has("NotNull", "NotBlank", "NotEmpty")
	if an, ok := p.anns.find("JsonProperty"); ok {
		if n, ok := an.arg("required"); ok && n.Text() == "true" {
			required = true
		}
	}
	nullable := !required && !primitive
	value.Required, value.Nullable = &required, &nullable
	a.fact(knowledge.KindSchemaField, "", subject, value, sourceEvidence(ref))
	a.constraints(constrained{
		scope: c, anns: p.anns, subject: subject, symbol: symbol, decl: ref, typ: t, typeNode: p.typ,
	})
	a.schema(t, operation, depth+1)
}

// enumOf returns the values of an enum type and the lines that declare it.
func (a *analysis) enumOf(t *rtype) ([]string, knowledge.SourceRef) {
	if t.kind == knowledge.TypeArray {
		t = t.elem
	}
	if t.kind != typeEnum {
		return nil, knowledge.SourceRef{}
	}
	c := t.class
	for _, m := range c.methods {
		if m.anns.has("JsonValue") {
			a.unsupported(c.short, "The values of this enum are computed by a method.", "",
				a.ref(c.file, m.node, m.symbol()))
			return nil, knowledge.SourceRef{}
		}
	}
	var out []string
	for _, n := range c.node.Field("body").NamedChildren() {
		if n.Kind() != "enum_constant" {
			continue
		}
		name := n.Field("name").Text()
		if an, ok := annotationsOf(n).find("JsonProperty"); ok {
			if value, ok := an.arg("value"); ok {
				if s, _, ok := a.text(c, value, 0); ok {
					name = s
				}
			}
		}
		out = append(out, name)
	}
	return out, a.ref(c.file, c.node, c.short)
}
