package fastapi

import (
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// describeSchemas emits the facts of every model the facts refer to, and of
// the models those use.
func (a *analysis) describeSchemas() {
	done := map[string]bool{}
	for {
		var next []string
		for _, f := range a.facts {
			name := referenced(f.Value)
			if s, ok := a.code.schemas[name]; ok && !done[name] {
				next = append(next, name)
				if f.Kind == knowledge.KindParameter {
					s.response = false
				}
			}
		}
		if len(next) == 0 {
			return
		}
		slices.Sort(next)
		s := a.code.schemas[next[0]]
		done[s.name] = true
		a.schema = s.name
		a.describe(s)
		a.schema = ""
	}
}

// referenced returns the schema a value names, also inside arrays and maps.
func referenced(v knowledge.Value) string {
	if v.Schema != "" {
		return v.Schema
	}
	t, err := knowledge.ParseType(v.Type)
	if err != nil {
		return ""
	}
	for t.Elem != nil {
		t = *t.Elem
	}
	return t.Ref
}

func (a *analysis) describe(s *schema) {
	c := a.code
	c.byName = s.byName
	defer func() { c.byName = false }()
	shape := c.shapeOf(s.class, s.bound, s.response, 0)
	for _, name := range shape.external {
		a.gap(knowledge.GapExternalType, name, s.class.file, s.class.node.Field("superclasses"),
			"Fields inherited from this library class are not known.")
	}
	if !shape.generator.IsZero() {
		a.gap(knowledge.GapUnsupportedSyntax, shape.generated.name, shape.generated.file, shape.generator,
			"Field aliases are built by a function that cannot be read.")
	}
	for _, f := range shape.fields {
		// A model used by a field travels the same way as its owner.
		for _, m := range c.schemas {
			if !s.response && m.class == f.t.plain {
				m.response = false
			}
		}
		subject := s.name + "." + f.name
		at := a.ix.Ref(f.class.file, f.node, f.class.name)
		required, nullable := f.required, f.t.nullable
		value := knowledge.Value{Name: f.name, Required: &required, Nullable: &nullable}
		valueType(f.t.typ, &value)
		if f.t.external != "" {
			value.Schema, value.Type = externalType(f.t)
			a.gap(knowledge.GapExternalType, f.t.external, f.class.file, f.at,
				"This type comes from a library; its fields are not known.")
		}
		if f.uncertain {
			a.propose(knowledge.KindSchemaField, "", subject, value)
		} else {
			a.fact(knowledge.KindSchemaField, "", subject, value, sources(at)...)
		}
		a.uncertain = f.uncertain
		a.constraints("", subject, f.class.file, f.class.name, f.at, f.t.rules)
		a.uncertain = false
	}
	a.validatorFacts(s, shape)
}

// externalType names a library type in a value.
func externalType(t typeInfo) (schema, typ string) {
	if t.typ == "unknown" {
		return t.external, ""
	}
	return "", "array<ref:" + t.external + ">"
}

// constraints emits the rules of one field or parameter. at is its annotation.
func (a *analysis) constraints(operation, subject, file, symbol string, at nodeT, rules []rule) {
	for _, r := range rules {
		var refs []knowledge.SourceRef
		if len(r.at) == 0 || r.derived && r.name == "enum" {
			refs = append(refs, a.ix.Ref(file, at, symbol))
		}
		for _, s := range r.at {
			refs = append(refs, a.ix.Ref(s.file, s.node, symbol))
		}
		if !r.derived {
			refs = refs[:1]
		}
		if value := (knowledge.Value{Rule: r.name, Args: r.args, Enum: r.enum}); a.uncertain {
			a.propose(knowledge.KindConstraint, operation, subject, value)
		} else {
			a.fact(knowledge.KindConstraint, operation, subject, value, sources(refs...)...)
		}
		if r.custom {
			a.gap(knowledge.GapUnsupportedSyntax, r.name, r.at[0].file, r.at[0].node,
				"This validator is code; only its name is known.")
		}
	}
}

func (a *analysis) validatorFacts(s *schema, sh shape) {
	for _, v := range sh.validators {
		var subjects []string
		unsure := map[string]bool{}
		for _, f := range sh.fields {
			if slices.Contains(v.fields, f.declared) || slices.Contains(v.fields, "*") {
				subjects = append(subjects, s.name+"."+f.name)
				unsure[s.name+"."+f.name] = f.uncertain
			}
		}
		if len(v.fields) == 0 {
			subjects = []string{s.name}
		}
		symbol := v.class.name + "." + v.method
		ref := a.ix.Ref(v.class.file, v.node, symbol)
		for _, subject := range subjects {
			if value := (knowledge.Value{Rule: v.method}); unsure[subject] {
				a.propose(knowledge.KindConstraint, "", subject, value)
			} else {
				a.fact(knowledge.KindConstraint, "", subject, value, sources(ref)...)
			}
		}
		a.gap(knowledge.GapUnsupportedSyntax, symbol, v.class.file, v.node,
			"This validator is code; only its name is known.")
	}
}
