package fastapi

import (
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// setting is a value taken from the literal default of a settings attribute,
// which the environment can change.
type setting struct {
	symbol, value string
	def           knowledge.SourceRef // the line of the default
	file          string              // where it is used
	node          nodeT
}

// constantValue is the stated value of a name. from is set when the name is a
// settings attribute and the value only its default.
type constantValue struct {
	e    expr
	s    *scope
	from *def
}

// valueNamed finds the value of a constant, a class attribute or a settings
// attribute reached through an object, however the object is built.
func (c *code) valueNamed(s *scope, name string) (constantValue, bool) {
	d, ok := c.denote(s, name)
	object := ""
	if dot := strings.LastIndex(name, "."); dot >= 0 {
		object = name[:dot]
		if !ok || d.kind != defVariable {
			if class := c.classOf(s, object, 0); class != nil {
				d, ok = c.member(class, name[dot+1:], 0)
			}
		}
	}
	if !ok || d.kind != defVariable {
		return constantValue{}, false
	}
	return c.stated(d, object)
}

// attribute finds "factory().name".
func (c *code) attribute(s *scope, e expr) (constantValue, bool) {
	class := c.built(s, *e.base, 0)
	if class == nil {
		return constantValue{}, false
	}
	d, ok := c.member(class, e.text, 0)
	if !ok || d.kind != defVariable {
		return constantValue{}, false
	}
	return c.stated(d, "settings")
}

func (c *code) stated(d *def, object string) (constantValue, bool) {
	out := constantValue{e: d.value(), s: d.scope}
	if out.e.kind == exprCall && out.e.base.kind == exprName && last(out.e.base.text) == "Field" {
		out.e, _ = out.e.argAt(0, "default")
	}
	if d.owner != nil && c.isSettings(d.owner, object) {
		out.from = d
	}
	return out, !out.e.zero()
}

// isSettings reports whether a class holds configuration: it is built on
// BaseSettings, or it or the object is named as settings or configuration.
func (c *code) isSettings(class *def, object string) bool {
	if _, ok := c.extends(class, []string{"pydantic", "pydantic_settings"}, "BaseSettings"); ok {
		return true
	}
	for _, name := range []string{class.name, object} {
		name = strings.ToLower(name)
		if strings.Contains(name, "settings") || strings.Contains(name, "config") {
			return true
		}
	}
	return false
}

// use records that a default was taken for the value of a setting.
func (c *code) use(v constantValue, s *scope, at expr, value string) {
	if v.from == nil {
		return
	}
	c.used = append(c.used, setting{
		symbol: "settings." + v.from.name, value: value,
		def:  c.ix.Ref(v.from.file, v.from.node, v.from.owner.name),
		file: s.file, node: at.node,
	})
}

func defaults(used []setting) []knowledge.SourceRef {
	var out []knowledge.SourceRef
	for _, u := range used {
		out = append(out, u.def)
	}
	return out
}
