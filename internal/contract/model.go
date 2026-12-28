package contract

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
)

// This file reads the parts of an OpenAPI document that become facts, from the
// parsed tree. It is written here because a general OpenAPI library would
// bring a network client into the program (SE-1).

func text(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}

func flag(m map[string]any, key string) bool {
	v, _ := m[key].(bool)
	return v
}

func list(m map[string]any, key string) []any {
	v, _ := m[key].([]any)
	return v
}

func keys(m map[string]any) []string { return slices.Sorted(maps.Keys(m)) }

// number reads a numeric keyword, which JSON and YAML decode differently.
func numberOf(v any) *float64 {
	if v == nil {
		return nil
	}
	if _, isText := v.(string); isText {
		return nil
	}
	f, err := strconv.ParseFloat(fmt.Sprint(v), 64)
	if err != nil {
		return nil
	}
	return &f
}

// schema is one schema object.
type schema struct {
	node   map[string]any
	types  []string
	format string
}

func newSchema(node map[string]any) schema {
	s := schema{node: node, format: text(node, "format")}
	switch t := node["type"].(type) {
	case string:
		s.types = []string{t}
	case []any:
		for _, v := range t {
			if name, ok := v.(string); ok {
				s.types = append(s.types, name)
			}
		}
	}
	return s
}

func (s schema) properties() map[string]any {
	m, _ := s.node["properties"].(map[string]any)
	return m
}

func (s schema) required() []string {
	var out []string
	for _, v := range list(s.node, "required") {
		if name, ok := v.(string); ok {
			out = append(out, name)
		}
	}
	return out
}
