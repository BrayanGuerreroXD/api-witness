package contract

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// maxSchemaDepth bounds types that contain themselves without a named object.
const maxSchemaDepth = 32

// typed is the neutral reading of a schema.
type typed struct {
	name     string   // neutral type
	ref      string   // schema name of a direct reference
	enum     []string // values, if it is an enumeration
	nullable *bool    // nil when the contract does not say
	schema   *schema
	at       loc
}

var unknownType = typed{name: "unknown"}

// inlineName names a schema that the contract writes in place.
func inlineName(parts ...string) string {
	return cleanName(strings.Join(parts, "/"))
}

// cleanName keeps a name usable inside a neutral type.
func cleanName(name string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(" \t\r\n:<>", r) {
			return '_'
		}
		return r
	}, name)
}

// schemaName gives one name to each node that defines an object.
func (b *builder) schemaName(at loc, wanted string) string {
	if name, ok := b.names[at]; ok {
		return name
	}
	name := cleanName(wanted)
	for n := 2; ; n++ {
		if _, used := b.taken[name]; !used {
			break
		}
		name = cleanName(wanted) + "@" + strconv.Itoa(n)
	}
	b.names[at], b.taken[name] = name, at
	return name
}

// typeOf reads a schema written at a place, and emits the fields of the
// objects it holds. inline names an object that is not referenced.
func (b *builder) typeOf(at loc, inline string, depth int) typed {
	if depth > maxSchemaDepth {
		return unknownType
	}
	written := at
	node, at := b.object(at)
	if node == nil {
		return unknownType
	}
	if at != written {
		inline = at.name()
	}
	s := newSchema(node)
	kinds := s.types
	var nullable *bool
	if flag(node, "nullable") || slices.Contains(kinds, "null") {
		nullable = new(true)
	}
	kinds = slices.DeleteFunc(slices.Clone(kinds), func(k string) bool { return k == "null" })
	properties, allOf := s.properties(), list(node, "allOf")

	// "one type or null" is that type, nullable.
	for _, key := range []string{"anyOf", "oneOf"} {
		members := list(node, key)
		if len(members) == 0 || len(kinds) > 0 || len(properties) > 0 {
			continue
		}
		rest := -1
		for i := range members {
			member, _ := b.object(at.child(key, strconv.Itoa(i)))
			if member == nil || member["type"] != "null" {
				if rest >= 0 {
					b.note(at, "Alternatives ("+key+") are not compared.")
					return typed{name: "object", nullable: nullable}
				}
				rest = i
			}
		}
		if rest >= 0 {
			t := b.typeOf(at.child(key, strconv.Itoa(rest)), inline, depth+1)
			if len(members) > 1 {
				t.nullable = new(true)
			}
			return t
		}
	}
	// A single member of allOf with nothing of its own is that member.
	if len(allOf) == 1 && len(properties) == 0 && len(kinds) == 0 {
		t := b.typeOf(at.child("allOf", "0"), inline, depth+1)
		if nullable != nil {
			t.nullable = nullable
		}
		return t
	}
	t := typed{nullable: nullable, schema: &s, at: at, name: "unknown"}
	kind := ""
	if len(kinds) == 1 {
		kind = kinds[0]
	}
	_, mapped := node["additionalProperties"].(map[string]any)
	switch {
	case kind == "array" || kind == "" && node["items"] != nil:
		elem := b.typeOf(at.child("items"), inline+"[]", depth+1)
		t.name = knowledge.TypeArray + "<" + elem.name + ">"
	case kind == "string":
		t.name = stringType(s.format)
	case kind == "integer" || kind == "number" || kind == "boolean":
		t.name = kind
	case len(properties) > 0 || len(allOf) > 0:
		name := b.schemaName(at, inline)
		t.name, t.ref = knowledge.TypeRef+":"+name, name
		b.members(name, s, s.required(), at, map[loc]bool{})
	case mapped:
		elem := b.typeOf(at.child("additionalProperties"), inline+"{}", depth+1)
		t.name = knowledge.TypeMap + "<" + elem.name + ">"
	case kind == "object":
		t.name = "object"
	}
	if !knowledge.ValidType(t.name) {
		t.name, t.ref = "unknown", ""
	}
	for _, v := range list(node, "enum") {
		if v != nil {
			t.enum = append(t.enum, fmt.Sprint(v))
		}
	}
	return t
}

