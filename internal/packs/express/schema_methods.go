package express

import (
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// method applies one method of a chain to a schema.
func (a *analysis) method(f *file, base *schema, name string, args []node, e env, depth int) *schema {
	s := base.clone()
	argument := func() (string, bool) {
		if len(args) == 0 {
			return "", false
		}
		v := a.eval(f, args[0], e, 0)
		return v.text, v.kind == vNumber
	}
	bound := func(limit string) {
		n, ok := argument()
		if !ok {
			return
		}
		switch s.typ {
		case "object":
		case "string":
			s.constraints = append(s.constraints, constraint{rule: limit + "_length", args: map[string]string{"value": n}})
		case "array":
			s.constraints = append(s.constraints, constraint{rule: "size", args: map[string]string{limit: n}})
		default:
			s.constraints = append(s.constraints, constraint{rule: limit, args: map[string]string{"value": n}})
		}
	}
	switch name {
	case "optional":
		s.optional = true
	case "nullable":
		s.nullable = true
	case "nullish":
		s.nullable, s.optional = true, true
	case "default", "catch":
		s.optional = true
	case "required":
		s.optional = false
		for i := range s.fields {
			s.fields[i].schema = s.fields[i].schema.clone()
			s.fields[i].schema.optional = false
		}
	case "allow":
		s.nullable = s.nullable || slices.ContainsFunc(args, func(n node) bool { return n.Kind() == "null" })
	case "min", "gte":
		bound("min")
	case "max", "lte":
		bound("max")
	case "length":
		bound("min")
		bound("max")
	case "nonempty":
		s.constraints = append(s.constraints, constraint{rule: "not_empty"})
	case "positive":
		s.constraints = append(s.constraints, constraint{rule: "positive"})
	case "nonnegative":
		s.constraints = append(s.constraints, constraint{rule: "positive_or_zero"})
	case "int", "integer":
		s.typ = "integer"
	case "email":
		s.constraints = append(s.constraints, constraint{rule: "email"})
	case "url", "uri":
		s.constraints = append(s.constraints, constraint{rule: "url"})
	case "uuid", "guid":
		s.typ = "uuid"
	case "datetime", "isoDate":
		s.typ = "datetime"
	case "regex", "pattern":
		if len(args) > 0 && args[0].Kind() == "regex" {
			s.constraints = append(s.constraints,
				constraint{rule: "pattern", args: map[string]string{"regexp": args[0].Field("pattern").Text()}})
		}
	case "valid":
		a.enumeration(s, f, args, e)
	case "array":
		return &schema{joi: s.joi, typ: "array", elem: s}
	case "items":
		if len(args) > 0 {
			s.elem = a.parseSchema(f, args[0], e, depth+1)
		}
	case "or", "and":
		return &schema{joi: s.joi, typ: "unknown", optional: s.optional}
	case "refine", "superRefine", "custom":
		a.unsupported(name, "A custom validator is not read.", "", a.line(f, args0(args), ""))
	case "keys", "extend", "safeExtend", "merge", "append", "pick", "omit", "partial":
		a.derive(f, s, name, args, e, depth)
	}
	return s
}

func args0(args []node) node {
	if len(args) > 0 {
		return args[0]
	}
	return node{}
}

// derive changes the fields of an object schema.
func (a *analysis) derive(f *file, s *schema, name string, args []node, e env, depth int) {
	var from knowledge.SourceRef
	if len(args) > 0 {
		from = a.line(f, args[0], "")
	}
	s.name = ""
	selected := func() map[string]bool {
		out := map[string]bool{}
		each(args0(args), func(n node) bool {
			if n.Kind() == "pair" {
				out[n.Field("key").Text()] = true
			}
			return true
		})
		return out
	}
	switch name {
	case "keys", "extend", "safeExtend", "merge", "append":
		if len(args) == 0 {
			return
		}
		var added []field
		if args[0].Kind() == "object" {
			added = a.fields(f, args[0], e, depth+1)
		} else {
			added = a.parseSchema(f, args[0], e, depth+1).fields
		}
		for _, field := range added {
			s.fields = append(slices.DeleteFunc(s.fields, sameName(field.name)), field)
		}
	case "pick", "omit":
		names := selected()
		kept := s.fields[:0]
		for _, field := range s.fields {
			if names[field.name] == (name == "pick") {
				field.from = from
				kept = append(kept, field)
			}
		}
		s.fields = kept
	case "partial":
		names := selected()
		for i := range s.fields {
			if len(names) == 0 || names[s.fields[i].name] {
				s.fields[i].schema = s.fields[i].schema.clone()
				s.fields[i].schema.optional = true
			}
		}
	}
}

func sameName(name string) func(field) bool {
	return func(f field) bool { return f.name == name }
}

// emitSchema records the fields and constraints of an object schema and of
// those it holds.
func (a *analysis) emitSchema(s *schema, depth int) {
	if depth > maxDepth {
		return
	}
	if s.elem != nil {
		a.emitSchema(s.elem, depth+1)
		return
	}
	if s.name == "" || a.seen["schema "+s.name] {
		return
	}
	a.seen["schema "+s.name] = true
	for _, f := range s.fields {
		t := f.schema
		subject := s.name + "." + f.name
		required, nullable := !t.optional, t.nullable
		value := knowledge.Value{Name: f.name, Type: t.neutral(), Schema: t.ref(), Enum: t.enum, Required: &required, Nullable: &nullable}
		a.fact(knowledge.KindSchemaField, "", subject, value, chain(f.at, f.from))
		for _, c := range t.constraints {
			a.fact(knowledge.KindConstraint, "", subject, c.value(), chain(f.at, c.from, f.from))
		}
		a.emitSchema(t, depth+1)
	}
}
