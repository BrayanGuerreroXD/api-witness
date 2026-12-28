package fastapi

import (
	"regexp"
	"strings"
	"unicode"
)

// unknownGenerator is an alias generator whose names cannot be computed.
const unknownGenerator = "unknown"

// aliasGenerator returns the naming a class applies to all of its fields,
// inherited ones included, with the class that configures it: "to_camel",
// "to_pascal", "to_snake", unknownGenerator or "".
func (c *code) aliasGenerator(d *def) (string, nodeT, *def) {
	for _, class := range c.lineage(d) {
		if class.kind != defClass {
			continue
		}
		if e, s, ok := c.configured(class); ok {
			return c.namingOf(s, e), e.node, class
		}
	}
	return "", nodeT{}, nil
}

// configured reads the "alias_generator" a class sets itself.
func (c *code) configured(class *def) (expr, *scope, bool) {
	for _, n := range namedChildren(class.node.Field("superclasses")) {
		if n.Kind() == "keyword_argument" && n.Field("name").Text() == "alias_generator" {
			return convert(n.Field("value")), class.scope, true
		}
	}
	for _, n := range namedChildren(class.node.Field("body")) {
		if x := namedChildren(n); n.Kind() == "expression_statement" && len(x) == 1 {
			n = x[0]
		}
		switch {
		case n.Kind() == "assignment" && n.Field("left").Text() == "model_config":
			config := convert(n.Field("right"))
			if v, ok := config.arg("alias_generator"); ok {
				return v, class.scope, true
			}
			for i := 0; config.kind == exprDict && i+1 < len(config.args); i += 2 {
				if config.args[i].text == "alias_generator" {
					return config.args[i+1], class.scope, true
				}
			}
		case n.Kind() == "class_definition" && n.Field("name").Text() == "Config":
			config := &def{kind: defClass, name: "Config", file: class.file, node: n, scope: class.scope}
			if m, ok := c.member(config, "alias_generator", 0); ok && m.kind == defVariable {
				return m.value(), m.scope, true
			}
		}
	}
	return expr{}, nil, false
}

// namingOf evaluates an alias generator: one of Pydantic, or a function of the
// project that plainly turns snake case into camel case.
func (c *code) namingOf(s *scope, e expr) string {
	if e.kind == exprNone {
		return ""
	}
	if e.kind != exprName {
		return unknownGenerator
	}
	d, ok := c.denote(s, e.text)
	switch {
	case !ok:
	case d.kind == defLibrary && strings.HasPrefix(d.name, "pydantic.alias_generators."):
		switch name := last(d.name); name {
		case "to_camel", "to_pascal", "to_snake":
			return name
		}
	case d.kind == defLibrary && humpsNames[d.name] != "":
		return humpsNames[d.name]
	case d.kind == defLibrary && d.name == "pydantic.utils.to_camel": // Pydantic 1
		return "to_pascal"
	case d.kind == defFunction && camelFunction(d):
		return "to_camel"
	}
	return unknownGenerator
}

var (
	// "".join(w if i == 0 else w.capitalize() for i, w in enumerate(s.split("_")))
	joinedByIndex = regexp.MustCompile(`^return""\.join\(\[?(\w+)if(\w+)==0else(\w+)\.(?:capitalize|title)\(\)` +
		`for(\w+),(\w+)inenumerate\((\w+)\.split\("_"\)\)\]?\)$`)
	// p = s.split("_"); return p[0] + "".join(w.capitalize() for w in p[1:])
	joinedByParts = regexp.MustCompile(`^(\w+)=(\w+)\.split\("_"\)return(\w+)\[0\]\+""\.join\(\[?` +
		`(\w+)\.(?:capitalize|title)\(\)for(\w+)in(\w+)\[1:\]\]?\)$`)
)

// camelFunction recognises the two usual bodies of a snake to camel function.
func camelFunction(fn *def) bool {
	params := parameters(fn.node)
	if len(params) == 0 {
		return false
	}
	var body strings.Builder
	for i, n := range namedChildren(fn.node.Field("body")) {
		if x := namedChildren(n); i == 0 && (n.Kind() == "string" || len(x) == 1 && x[0].Kind() == "string") {
			continue // the docstring
		}
		body.WriteString(n.Text())
	}
	text := strings.ReplaceAll(strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '\\' {
			return -1
		}
		return r
	}, body.String()), "'", `"`)
	text = strings.ReplaceAll(text, ",)", ")")
	name := params[0].name
	if m := joinedByIndex.FindStringSubmatch(text); m != nil {
		return m[1] == m[5] && m[3] == m[5] && m[2] == m[4] && m[6] == name
	}
	m := joinedByParts.FindStringSubmatch(text)
	return m != nil && m[2] == name && m[3] == m[1] && m[6] == m[1] && m[4] == m[5]
}
