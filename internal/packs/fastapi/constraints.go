package fastapi

import (
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// site is one place of the source.
type site struct {
	file string
	node syntax.Node
}

// rule is one constraint and where it is written. A rule with no site is
// implied by the type and is stated by the annotation that uses it. Derived
// rules are stated by their site and the annotation together.
type rule struct {
	name    string
	args    map[string]string
	enum    []string
	at      []site
	derived bool
	custom  bool // a validator of the project, recorded by name only
}

// keywordRules maps the keywords of Field, the parameter markers, constr and
// StringConstraints to constraint names.
var keywordRules = map[string]string{
	"min_length": "min_length", "max_length": "max_length", "pattern": "pattern", "regex": "pattern",
	"ge": "min", "le": "max", "gt": "greater_than", "lt": "less_than", "multiple_of": "multiple_of",
	"min_items": "min_length", "max_items": "max_length", "max_digits": "max_digits",
	"decimal_places": "decimal_places",
}

// keywordConstraints reads the constraints among the keywords of a call.
func (c *code) keywordConstraints(s *scope, call expr) []rule {
	var out []rule
	for _, k := range call.kw {
		name, ok := keywordRules[k.name]
		if !ok || k.value.kind == exprNone {
			continue
		}
		at := []site{{s.file, k.node}}
		value, derived := k.value, false
		if value.kind == exprName {
			if v, in, found := c.constant(s, value.text); found {
				value, derived = v, true
				at = append(at, site{in.file, v.node})
			}
		}
		text := value.text
		if value.kind != exprString && value.kind != exprNumber {
			text = k.value.node.Text()
		}
		r := rule{name: name, args: map[string]string{"value": text}, at: at, derived: derived}
		switch {
		case name == "pattern":
			r.args = map[string]string{"regexp": text}
		case text == "0" && name == "greater_than":
			r.name, r.args = "positive", nil
		case text == "0" && name == "less_than":
			r.name, r.args = "negative", nil
		}
		out = append(out, r)
	}
	return out
}

// annotatedTypes maps the classes of the annotated_types package.
var annotatedTypes = map[string]string{"Gt": "gt", "Ge": "ge", "Lt": "lt", "Le": "le",
	"MinLen": "min_length", "MaxLen": "max_length", "MultipleOf": "multiple_of"}

var validatorWrappers = []string{"AfterValidator", "BeforeValidator", "PlainValidator", "WrapValidator"}

// metadataRules reads one Annotated argument that only constrains the value.
// It reports false for anything else.
func (c *code) metadataRules(s *scope, m expr) ([]rule, bool) {
	if m.kind != exprCall || m.base.kind != exprName {
		return nil, false
	}
	d, ok := c.denote(s, m.base.text)
	if !ok || d.kind != defLibrary {
		return nil, false
	}
	name := last(d.name)
	if keyword_, ok := annotatedTypes[name]; ok && len(m.args) == 1 {
		m.kw = []keyword{{name: keyword_, value: m.args[0], node: m.node}}
		return c.keywordConstraints(s, m), true
	}
	if (name == "Field" || name == "StringConstraints") && libraryName(d, "pydantic") != "" {
		return c.keywordConstraints(s, m), true
	}
	if slices.Contains(validatorWrappers, name) && len(m.args) > 0 {
		return []rule{{name: last(m.args[0].text), at: []site{{s.file, m.node}}, custom: true}}, true
	}
	return nil, false
}

// constrained reads "constr(...)", "conint(...)" and their relatives.
func (c *code) constrained(s *scope, call expr, bound bindings, depth int) typeInfo {
	if call.base.kind != exprName {
		return scalar("unknown")
	}
	var t typeInfo
	switch last(call.base.text) {
	case "constr":
		t = scalar("string")
	case "conint":
		t = scalar("integer")
	case "confloat", "condecimal":
		t = scalar("number")
	case "conlist", "conset":
		elem := scalar("unknown")
		if v, ok := call.argAt(0, "item_type"); ok {
			elem = c.typeOf(s, v, bound, depth+1)
		}
		t = arrayOf(elem)
	default:
		return scalar("unknown")
	}
	t.rules = c.keywordConstraints(s, call)
	return t
}
