package scenario

import (
	"fmt"
	"strconv"
	"strings"
)

// Segment is one step of a body path: a field name or an array index.
type Segment struct {
	Name    string
	Index   int
	IsIndex bool
}

// ParsePath reads a body path such as "id" or "items[0].name". A path of a
// response that is an array starts with an index, such as "[0].id".
func ParsePath(path string) ([]Segment, error) {
	invalid := func() ([]Segment, error) {
		return nil, fmt.Errorf("body path %q: want a form such as items[0].name", path)
	}
	var out []Segment
	for i, part := range strings.Split(path, ".") {
		name, rest, indexed := strings.Cut(part, "[")
		switch {
		case name != "":
			if strings.Contains(name, "]") {
				return invalid()
			}
			out = append(out, Segment{Name: name})
		case !indexed || i > 0:
			return invalid()
		}
		for indexed {
			number, after, closed := strings.Cut(rest, "]")
			index, err := strconv.Atoi(number)
			if !closed || err != nil || index < 0 {
				return invalid()
			}
			out = append(out, Segment{Index: index, IsIndex: true})
			if after == "" {
				break
			}
			rest, indexed = strings.CutPrefix(after, "[")
			if !indexed {
				return invalid()
			}
		}
	}
	return out, nil
}

// Lookup returns the value at path inside a decoded JSON body. It reports false
// when the path is invalid or leads nowhere.
func Lookup(body any, path string) (any, bool) {
	segments, err := ParsePath(path)
	if err != nil {
		return nil, false
	}
	for _, s := range segments {
		if s.IsIndex {
			list, ok := body.([]any)
			if !ok || s.Index >= len(list) {
				return nil, false
			}
			body = list[s.Index]
			continue
		}
		object, ok := body.(map[string]any)
		if !ok {
			return nil, false
		}
		if body, ok = object[s.Name]; !ok {
			return nil, false
		}
	}
	return body, true
}
