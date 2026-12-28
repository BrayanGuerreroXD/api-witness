package express

import (
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// schema is what a zod or joi expression describes.
type schema struct {
	joi                bool
	typ                string // a neutral scalar, "object", "array" or "map"
	name               string
	fields             []field
	elem               *schema
	optional, nullable bool
	enum               []string
	constraints        []constraint
}

// field is one property of an object schema.
type field struct {
	name   string
	schema *schema
	at     knowledge.SourceRef
	from   knowledge.SourceRef // the line that derives it from another schema
}

type constraint struct {
	rule string
	args map[string]string
	enum []string
	from knowledge.SourceRef // the schema the constraint is taken from
}

func (c constraint) value() knowledge.Value {
	return knowledge.Value{Rule: c.rule, Args: c.args, Enum: c.enum}
}

func (s *schema) clone() *schema {
	out := *s
	out.fields = slices.Clone(s.fields)
	out.constraints = slices.Clone(s.constraints)
	return &out
}

// neutral returns the type of a value the schema accepts.
func (s *schema) neutral() string {
	switch {
	case s.typ == "object" && s.name != "":
		return knowledge.TypeRef + ":" + s.name
	case s.typ == "array" || s.typ == "map":
		elem := "unknown"
		if s.elem != nil {
			elem = s.elem.neutral()
		}
		return s.typ + "<" + elem + ">"
	case s.typ == "":
		return "unknown"
	}
	return s.typ
}

// ref returns the name of the object schema a value holds.
func (s *schema) ref() string {
	if s.elem != nil {
		return s.elem.ref()
	}
	if s.typ == "object" {
		return s.name
	}
	return ""
}

// named gives every object without a name one derived from where it is held.
func (s *schema) named(name string) *schema {
	out := s.clone()
	if out.typ == "object" && out.name == "" && len(out.fields) > 0 {
		out.name = name
	}
	if out.elem != nil {
		out.elem = out.elem.named(name)
	}
	if out.name != "" {
		name = out.name
	}
	for i, f := range out.fields {
		out.fields[i].schema = f.schema.named(name + "." + f.name)
	}
	return out
}

// schemaOf reads the schema a value stands for, named after its variable.
func (a *analysis) schemaOf(v value, depth int) *schema {
	if v.kind != vSchema || depth > maxDepth {
		return &schema{}
	}
	s := a.parseSchema(v.file, v.node, v.env, depth+1)
	if p := v.node.Parent(); p.Kind() == "variable_declarator" && p.Field("name").Kind() == "identifier" {
		s = s.clone()
		s.name = p.Field("name").Text()
	}
	return s
}

func (a *analysis) parseSchema(f *file, n node, e env, depth int) *schema {
	if depth > maxDepth {
		return &schema{}
	}
	if n.Kind() != "call_expression" {
		v := a.eval(f, n, e, 0)
		if v.kind != vSchema || v.node.Range() == n.Range() && v.file == f {
			return &schema{}
		}
		s := a.schemaOf(v, depth+1).clone()
		// The constraints now also rest on the declaration that is referred to.
		from := a.line(v.file, v.node, s.name)
		for i := range s.constraints {
			s.constraints[i].from = from
		}
		return s
	}
	fn, args := n.Field("function"), arguments(n)
	if fn.Kind() == "member_expression" {
		object := a.eval(f, fn.Field("object"), e, 0)
		property := fn.Field("property").Text()
		switch object.kind {
		case vSchema:
			return a.method(f, a.parseSchema(f, fn.Field("object"), e, depth+1), property, args, e, depth)
		case vLib:
			return a.construct(f, n, object.text+"."+property, args, e, depth)
		}
		return &schema{}
	}
	switch callee := a.eval(f, fn, e, 0); callee.kind {
	case vLib:
		return a.construct(f, n, callee.text, args, e, depth)
	case vFunc:
		return a.schemaOf(a.apply(f, callee, args, e, 0), depth+1)
	}
	return &schema{}
}

var scalars = map[string]string{
	"string": "string", "number": "number", "bigint": "integer", "int": "integer", "int32": "integer",
	"boolean": "boolean", "bool": "boolean", "date": "date", "datetime": "datetime", "uuid": "uuid", "guid": "uuid",
	"email": "string", "url": "string", "object": "object", "strictObject": "object", "looseObject": "object",
	"array": "array", "record": "map", "map": "map", "enum": "string", "nativeEnum": "string",
}

func (a *analysis) construct(f *file, n node, name string, args []node, e env, depth int) *schema {
	kind := name[strings.LastIndex(name, ".")+1:]
	s := &schema{joi: strings.Contains(strings.ToLower(name), "joi"), typ: scalars[kind]}
	if strings.Contains(name, ".iso.") && kind == "date" {
		s.typ = "date"
	} else if kind == "date" && !s.joi {
		s.typ = "datetime"
	}
	switch kind {
	case "email", "url":
		s.constraints = []constraint{{rule: kind}}
	case "object", "strictObject", "looseObject":
		if len(args) > 0 {
			s.fields = a.fields(f, args[0], e, depth)
		}
	case "array":
		if len(args) > 0 {
			s.elem = a.parseSchema(f, args[0], e, depth+1)
		}
	case "record", "map":
		if len(args) > 0 {
			s.elem = a.parseSchema(f, args[len(args)-1], e, depth+1)
		}
	case "enum", "nativeEnum":
		if len(args) > 0 {
			a.enumeration(s, f, args, e)
		}
	case "literal":
		if len(args) == 1 && args[0].Kind() == "string" {
			s.typ = "string"
			a.enumeration(s, f, args, e)
		}
	case "optional", "nullable":
		if len(args) == 1 {
			return a.method(f, a.parseSchema(f, args[0], e, depth+1), kind, nil, e, depth)
		}
	}
	return s
}

// enumeration reads literal values, from a list, an object or an enum.
func (a *analysis) enumeration(s *schema, f *file, args []node, e env) {
	var values []string
	if len(args) == 1 && args[0].Kind() != "string" {
		v := a.eval(f, args[0], e, 0)
		switch v.kind {
		case vArray:
			for _, item := range a.elements(v, 0) {
				if item.kind != vString {
					return
				}
				values = append(values, item.text)
			}
		case vObject:
			for _, p := range v.node.NamedChildren() {
				if p.Kind() != "pair" || p.Field("value").Kind() != "string" {
					return
				}
				values = append(values, literal(p.Field("value")))
			}
		default:
			enum, ok := a.idx.Resolve(f.path, args[0].Text())
			if !ok {
				return
			}
			for _, m := range enum.Node.Field("body").NamedChildren() {
				if value := m.Field("value"); value.Kind() == "string" {
					values = append(values, literal(value))
				}
			}
		}
	} else {
		for _, arg := range args {
			v := a.eval(f, arg, e, 0)
			switch {
			case v.kind == vString || v.kind == vNumber:
				values = append(values, v.text)
			case arg.Kind() != "object":
				return
			}
		}
	}
	if len(values) == 0 {
		return
	}
	s.enum = values
	s.constraints = append(s.constraints, constraint{rule: "enum", enum: values})
}

func (a *analysis) fields(f *file, n node, e env, depth int) []field {
	if n.Kind() != "object" {
		v := a.eval(f, n, e, 0)
		if v.kind != vObject {
			return nil
		}
		return a.fields(v.file, v.node, v.env, depth+1)
	}
	var out []field
	for _, c := range n.NamedChildren() {
		var name string
		var value node
		switch c.Kind() {
		case "pair":
			name, value = strings.Trim(c.Field("key").Text(), "\"'"), c.Field("value")
		case "shorthand_property_identifier":
			name, value = c.Text(), c
		case "spread_element":
			for _, p := range c.NamedChildren() {
				if p.Kind() == "member_expression" && p.Field("property").Text() == "shape" {
					from := a.line(f, c, "")
					for _, inherited := range a.parseSchema(f, p.Field("object"), e, depth+1).fields {
						inherited.from = from
						out = append(out, inherited)
					}
				}
			}
			continue
		default:
			continue
		}
		s := a.parseSchema(f, value, e, depth+1)
		s = s.clone()
		if s.joi && !s.optional {
			s.optional = !strings.Contains(value.Text(), ".required(")
		}
		out = append(out, field{name: name, schema: s, at: a.ref(f, c, name)})
	}
	return out
}
