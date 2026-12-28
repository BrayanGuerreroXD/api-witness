package contract

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/getkin/kin-openapi/openapi3"
)

// maxSchemaDepth bounds types that contain themselves without a named object.
const maxSchemaDepth = 32

// typed is the neutral reading of a schema.
type typed struct {
	name     string   // neutral type
	ref      string   // schema name of a direct reference
	enum     []string // values, if it is an enumeration
	nullable *bool    // nil when the contract does not say
	schema   *openapi3.Schema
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
func (b *builder) typeOf(ref *openapi3.SchemaRef, at loc, inline string, depth int) typed {
	if ref == nil || ref.Value == nil || depth > maxSchemaDepth {
		return unknownType
	}
	s := ref.Value
	if _, ok := s.Extensions[unresolvedKey]; ok {
		return unknownType
	}
	if ref.Ref != "" {
		at = b.src.target(at)
		inline = at.name()
	}
	kinds := s.Type.Slice()
	var nullable *bool
	if s.Nullable || slices.Contains(kinds, "null") {
		nullable = new(true)
	}
	kinds = slices.DeleteFunc(slices.Clone(kinds), func(k string) bool { return k == "null" })

	// "one type or null" is that type, nullable.
	for key, list := range map[string]openapi3.SchemaRefs{"anyOf": s.AnyOf, "oneOf": s.OneOf} {
		if len(list) == 0 || len(kinds) > 0 || len(s.Properties) > 0 {
			continue
		}
		rest := -1
		for i, member := range list {
			if member == nil || member.Value == nil || !member.Value.Type.Is("null") {
				if rest >= 0 {
					b.note(at, "Alternatives ("+key+") are not compared.")
					return typed{name: "object", nullable: nullable}
				}
				rest = i
			}
		}
		if rest >= 0 {
			t := b.typeOf(list[rest], at.child(key, strconv.Itoa(rest)), inline, depth+1)
			if len(list) > 1 {
				t.nullable = new(true)
			}
			return t
		}
	}
	// A single member of allOf with nothing of its own is that member.
	if len(s.AllOf) == 1 && len(s.Properties) == 0 && len(kinds) == 0 {
		t := b.typeOf(s.AllOf[0], at.child("allOf", "0"), inline, depth+1)
		if nullable != nil {
			t.nullable = nullable
		}
		return t
	}
	t := typed{nullable: nullable, schema: s, at: at, name: "unknown"}
	kind := ""
	if len(kinds) == 1 {
		kind = kinds[0]
	}
	switch {
	case kind == "array" || kind == "" && s.Items != nil:
		elem := b.typeOf(s.Items, at.child("items"), inline+"[]", depth+1)
		t.name = knowledge.TypeArray + "<" + elem.name + ">"
	case kind == "string":
		t.name = stringType(s.Format)
	case kind == "integer" || kind == "number" || kind == "boolean":
		t.name = kind
	case len(s.Properties) > 0 || len(s.AllOf) > 0:
		name := b.schemaName(at, inline)
		t.name, t.ref = knowledge.TypeRef+":"+name, name
		b.object(name, s, at, map[loc]bool{})
	case s.AdditionalProperties.Schema != nil:
		elem := b.typeOf(s.AdditionalProperties.Schema, at.child("additionalProperties"), inline+"{}", depth+1)
		t.name = knowledge.TypeMap + "<" + elem.name + ">"
	case kind == "object":
		t.name = "object"
	}
	if !knowledge.ValidType(t.name) {
		t.name, t.ref = "unknown", ""
	}
	for _, v := range s.Enum {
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

// object emits the fields of a named object, those of allOf members included.
func (b *builder) object(name string, s *openapi3.Schema, at loc, visited map[loc]bool) {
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
	b.fields(name, s, s.Required, at)
	for i, member := range s.AllOf {
		if member == nil || member.Value == nil {
			continue
		}
		memberAt := at.child("allOf", strconv.Itoa(i))
		if member.Ref != "" {
			memberAt = b.src.target(memberAt)
		}
		// Names required here may be declared by a member, and the reverse.
		merged := *member.Value
		merged.Required = append(slices.Clone(merged.Required), s.Required...)
		b.object(name, &merged, memberAt, visited)
	}
}

func (b *builder) fields(name string, s *openapi3.Schema, requiredNames []string, at loc) {
	for _, field := range slices.Sorted(maps.Keys(s.Properties)) {
		fieldAt := at.child("properties", field)
		t := b.typeOf(s.Properties[field], fieldAt, name+"."+field, 1)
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
	s := t.schema
	add := func(rule string, args map[string]string, enum []string) {
		b.fact(knowledge.KindConstraint, operation, subject,
			knowledge.Value{Rule: rule, Args: args, Enum: enum}, t.at)
	}
	size := map[string]string{}
	for _, n := range []uint64{s.MinLength, s.MinItems} {
		if n > 0 {
			size["min"] = strconv.FormatUint(n, 10)
		}
	}
	for _, n := range []*uint64{s.MaxLength, s.MaxItems} {
		if n != nil {
			size["max"] = strconv.FormatUint(*n, 10)
		}
	}
	if len(size) > 0 {
		add("size", size, nil)
	}
	bound := func(rule string, inclusive *float64, exclusive openapi3.ExclusiveBound) {
		value, open := inclusive, exclusive.IsTrue()
		if exclusive.Value != nil {
			value, open = exclusive.Value, true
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
	bound("min", s.Min, s.ExclusiveMin)
	bound("max", s.Max, s.ExclusiveMax)
	if s.Pattern != "" {
		add("pattern", map[string]string{"regexp": s.Pattern}, nil)
	}
	switch s.Format {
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
