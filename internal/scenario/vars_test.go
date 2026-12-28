package scenario

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"reflect"
	"regexp"
	"testing"
	"time"
)

func TestResolveKeepsTypes(t *testing.T) {
	r := NewResolver(map[string]string{"tenant": "acme"}, time.Now, rand.Reader)
	r.Set("id", json.Number("9007199254740993"))
	r.Set("flag", false)
	r.Set("obj", map[string]any{"a": nil})
	tests := []struct{ in, want any }{
		{"{{id}}", json.Number("9007199254740993")},
		{"{{ flag }}", false},
		{"{{obj}}", map[string]any{"a": nil}},
		{"user-{{id}}", "user-9007199254740993"},
		{"{{env.tenant}}/{{flag}}", "acme/false"},
		{[]any{"{{flag}}", json.Number("1")}, []any{false, json.Number("1")}},
		{map[string]any{"k": "{{id}}"}, map[string]any{"k": json.Number("9007199254740993")}},
		{map[string]string{"H": "{{id}}"}, map[string]string{"H": "9007199254740993"}},
		{"plain", "plain"},
		{nil, nil},
	}
	for _, tt := range tests {
		got, err := r.Resolve(tt.in)
		if err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Resolve(%#v) = %#v, %v; want %#v", tt.in, got, err, tt.want)
		}
	}
}

func TestResolveUndefined(t *testing.T) {
	r := NewResolver(nil, time.Now, rand.Reader)
	for _, in := range []any{"{{userId}}", "a {{env.none}}", "{{$nothing}}", map[string]any{"a": []any{"{{x}}"}}, "{{}}"} {
		var undefined *UndefinedError
		if _, err := r.Resolve(in); !errors.Is(err, ErrUndefined) || !errors.As(err, &undefined) {
			t.Errorf("Resolve(%v) error = %v", in, err)
		}
	}
}

func TestGeneratorsUseClockAndRandom(t *testing.T) {
	clock := func() time.Time { return time.Unix(1700000000, 0) }
	r := NewResolver(nil, clock, bytes.NewReader(bytes.Repeat([]byte{0xab}, 16*3)))
	want := map[string]string{
		"{{$timestamp}}":   `^1700000000$`,
		"{{$uuid}}":        `^abababab-abab-4bab-abab-abababababab$`,
		"{{$randomEmail}}": `^user-abababababababab@example\.com$`,
		"{{$randomInt}}":   `^[1-9][0-9]*$`,
	}
	for _, ref := range []string{"{{$timestamp}}", "{{$uuid}}", "{{$randomEmail}}", "{{$randomInt}}"} {
		got, err := r.Resolve(ref)
		if err != nil || !regexp.MustCompile(want[ref]).MatchString(valueText(got)) {
			t.Errorf("%s = %v, %v", ref, got, err)
		}
	}
	if _, err := r.Resolve("{{$uuid}}"); err == nil {
		t.Error("an exhausted random source gave no error")
	}
}

func TestVarsAreGeneratedOnceAndUsesAreNew(t *testing.T) {
	r := NewResolver(nil, time.Now, rand.Reader)
	if err := r.Define(map[string]any{"email": "{{$randomEmail}}", "n": json.Number("3")}); err != nil {
		t.Fatal(err)
	}
	a, _ := r.Resolve("{{email}}")
	b, _ := r.Resolve("{{email}}")
	c, _ := r.Resolve("{{$randomEmail}}")
	d, _ := r.Resolve("{{$randomEmail}}")
	if a != b || c == d || a == c {
		t.Errorf("got %v %v %v %v", a, b, c, d)
	}
}

func TestLookup(t *testing.T) {
	body := map[string]any{"id": json.Number("1"), "items": []any{map[string]any{"name": "x", "grid": []any{[]any{true}}}}}
	tests := []struct {
		path string
		want any
		ok   bool
	}{
		{"id", json.Number("1"), true},
		{"items[0].name", "x", true},
		{"items[0].grid[0][0]", true, true},
		{"items[1].name", nil, false},
		{"missing", nil, false},
		{"id.x", nil, false},
		{"items[-1]", nil, false},
		{"items.", nil, false},
		{"items[0]x", nil, false},
	}
	for _, tt := range tests {
		got, ok := Lookup(body, tt.path)
		if ok != tt.ok || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Lookup(%q) = %v, %v", tt.path, got, ok)
		}
	}
	if got, ok := Lookup([]any{"first"}, "[0]"); !ok || got != "first" {
		t.Errorf("root index = %v, %v", got, ok)
	}
}
