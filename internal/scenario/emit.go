package scenario

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
)

// plainScalar matches the strings written without quotes. They start with a
// letter, so they are never read as numbers.
var plainScalar = regexp.MustCompile(`^[A-Za-z_]([A-Za-z0-9_ ./:{}()-]*[A-Za-z0-9_./{}()-])?$`)

var reservedWords = map[string]bool{
	"true": true, "false": true, "null": true, "yes": true,
	"no": true, "on": true, "off": true, "y": true, "n": true,
}

// scalarText writes one scalar as YAML.
func scalarText(v any) string {
	switch s := v.(type) {
	case nil:
		return "null"
	case bool:
		if s {
			return "true"
		}
		return "false"
	case json.Number:
		return string(s)
	case string:
		if plainScalar.MatchString(s) && !strings.Contains(s, ": ") && !reservedWords[strings.ToLower(s)] {
			return s
		}
		return jsonText(s)
	default:
		return jsonText(s)
	}
}

// jsonText writes a value as JSON, which YAML reads as a flow value.
func jsonText(v any) string {
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	// Trees hold only values JSON can write.
	_ = enc.Encode(v)
	return strings.TrimSuffix(out.String(), "\n")
}

// inlineText returns the text of a value that fits after its key: a scalar or
// an empty collection.
func inlineText(n *node) (string, bool) {
	switch {
	case n.kind == scalarNode:
		return scalarText(n.scalar), true
	case len(n.items) > 0:
		return "", false
	case n.kind == mapNode:
		return "{}", true
	default:
		return "[]", true
	}
}

func pad(n int) string { return strings.Repeat(" ", n) }

// emitEntry writes "key: value" with the key at the given column (0 based).
func emitEntry(key string, v *node, indent int) []string {
	head := pad(indent) + scalarText(key) + ":"
	if text, ok := inlineText(v); ok {
		return []string{head + " " + text}
	}
	return append([]string{head}, emitBlock(v, indent+2)...)
}

// emitItem writes one element of a sequence with its dash at the given column.
func emitItem(v *node, indent int) []string {
	if text, ok := inlineText(v); ok {
		return []string{pad(indent) + "- " + text}
	}
	lines := emitBlock(v, indent+2)
	lines[0] = pad(indent) + "- " + lines[0][indent+2:]
	return lines
}

// emitBlock writes the entries of a collection that is not empty.
func emitBlock(v *node, indent int) []string {
	var lines []string
	for i, item := range v.items {
		if v.kind == mapNode {
			lines = append(lines, emitEntry(v.keys[i], item, indent)...)
		} else {
			lines = append(lines, emitItem(item, indent)...)
		}
	}
	return lines
}
