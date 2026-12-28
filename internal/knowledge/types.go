package knowledge

import (
	"fmt"
	"slices"
	"strings"
)

// maxTypeDepth bounds the nesting of array and map types.
const maxTypeDepth = 16

// The kinds of a TypeExpr that are not scalar names.
const (
	TypeArray = "array"
	TypeMap   = "map"
	TypeRef   = "ref"
)

// ScalarTypes returns the neutral type names that take no argument.
func ScalarTypes() []string {
	return []string{"string", "integer", "number", "boolean", "date", "datetime", "uuid", "binary", "object", "unknown"}
}

// TypeExpr is a parsed neutral type: a scalar name, array<T>, map<T> or
// ref:<Schema>.
type TypeExpr struct {
	Kind string    // a scalar name, TypeArray, TypeMap or TypeRef
	Elem *TypeExpr // element of an array or value of a map
	Ref  string    // schema name of a reference
}

// String returns the text form of the type.
func (t TypeExpr) String() string {
	switch {
	case t.Kind == TypeRef:
		return TypeRef + ":" + t.Ref
	case t.Elem != nil:
		return t.Kind + "<" + t.Elem.String() + ">"
	default:
		return t.Kind
	}
}

// ParseType parses a neutral type such as "array<ref:User>".
func ParseType(s string) (TypeExpr, error) {
	t, ok := parseType(s, 0)
	if !ok {
		return TypeExpr{}, fmt.Errorf("parse type %q: not a neutral type", s)
	}
	return t, nil
}

// ValidType reports whether s is a neutral type.
func ValidType(s string) bool {
	_, ok := parseType(s, 0)
	return ok
}

func parseType(s string, depth int) (TypeExpr, bool) {
	if depth > maxTypeDepth {
		return TypeExpr{}, false
	}
	if name, ok := strings.CutPrefix(s, TypeRef+":"); ok {
		valid := name != "" && !strings.ContainsAny(name, " \t\r\n:") && balanced(name)
		return TypeExpr{Kind: TypeRef, Ref: name}, valid
	}
	for _, kind := range []string{TypeArray, TypeMap} {
		rest, ok := strings.CutPrefix(s, kind+"<")
		if !ok {
			continue
		}
		inner, closed := strings.CutSuffix(rest, ">")
		elem, valid := parseType(inner, depth+1)
		return TypeExpr{Kind: kind, Elem: &elem}, closed && valid
	}
	return TypeExpr{Kind: s}, slices.Contains(ScalarTypes(), s)
}

// balanced allows generic schema names such as "Page<User>".
func balanced(name string) bool {
	open := 0
	for _, r := range name {
		switch r {
		case '<':
			open++
		case '>':
			open--
		}
		if open < 0 {
			return false
		}
	}
	return open == 0
}
