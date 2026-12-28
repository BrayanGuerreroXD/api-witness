package scenario

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
)

var referencePattern = regexp.MustCompile(`\{\{\s*([^{}]*?)\s*\}\}`)

// RefKind says where the value of a reference comes from.
type RefKind int

// The kinds of reference.
const (
	RefVariable  RefKind = iota // {{name}}: extracted or declared under vars
	RefEnv                      // {{env.name}}: from the environment
	RefGenerator                // {{$name}}: a new value on every use
)

// Ref is one {{...}} reference. Name has no "env." or "$" prefix.
type Ref struct {
	Kind RefKind
	Name string
}

// String returns the reference as written.
func (r Ref) String() string {
	switch r.Kind {
	case RefEnv:
		return "{{env." + r.Name + "}}"
	case RefGenerator:
		return "{{$" + r.Name + "}}"
	default:
		return "{{" + r.Name + "}}"
	}
}

func parseRef(inner string) Ref {
	if name, ok := strings.CutPrefix(inner, "$"); ok {
		return Ref{RefGenerator, name}
	}
	if name, ok := strings.CutPrefix(inner, "env."); ok {
		return Ref{RefEnv, name}
	}
	return Ref{RefVariable, inner}
}

// References returns the references in every string of value, in a stable
// order: list order, then mapping keys sorted.
func References(value any) []Ref {
	var refs []Ref
	switch v := value.(type) {
	case string:
		for _, m := range referencePattern.FindAllStringSubmatch(v, -1) {
			refs = append(refs, parseRef(m[1]))
		}
	case []any:
		for _, item := range v {
			refs = append(refs, References(item)...)
		}
	case map[string]any:
		for _, key := range slices.Sorted(maps.Keys(v)) {
			refs = append(refs, References(v[key])...)
		}
	case map[string]string:
		for _, key := range slices.Sorted(maps.Keys(v)) {
			refs = append(refs, References(v[key])...)
		}
	}
	return refs
}

// ErrUndefined is matched by errors.Is for a reference that has no value.
var ErrUndefined = errors.New("undefined variable")

// UndefinedError names the reference that has no value.
type UndefinedError struct{ Ref Ref }

func (e *UndefinedError) Error() string { return "no value for " + e.Ref.String() }

// Is makes errors.Is(err, ErrUndefined) true.
func (e *UndefinedError) Is(target error) bool { return target == ErrUndefined }

// Resolver replaces references with values during one run of one scenario. It
// is not safe for concurrent use.
type Resolver struct {
	env    map[string]string
	values map[string]any
	clock  func() time.Time
	random io.Reader
}

// NewResolver returns a resolver for one run. env holds the variables of the
// selected environment. clock and random drive the generators.
func NewResolver(env map[string]string, clock func() time.Time, random io.Reader) *Resolver {
	return &Resolver{env: env, values: map[string]any{}, clock: clock, random: random}
}

// Set records the value of a variable, such as one extracted from a response.
func (r *Resolver) Set(name string, value any) { r.values[name] = value }

// Define generates the values declared under vars, once for the whole run.
func (r *Resolver) Define(vars map[string]any) error {
	for _, name := range slices.Sorted(maps.Keys(vars)) {
		value, err := r.Resolve(vars[name])
		if err != nil {
			return fmt.Errorf("variable %q: %w", name, err)
		}
		r.Set(name, value)
	}
	return nil
}

// Resolve returns a copy of value with every reference replaced. A string that
// is exactly one reference takes the type of the value, so a number stays a
// number; otherwise values are written into the text. A missing value is an
// *UndefinedError.
func (r *Resolver) Resolve(value any) (any, error) {
	switch v := value.(type) {
	case string:
		return r.text(v)
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			resolved, err := r.Resolve(item)
			if err != nil {
				return nil, err
			}
			out[i] = resolved
		}
		return out, nil
	case map[string]any:
		out := make(map[string]any, len(v))
		for _, key := range slices.Sorted(maps.Keys(v)) {
			resolved, err := r.Resolve(v[key])
			if err != nil {
				return nil, err
			}
			out[key] = resolved
		}
		return out, nil
	case map[string]string:
		out := make(map[string]string, len(v))
		for _, key := range slices.Sorted(maps.Keys(v)) {
			resolved, err := r.text(v[key])
			if err != nil {
				return nil, err
			}
			out[key] = valueText(resolved)
		}
		return out, nil
	default:
		return value, nil
	}
}

func (r *Resolver) text(s string) (any, error) {
	found := referencePattern.FindAllStringSubmatchIndex(s, -1)
	if len(found) == 0 {
		return s, nil
	}
	var out strings.Builder
	last := 0
	for _, m := range found {
		value, err := r.value(parseRef(s[m[2]:m[3]]))
		if err != nil {
			return nil, err
		}
		if m[0] == 0 && m[1] == len(s) {
			return value, nil
		}
		out.WriteString(s[last:m[0]])
		out.WriteString(valueText(value))
		last = m[1]
	}
	out.WriteString(s[last:])
	return out.String(), nil
}

func (r *Resolver) value(ref Ref) (any, error) {
	switch ref.Kind {
	case RefGenerator:
		return r.generate(ref)
	case RefEnv:
		// An empty value counts as missing, as it does in Postman.
		if v, ok := r.env[ref.Name]; ok && v != "" {
			return v, nil
		}
	default:
		if v, ok := r.values[ref.Name]; ok {
			return v, nil
		}
	}
	return nil, &UndefinedError{ref}
}

// valueText writes a value inside a longer string.
func valueText(v any) string {
	switch s := v.(type) {
	case string:
		return s
	case json.Number:
		return string(s)
	default:
		return jsonText(s)
	}
}