func stringType(format string) string {
	switch format {
	case "date":
		return "date"
	case "date-time":
		return "datetime"
	case "uuid":
		return "uuid"
	case "binary", "byte":
		return "binary"
	}
	return "string"
}

// members emits the fields of a named object, those of allOf members included.
func (b *builder) members(name string, s schema, required []string, at loc, visited map[loc]bool) {
	if len(visited) == 0 {
		if b.done[at] {
			return
		}
		b.done[at] = true
	}
	if visited[at] || len(visited) > maxSchemaDepth {
		return
	}
	visited[at] = true
	b.fields(name, s, required, at)
	for i := range list(s.node, "allOf") {
		member, memberAt := b.object(at.child("allOf", strconv.Itoa(i)))
		if member == nil {
			continue
		}
		// Names required here may be declared by a member, and the reverse.
		part := newSchema(member)
		b.members(name, part, append(part.required(), required...), memberAt, visited)
	}
}

func (b *builder) fields(name string, s schema, requiredNames []string, at loc) {
	for _, field := range keys(s.properties()) {
		fieldAt := at.child("properties", field)
		t := b.typeOf(fieldAt, name+"."+field, 1)
		required := slices.Contains(requiredNames, field)
		subject := name + "." + field
		b.fact(knowledge.KindSchemaField, "", subject, knowledge.Value{Name: field, Type: t.name,
			Schema: t.ref, Enum: t.enum, Required: &required, Nullable: t.nullable}, fieldAt)
		if t.schema != nil {
			b.constraints("", subject, t)
		}
	}
}

// constraints emits the rules of a value, named as the framework readers name
// them.
func (b *builder) constraints(operation, subject string, t typed) {
	node := t.schema.node
	add := func(rule string, args map[string]string, enum []string) {
		b.fact(knowledge.KindConstraint, operation, subject,
			knowledge.Value{Rule: rule, Args: args, Enum: enum}, t.at)
	}
	size := map[string]string{}
	for side, names := range map[string][]string{"min": {"minLength", "minItems"}, "max": {"maxLength", "maxItems"}} {
		for _, keyword := range names {
			if n := numberOf(node[keyword]); n != nil && *n >= 0 && (side == "max" || *n > 0) {
				size[side] = number(*n)
			}
		}
	}
	if len(size) > 0 {
		add("size", size, nil)
	}
	// 3.0 writes an exclusive bound as a flag, 3.1 as the value.
	bound := func(rule, inclusive, exclusive string) {
		value, open := numberOf(node[inclusive]), flag(node, exclusive)
		if n := numberOf(node[exclusive]); n != nil {
			value, open = n, true
		}
		if value == nil {
			return
		}
		args := map[string]string{"value": number(*value)}
		if open {
			args["inclusive"] = "false"
			rule = "decimal_" + rule
		}
		add(rule, args, nil)
	}
	bound("min", "minimum", "exclusiveMinimum")
	bound("max", "maximum", "exclusiveMaximum")
	if pattern := text(node, "pattern"); pattern != "" {
		add("pattern", map[string]string{"regexp": pattern}, nil)
	}
	switch t.schema.format {
	case "email":
		add("email", nil, nil)
	case "uri", "url":
		add("url", nil, nil)
	}
	if len(t.enum) > 0 {
		add("enum", nil, t.enum)
	}
}

func number(f float64) string {
	data, err := json.Marshal(f)
	if err != nil {
		return strconv.FormatFloat(f, 'g', -1, 64)
	}
	return string(data)
}
