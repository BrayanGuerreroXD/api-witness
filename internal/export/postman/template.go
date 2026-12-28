package postman

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

var reference = regexp.MustCompile(`\{\{[^{}]*\}\}`)

// dynamic maps a scenario generator to the Postman dynamic variable that
// makes the same kind of value.
var dynamic = map[string]string{
	"uuid":      "{{$guid}}",
	"timestamp": "{{$timestamp}}",
}

// scripted are the generators that the pre-request script makes itself:
// Postman's own differ, and its mail addresses belong to real domains.
var scripted = []string{"randomEmail", "randomInt"}

// generated is a value the pre-request script sets before a request.
type generated struct {
	Name string `json:"name"` // the collection variable
	Kind string `json:"kind"` // the generator
}

// mapped returns the Postman variable for one reference.
func (b *builder) mapped(step string, ref scenario.Ref) string {
	switch ref.Kind {
	case scenario.RefGenerator:
		if to, ok := dynamic[ref.Name]; ok {
			return to
		}
		if slices.Contains(scripted, ref.Name) {
			name := fmt.Sprintf("aw.gen.%d", len(b.generated))
			b.generated = append(b.generated, generated{Name: name, Kind: ref.Name})
			return "{{" + name + "}}"
		}
		b.note(step, ref.String(), "Postman has no such generator")
		return ref.String()
	case scenario.RefEnv:
		b.env = append(b.env, ref.Name)
		return "{{env." + ref.Name + "}}"
	}
	return "{{" + ref.Name + "}}"
}

// Prefixes of the variables that hold an encoded copy of a value.
const (
	asIs     = ""
	inString = "aw.esc." // inside a JSON string
	inURL    = "aw.url." // in a path, a query or a form
)

// text rewrites the references in s. escape is applied to the literal parts and
// form says how the value of a variable is encoded.
func (b *builder) text(step, s string, escape func(string) string, form string) string {
	var out strings.Builder
	last := 0
	for _, m := range reference.FindAllStringIndex(s, -1) {
		ref := scenario.References(s[m[0]:m[1]])[0]
		out.WriteString(escape(s[last:m[0]]))
		switch {
		case form != asIs && ref.Kind == scenario.RefVariable:
			out.WriteString("{{" + form + ref.Name + "}}")
		case form == inURL && ref.Kind == scenario.RefEnv:
			b.mapped(step, ref) // declares the environment variable
			out.WriteString("{{" + form + "env." + ref.Name + "}}")
		default:
			out.WriteString(b.mapped(step, ref))
		}
		last = m[1]
	}
	out.WriteString(escape(s[last:]))
	return out.String()
}

func keep(s string) string { return s }

// jsonBody writes a request body. A string that is exactly one reference keeps
// the type of its value, so a number stays a number.
func (b *builder) jsonBody(step string, value any, indent string) (string, error) {
	inner := indent + "  "
	var parts []string
	switch v := value.(type) {
	case map[string]any:
		for _, key := range slices.Sorted(maps.Keys(v)) {
			name, err := jsonText(key)
			if err != nil {
				return "", err
			}
			item, err := b.jsonBody(step, v[key], inner)
			if err != nil {
				return "", err
			}
			parts = append(parts, inner+name+": "+item)
		}
		return block("{", parts, indent+"}"), nil
	case []any:
		for _, entry := range v {
			item, err := b.jsonBody(step, entry, inner)
			if err != nil {
				return "", err
			}
			parts = append(parts, inner+item)
		}
		return block("[", parts, indent+"]"), nil
	case string:
		return b.jsonString(step, v)
	default:
		return jsonText(v)
	}
}

func block(open string, parts []string, end string) string {
	if len(parts) == 0 {
		return open + strings.TrimSpace(end)
	}
	return open + "\n" + strings.Join(parts, ",\n") + "\n" + end
}

func (b *builder) jsonString(step, s string) (string, error) {
	if m := reference.FindStringIndex(s); m != nil && m[0] == 0 && m[1] == len(s) {
		ref := scenario.References(s)[0]
		switch {
		case ref.Kind == scenario.RefVariable:
			return "{{aw.json." + ref.Name + "}}", nil
		case ref.Kind == scenario.RefGenerator && (ref.Name == "timestamp" || ref.Name == "randomInt"):
			return b.mapped(step, ref), nil
		}
	}
	// JSON encoding leaves braces alone, so references survive it.
	quoted, err := jsonText(s)
	if err != nil {
		return "", err
	}
	return b.text(step, quoted, keep, inString), nil
}

// jsonText encodes one value without HTML escaping.
func jsonText(value any) (string, error) {
	var out strings.Builder
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		return "", fmt.Errorf("encode value: %w", err)
	}
	return strings.TrimSuffix(out.String(), "\n"), nil
}
