package runner

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/brayanguerrero/apiwitness/internal/scenario"
)

const (
	present = "present"
	absent  = "absent"
	// maxExponent bounds the numbers that are compared digit by digit.
	maxExponent = 10000
)

var (
	bodySegment = regexp.MustCompile(`^([^.\[\]]*)((?:\[\d+\])*)$`)
	uuidText    = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)
)

// answer is a response with its body decoded once.
type answer struct {
	reply    *reply
	duration time.Duration
	document any
	bodyErr  error // why the body cannot be read as JSON
}

func newAnswer(r *reply, duration time.Duration) answer {
	a := answer{reply: r, duration: duration}
	switch {
	case r.truncated:
		a.bodyErr = errors.New("the body was cut at the size limit")
	case r.encoded:
		a.bodyErr = errors.New("the body has an encoding that cannot be read")
	default:
		decoder := json.NewDecoder(strings.NewReader(string(r.body)))
		decoder.UseNumber()
		if err := decoder.Decode(&a.document); err != nil {
			a.bodyErr = errors.New("the body is not JSON")
		} else if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
			a.bodyErr = errors.New("the body is not a single JSON value")
		}
	}
	return a
}

// check is the outcome of one assertion before it is masked.
type check struct {
	passed             bool
	expected, received string
	unreadable         error // the body could not be read, so nothing was judged
}

// evaluate judges one assertion. Every predicate it carries must hold.
func evaluate(a scenario.Assertion, got answer) check {
	switch {
	case a.Status != nil:
		return check{passed: *a.Status == got.reply.status,
			expected: strconv.Itoa(*a.Status), received: strconv.Itoa(got.reply.status)}
	case a.MaxMS != nil:
		ms := got.duration.Milliseconds()
		return check{passed: ms <= int64(*a.MaxMS),
			expected: fmt.Sprintf("at most %d ms", *a.MaxMS), received: fmt.Sprintf("%d ms", ms)}
	case a.Header != "":
		values := got.reply.header.Values(http.CanonicalHeaderKey(a.Header))
		return judge(a, strings.Join(values, ", "), len(values) > 0)
	case a.Body != "":
		if got.bodyErr != nil {
			return check{unreadable: got.bodyErr}
		}
		value, found, err := lookup(got.document, a.Body)
		if err != nil {
			return check{expected: "a valid body path", received: err.Error()}
		}
		return judge(a, value, found)
	}
	return check{expected: "a known assertion", received: "an empty assertion"}
}

// judge applies the predicates of a body or header assertion.
func judge(a scenario.Assertion, value any, found bool) check {
	presence := map[bool]string{true: present, false: absent}
	if a.Exists != nil && *a.Exists != found {
		return check{expected: presence[*a.Exists], received: presence[found]}
	}
	if a.Type != "" {
		t, err := knowledge.ParseType(a.Type)
		if err != nil || !found || !ofType(value, t) {
			received := absent
			if found {
				received = typeName(value)
			}
			return check{expected: a.Type, received: received}
		}
	}
	received := absent
	if found {
		received = encoded(value)
	}
	if a.In != nil && (!found || !slices.ContainsFunc(a.In, func(v any) bool { return equal(v, value) })) {
		return check{expected: encoded(a.In), received: received}
	}
	if (a.HasEquals || a.Equals != nil) && (!found || !equal(a.Equals, value)) {
		return check{expected: encoded(a.Equals), received: received}
	}
	return check{passed: true}
}

// lookup follows a path such as items[0].name. A path that starts with an
// index reads a top level array.
func lookup(document any, path string) (value any, found bool, err error) {
	segments := strings.Split(path, ".")
	if slices.ContainsFunc(segments, func(s string) bool { return s == "" || !bodySegment.MatchString(s) }) {
		return nil, false, fmt.Errorf("invalid body path %q", path)
	}
	value = document
	for _, segment := range segments {
		parts := bodySegment.FindStringSubmatch(segment)
		if parts[1] != "" {
			object, ok := value.(map[string]any)
			if !ok {
				return nil, false, nil
			}
			if value, ok = object[parts[1]]; !ok {
				return nil, false, nil
			}
		}
		for _, index := range strings.FieldsFunc(parts[2], func(r rune) bool { return r == '[' || r == ']' }) {
			list, ok := value.([]any)
			i, err := strconv.Atoi(index)
			if !ok || err != nil || i >= len(list) {
				return nil, false, nil
			}
			value = list[i]
		}
	}
	return value, true, nil
}

// number reads any numeric value exactly.
func number(v any) (*big.Rat, bool) {
	var digits string
	switch n := v.(type) {
	case json.Number:
		digits = n.String()
	case float32, float64, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		digits = fmt.Sprint(n)
	default:
		return nil, false
	}
	if _, exponent, ok := strings.Cut(strings.ToLower(digits), "e"); ok {
		if e, err := strconv.Atoi(exponent); err != nil || e > maxExponent || e < -maxExponent {
			return nil, false
		}
	}
	return new(big.Rat).SetString(digits)
}

// equal compares two values as JSON does, with numbers compared exactly.
func equal(a, b any) bool {
	if x, ok := number(a); ok {
		y, ok := number(b)
		return ok && x.Cmp(y) == 0
	}
	switch a := a.(type) {
	case []any:
		list, ok := b.([]any)
		return ok && slices.EqualFunc(a, list, equal)
	case map[string]any:
		object, ok := b.(map[string]any)
		if !ok || len(a) != len(object) {
			return false
		}
		for key, value := range a {
			other, ok := object[key]
			if !ok || !equal(value, other) {
				return false
			}
		}
		return true
	case nil, string, bool:
		return a == b
	}
	return encoded(a) == encoded(b)
}

func typeName(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case string:
		return "string"
	case bool:
		return "boolean"
	case []any:
		return knowledge.TypeArray
	case map[string]any:
		return "object"
	default:
		return "number"
	}
}

// ofType reports whether a JSON value has a neutral type. The content of a
// referenced schema is not known here, so a reference accepts any object.
func ofType(v any, t knowledge.TypeExpr) bool {
	s, isString := v.(string)
	n, isNumber := number(v)
	switch t.Kind {
	case "unknown":
		return true
	case "string", "binary":
		return isString
	case "integer":
		return isNumber && n.IsInt()
	case "number":
		return isNumber
	case "boolean":
		return typeName(v) == "boolean"
	case "uuid":
		return isString && uuidText.MatchString(s)
	case "date":
		_, err := time.Parse(time.DateOnly, s)
		return isString && err == nil
	case "datetime":
		_, zoned := time.Parse(time.RFC3339, s)
		_, local := time.Parse("2006-01-02T15:04:05", s)
		return isString && (zoned == nil || local == nil)
	case knowledge.TypeArray:
		list, ok := v.([]any)
		return ok && t.Elem != nil && !slices.ContainsFunc(list, func(item any) bool { return !ofType(item, *t.Elem) })
	case knowledge.TypeMap:
		object, ok := v.(map[string]any)
		if !ok || t.Elem == nil {
			return false
		}
		for _, item := range object {
			if !ofType(item, *t.Elem) {
				return false
			}
		}
		return true
	default: // object and ref:<Schema>
		_, ok := v.(map[string]any)
		return ok
	}
}

// encoded writes a value as JSON for a report.
func encoded(v any) string {
	data, err := marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(data)
}
