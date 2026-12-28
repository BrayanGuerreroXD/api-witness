package fastapi

import (
	"slices"
	"strings"
)

// schema is one model to describe, with its type arguments.
type schema struct {
	name     string
	class    *def
	bound    bindings
	response bool // only sent, never received
	byName   bool // sent with the names of the source, not the aliases
}

var modelBases = []string{"BaseModel", "SQLModel", "BaseSettings", "TypedDict", "NamedTuple", "RootModel", "GenericModel"}

var plainBases = []string{"object", "Exception", "ValueError", "RuntimeError", "KeyError", "ABC", "Protocol",
	"Generic", "Enum", "IntEnum", "StrEnum", "Flag", "IntFlag"}

// isModel reports whether a class describes data: a Pydantic or SQLModel
// model, a dataclass, a typed dictionary, or an annotated class built on a
// library base that cannot be read.
func (c *code) isModel(d *def) bool {
	unknownBase := false
	for _, b := range c.lineage(d) {
		if b.kind == defClass {
			if c.isDataclass(b) {
				return true
			}
			continue
		}
		name := last(b.name)
		if slices.Contains(modelBases, name) {
			return true
		}
		unknownBase = unknownBase || !slices.Contains(plainBases, name) && !securitySchemes.has(name)
	}
	return unknownBase && slices.ContainsFunc(namedChildren(d.node.Field("body")), func(n nodeT) bool {
		x := namedChildren(n)
		if n.Kind() == "expression_statement" && len(x) == 1 {
			n = x[0]
		}
		return n.Kind() == "assignment" && !n.Field("type").IsZero()
	})
}

func (c *code) isDataclass(d *def) bool {
	for _, n := range namedChildren(d.node.Parent()) {
		if n.Kind() == "decorator" && strings.Contains(n.Text(), "dataclass") {
			return true
		}
	}
	return false
}

// typeVars lists the type parameters of a generic class.
func typeVars(d *def) []string {
	var out []string
	for _, n := range namedChildren(d.node.Field("superclasses")) {
		e := convert(n)
		if e.kind == exprSubscript && e.base.kind == exprName && last(e.base.text) == "Generic" {
			for _, a := range e.args {
				out = append(out, a.text)
			}
		}
	}
	return out
}

// model registers a schema and returns a reference to it.
func (c *code) model(d *def, args []typeInfo) typeInfo {
	display := d.name
	bound := bindings{}
	if len(args) > 0 {
		var names []string
		for _, a := range args {
			names = append(names, a.display)
		}
		display += "<" + strings.Join(names, ",") + ">"
		for i, v := range typeVars(d) {
			if i < len(args) {
				bound[v] = args[i]
			}
		}
	}
	if c.byName {
		display += "<by_name>"
	}
	id := d.file + ":" + d.node.Field("name").Text() + ":" + display
	name, ok := c.names[id]
	if !ok {
		name = display
		if _, taken := c.schemas[name]; taken {
			f, _ := c.ix.File(d.file)
			name = f.Package + "." + display
		}
		c.names[id] = name
		c.schemas[name] = &schema{name: name, class: d, bound: bound, response: true, byName: c.byName}
	}
	return typeInfo{typ: "ref:" + name, display: name, kind: kindModel, plain: d}
}
