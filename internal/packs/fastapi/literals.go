package fastapi

import (
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// literal reads "Literal[...]".
func (c *code) literal(s *scope, e expr) typeInfo {
	out := scalar("string")
	var values []string
	for _, a := range e.args {
		switch a.kind {
		case exprString:
			values = append(values, a.text)
		case exprNumber:
			out = scalar("integer")
			values = append(values, a.text)
		case exprBool:
			return scalar("boolean")
		case exprNone:
			out.nullable = true
		case exprName:
			class, member, _ := strings.Cut(a.text, ".")
			if d, ok := c.denote(s, class); ok && d.kind == defClass {
				if m, ok := c.member(d, member, 0); ok && m.kind == defVariable {
					values = append(values, m.value().text)
				}
			}
		}
	}
	out.display = "Literal"
	out.rules = []rule{{name: "enum", enum: values, at: []site{{s.file, e.node}}}}
	return out
}

// enum returns the values of a project enum and their neutral type.
func (c *code) enum(d *def) (values []string, typ string, ok bool) {
	base, ok := c.extends(d, []string{"enum"}, "Enum", "IntEnum", "StrEnum", "Flag", "IntFlag")
	if !ok {
		return nil, "", false
	}
	typ = "string"
	if base == "IntEnum" || base == "Flag" || base == "IntFlag" {
		typ = "integer"
	}
	for _, n := range namedChildren(d.node.Field("body")) {
		if n.Kind() == "expression_statement" && len(namedChildren(n)) == 1 {
			n = namedChildren(n)[0]
		}
		left := n.Field("left")
		if n.Kind() != "assignment" || left.Kind() != "identifier" || strings.HasPrefix(left.Text(), "_") {
			continue
		}
		value := convert(n.Field("right"))
		switch value.kind {
		case exprString:
			values = append(values, value.text)
		case exprNumber:
			typ = "integer"
			values = append(values, value.text)
		case exprCall: // auto()
			values = append(values, strings.ToLower(left.Text()))
		}
	}
	return values, typ, true
}

// valueType puts a neutral type into a value. A reference also names its
// schema, as every pack does.
func valueType(typ string, v *knowledge.Value) {
	v.Type = typ
	if name, ok := strings.CutPrefix(typ, knowledge.TypeRef+":"); ok {
		v.Schema = name
	}
}
