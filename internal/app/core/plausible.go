package core

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// maxDepth bounds the nesting of a generated body.
const maxDepth = 6

// parameter returns a plausible value for a path or query parameter.
func (b builder) parameter(f knowledge.Fact, name string, facts []knowledge.Fact) any {
	var rules []knowledge.Fact
	for _, c := range facts {
		if c.Kind == knowledge.KindConstraint && (c.Subject == f.Value.Location+"."+name || c.Subject == name) {
			rules = append(rules, c)
		}
	}
	typ := f.Value.Type
	if typ == "" {
		typ = "string"
	}
	return b.value(name, typ, rules, 0, map[string]bool{})
}

// value returns a value of the type that satisfies the rules where that can be
// told from them.
func (b builder) value(name, typ string, rules []knowledge.Fact, depth int, open map[string]bool) any {
	t, err := knowledge.ParseType(typ)
	if err != nil || depth > maxDepth {
		return map[string]any{}
	}
	for _, r := range rules {
		if r.Value.Rule == "enum" && len(r.Value.Enum) > 0 {
			return r.Value.Enum[0]
		}
	}
	lower := strings.ToLower(name)
	switch t.Kind {
	case knowledge.TypeArray:
		low, _ := bounds(rules)
		items := []any{}
		for range max(1, int(min(low, 10))) {
			items = append(items, b.value(name, t.Elem.String(), nil, depth+1, open))
		}
		return items
	case knowledge.TypeRef:
		return b.object(t.Ref, depth, open)
	case "integer", "number":
		return number(rules)
	case "boolean":
		return true
	case "uuid":
		return "{{$uuid}}"
	case "date":
		return "2030-01-01"
	case "datetime":
		return "2030-01-01T00:00:00Z"
	case "string":
		if hasRule(rules, "email") || strings.Contains(lower, "email") {
			return "{{$randomEmail}}"
		}
		if lower == "id" {
			return "{{$uuid}}"
		}
		return text(rules)
	}
	return map[string]any{}
}

// object fills the required fields of a schema.
func (b builder) object(schema string, depth int, open map[string]bool) any {
	out := map[string]any{}
	if open[schema] {
		return out
	}
	open[schema] = true
	defer delete(open, schema)
	facts := b.facts.SchemaFacts(schema)
	for _, f := range facts {
		if f.Kind != knowledge.KindSchemaField {
			continue
		}
		name := f.Subject[strings.LastIndex(f.Subject, ".")+1:]
		var rules []knowledge.Fact
		for _, c := range facts {
			if c.Kind == knowledge.KindConstraint && c.Subject == f.Subject {
				rules = append(rules, c)
			}
		}
		required := f.Value.Required != nil && *f.Value.Required ||
			hasRule(rules, "required", "not_null", "not_blank", "not_empty")
		if required {
			out[name] = b.value(name, typeOf(f.Value), rules, depth+1, open)
		}
	}
	return out
}

func hasRule(rules []knowledge.Fact, names ...string) bool {
	return slices.ContainsFunc(rules, func(f knowledge.Fact) bool { return slices.Contains(names, f.Value.Rule) })
}

// bounds reads the limits the rules put on a length or a number.
func bounds(rules []knowledge.Fact) (low, high float64) {
	low, high = 0, -1
	read := func(c knowledge.Value, into *float64, names ...string) {
		for _, name := range names {
			if n, err := strconv.ParseFloat(c.Args[name], 64); err == nil {
				*into = n
				return
			}
		}
	}
	for _, f := range rules {
		switch f.Value.Rule {
		case "size", "length":
			read(f.Value, &low, "min", "min_length")
			read(f.Value, &high, "max", "max_length")
		case "min_length", "min", "decimal_min":
			read(f.Value, &low, "min", "value", "min_length")
		case "max_length", "max", "decimal_max":
			read(f.Value, &high, "max", "value", "max_length")
		}
	}
	return low, high
}

func number(rules []knowledge.Fact) json.Number {
	n := 1.0
	low, high := bounds(rules)
	switch {
	case hasRule(rules, "negative", "negative_or_zero"):
		n = -1
	case hasRule(rules, "min", "decimal_min"):
		n = low
	}
	if high >= 0 && n > high {
		n = high
	}
	return json.Number(strconv.FormatFloat(n, 'f', -1, 64))
}

// text returns a string within the length limits that matches the pattern,
// when one of a few common forms does.
func text(rules []knowledge.Fact) string {
	low, high := bounds(rules)
	fit := func(s string) string {
		for len(s) < int(min(low, 1000)) {
			s += "a"
		}
		if high >= 0 && float64(len(s)) > high {
			s = s[:int(high)]
		}
		return s
	}
	for _, r := range rules {
		if r.Value.Rule != "pattern" {
			continue
		}
		re, err := regexp.Compile(`^(?:` + r.Value.Args["regexp"] + `)$`)
		if err != nil {
			continue
		}
		for _, candidate := range []string{"example", "Example", "ABC123", "abc123", "123456", "A1", "1"} {
			if re.MatchString(candidate) {
				return candidate
			}
		}
	}
	return fit("Example value")
}
