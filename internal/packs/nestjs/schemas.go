package nestjs

import (
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// prop is one property of a class or interface.
type prop struct {
	name     string
	owner    *class
	node     syntax.Node
	ident    syntax.Node
	decs     decorators
	env      map[string]*rtype
	links    []knowledge.SourceRef // the mapped types it is reached through
	optional bool                  // "?" or made so by PartialType
	partial  bool
}

var mappedPackages = []string{"@nestjs/mapped-types", "@nestjs/swagger", "@nestjs/graphql"}

// propsOf lists the properties of a type, inherited ones first. Each list is
// read once.
func (a *analysis) propsOf(c *class, args []*rtype, operation string, depth int) []prop {
	key := classKey(c.file, c.node)
	for _, arg := range args {
		key += "," + a.typeName(arg)
	}
	if out, ok := a.propMemo[key]; ok {
		return slices.Clone(out)
	}
	if len(a.propMemo) >= maxSchemas {
		a.limited("schemas", "Types are read up to a limit; the fields of the rest are not listed.", operation,
			a.ref(c.file, c.node.Field("name"), c.name))
		return nil
	}
	a.propMemo[key] = nil // a type that inherits itself has nothing more
	out := a.readProps(c, args, operation, depth)
	a.propMemo[key] = out
	return slices.Clone(out)
}

func (a *analysis) readProps(c *class, args []*rtype, operation string, depth int) []prop {
	if depth > maxDepth {
		a.gap(knowledge.GapLimitReached, c.name, "Types are inherited deeper than the limit.", operation,
			a.ref(c.file, c.node.Field("name"), c.name))
		return nil
	}
	env := map[string]*rtype{}
	for i, p := range childrenOfKind(c.node.Field("type_parameters"), "type_parameter") {
		if i < len(args) {
			env[p.Field("name").Text()] = args[i]
		}
	}
	var out []prop
	heritage := childOf(childOf(c.node, "class_heritage"), "extends_clause")
	if v := heritage.Field("value"); !v.IsZero() {
		var bound []*rtype
		for _, n := range heritage.Field("type_arguments").NamedChildren() {
			bound = append(bound, a.typeOf(c.file, n, env, 0))
		}
		out = a.base(c, v, bound, operation, depth)
	}
	named := map[string]bool{}
	for _, n := range childOf(c.node, "extends_type_clause").NamedChildren() {
		if t := a.typeOf(c.file, n, env, 0); t.class != nil {
			// A property reached through several parents is one property.
			for _, p := range a.propsOf(t.class, t.args, operation, depth+1) {
				if !named[p.name] {
					named[p.name] = true
					out = append(out, p)
				}
			}
		}
	}
	own := func(p prop) {
		p.owner, p.env = c, env
		out = slices.DeleteFunc(out, func(x prop) bool { return x.name == p.name })
		out = append(out, p)
	}
	if c.iface {
		for _, n := range c.node.Field("body").NamedChildren() {
			if n.Kind() == "property_signature" {
				name := n.Field("name")
				own(prop{name: unquote(name.Text()), node: n, ident: name, optional: hasToken(n, "?")})
			}
		}
		return out
	}
	for _, m := range a.members(c, "public_field_definition", "method_definition") {
		if m.node.Kind() == "method_definition" {
			if m.name == "constructor" {
				a.parameterProps(c, m, own)
			}
			continue
		}
		if hidden(m.node) || hasToken(m.node, "static") {
			continue
		}
		own(prop{name: m.name, node: m.node, ident: m.node.Field("name"), decs: m.decorators, optional: hasToken(m.node, "?")})
	}
	return out
}

func hidden(n syntax.Node) bool {
	text := childOf(n, "accessibility_modifier").Text()
	return text == "private" || text == "protected" || n.Field("name").Kind() == "private_property_identifier"
}

// parameterProps reads the fields a constructor declares in its parameters.
func (a *analysis) parameterProps(c *class, constructor member, add func(prop)) {
	for _, p := range constructor.node.Field("parameters").NamedChildren() {
		if childOf(p, "accessibility_modifier").IsZero() && !hasToken(p, "readonly") || hidden(p) {
			continue
		}
		name := p.Field("pattern")
		var decs decorators
		for _, d := range childrenOfKind(p, "decorator") {
			decs = append(decs, a.decorator(c.file, d))
		}
		add(prop{name: name.Text(), node: p, ident: name, decs: decs, optional: p.Kind() == "optional_parameter"})
	}
}

// base reads the properties that "extends" brings.
func (a *analysis) base(c *class, v syntax.Node, args []*rtype, operation string, depth int) []prop {
	link := a.ref(c.file, v, c.name)
	if v.Kind() != "call_expression" {
		if parent := a.resolve(c.file, v.Text()); parent != nil {
			return a.propsOf(parent, args, operation, depth+1)
		}
		a.gap(knowledge.GapExternalType, v.Text(), "Fields inherited from a library type are not read.", operation, link)
		return nil
	}
	out := a.mapped(c, v, operation, depth)
	for i := range out {
		out[i].links = append(slices.Clone(out[i].links), link)
	}
	return out
}

// mapped reads PartialType, PickType and OmitType.
func (a *analysis) mapped(c *class, n syntax.Node, operation string, depth int) []prop {
	n = unwrap(n)
	if n.Kind() != "call_expression" {
		if target := a.resolve(c.file, n.Text()); target != nil {
			return a.propsOf(target, nil, operation, depth+1)
		}
		a.gap(knowledge.GapExternalType, n.Text(), "A mapped type of a library type is not read.", operation,
			a.ref(c.file, n, c.name))
		return nil
	}
	module, name := a.origin(c.file, n.Field("function").Text())
	args := arguments(n)
	unread := func(message string) []prop {
		a.gap(knowledge.GapExternalType, name, message, operation, a.ref(c.file, n, c.name))
		return nil
	}
	if !slices.Contains(mappedPackages, module) || len(args) == 0 || depth > maxDepth ||
		name != "PartialType" && name != "PickType" && name != "OmitType" {
		return unread("The fields that " + name + " builds are not read.")
	}
	out := a.mapped(c, args[0], operation, depth+1)
	if name == "PartialType" {
		for i := range out {
			out[i].optional, out[i].partial = true, true
		}
		return out
	}
	if len(args) < 2 {
		return unread("The keys of " + name + " cannot be read.")
	}
	list, file := unwrap(args[1]), c.file
	if list.Kind() == "identifier" {
		if at, v, ok := a.constant(file, list.Text()); ok {
			list, file = unwrap(v), at
		}
	}
	if list.Kind() != "array" {
		return unread("The keys of " + name + " cannot be read.")
	}
	var keys []string
	for _, k := range list.NamedChildren() {
		v := a.text(file, k, nil, 0)
		if !v.known {
			return unread("A key of " + name + " cannot be read.")
		}
		keys = append(keys, v.text)
	}
	return slices.DeleteFunc(out, func(p prop) bool { return slices.Contains(keys, p.name) != (name == "PickType") })
}

// propType is the type of a property and whether it accepts null.
func (a *analysis) propType(p prop) *rtype {
	file := p.owner.file
	typeNode := annotation(p.node.Field("type"))
	t := a.typeOf(file, typeNode, p.env, 0)
	if typeNode.IsZero() {
		switch p.node.Field("value").Kind() {
		case "string", "template_string":
			t = scalar("string")
		case "number":
			t = scalar("number")
		case "true", "false":
			t = scalar("boolean")
		}
	}
	vague := func(x *rtype) bool { return x.external == "" && (x.kind == typeUnknown || x.kind == "object") }
	if vague(t) || t.kind == knowledge.TypeArray && vague(t.elem) {
		if hinted, ok := a.hinted(p); ok {
			if t.kind == knowledge.TypeArray && hinted.kind != knowledge.TypeArray {
				hinted = &rtype{kind: knowledge.TypeArray, elem: hinted}
			}
			t = hinted
		}
	}
	if _, isInt := validator(p.decs, "IsInt"); isInt && t.kind == "number" {
		t = scalar("integer")
	}
	return t
}

// hinted reads the type that @Type or @ApiProperty names.
func (a *analysis) hinted(p prop) (*rtype, bool) {
	var n syntax.Node
	for _, d := range p.decs {
		switch {
		case d.module == "class-transformer" && d.name == "Type":
			n = d.arg(0).Field("body")
		case d.module == "@nestjs/swagger" && n.IsZero():
			if v, _ := property(d.arg(0), "type"); v.Kind() == "arrow_function" {
				n = v.Field("body")
			} else {
				n = v
			}
		}
	}
	array := n.Kind() == "array" && len(n.NamedChildren()) == 1
	if array {
		n = n.NamedChildren()[0]
	}
	if n.Kind() != "identifier" {
		return nil, false
	}
	var t *rtype
	switch n.Text() {
	case "String":
		t = scalar("string")
	case "Number":
		t = scalar("number")
	case "Boolean":
		t = scalar("boolean")
	default:
		t = a.typeOf(p.owner.file, n, nil, 0)
	}
	if array {
		t = &rtype{kind: knowledge.TypeArray, elem: t}
	}
	return t, t.kind != typeUnknown
}

// schema emits the fields and constraints of a type and of those it holds.
func (a *analysis) schema(t *rtype, operation string, at knowledge.SourceRef, depth int) {
	switch {
	case t.elem != nil:
		a.schema(t.elem, operation, at, depth)
		return
	case t.class == nil:
		if t.external != "" {
			a.externalType(t, operation, at)
		}
		return
	}
	for _, arg := range t.args {
		a.schema(arg, operation, at, depth+1)
	}
	name := a.typeName(t)
	if a.seen["schema "+name] {
		return
	}
	if depth > maxDepth {
		a.gap(knowledge.GapLimitReached, t.class.name, "Nested types go deeper than the limit.", operation,
			a.ref(t.class.file, t.class.node.Field("name"), t.class.name))
		return
	}
	a.seen["schema "+name] = true
	if a.schemas++; a.schemas > maxSchemas {
		a.limited("schemas", "Types are read up to a limit; the fields of the rest are not listed.", operation, at)
		return
	}
	for _, p := range a.propsOf(t.class, t.args, operation, 0) {
		a.field(name, p, operation, depth)
	}
}

func (a *analysis) externalType(t *rtype, operation string, at knowledge.SourceRef) {
	symbol, message := t.external, "The type "+t.external+" is not declared in the project."
	if t.from != "" {
		symbol, message = t.from, "Types imported from "+t.from+" are not declared in the sources that are read."
	}
	a.gap(knowledge.GapExternalType, symbol, message, operation, at)
}

// declRef cites the lines of a property without its decorators.
func (a *analysis) declRef(p prop) knowledge.SourceRef {
	return a.lines(p.owner.file, p.ident.Range().StartLine, p.node.Range().EndLine, p.owner.name+"."+p.name)
}

func (a *analysis) field(schema string, p prop, operation string, depth int) {
	if _, excluded := find(p.decs, "class-transformer", "Exclude"); excluded && a.serialized() {
		return
	}
	t := a.propType(p)
	_, optional := validator(p.decs, "IsOptional")
	required := !p.optional && !optional && p.node.Field("value").IsZero()
	nullable := t.nullable || optional || p.partial
	ref := a.declRef(p)
	subject := schema + "." + p.name
	value := knowledge.Value{Name: p.name, Type: a.neutral(t), Schema: a.schemaOf(t), Enum: enumOf(t),
		Required: &required, Nullable: &nullable}
	a.fact(knowledge.KindSchemaField, "", subject, value, chain(append([]knowledge.SourceRef{ref}, p.links...)...)...)
	a.constraints(constrained{
		file: p.owner.file, decs: p.decs, subject: subject, symbol: p.owner.name + "." + p.name,
		decl: ref, typ: t, links: p.links,
	})
	a.schema(t, operation, ref, depth+1)
}
