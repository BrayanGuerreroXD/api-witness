package postman

import (
	_ "embed" // for the script sources
	"encoding/json"
	"fmt"
	"maps"
	"math/big"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

var (
	//go:embed common.js
	commonScript string
	//go:embed prerequest.js
	preScript string
	//go:embed test.js
	testScript string
)

// preData is what the pre-request script of a step needs.
type preData struct {
	ID     string         `json:"id"`
	First  bool           `json:"first"`
	Always bool           `json:"always"`
	Needs  []string       `json:"needs"` // variables that must have a value
	Env    []string       `json:"env"`   // environment values that must be set
	Paths  []pathValue    `json:"paths"`
	Reset  []string       `json:"reset,omitempty"` // variables left by an earlier run
	Vars   map[string]any `json:"vars,omitempty"`
	// Generate are the values the request reads as variables.
	Generate []generated `json:"generate,omitempty"`
}

// pathValue is checked before sending: a run refuses an empty value, and a
// segment that is "." or "..".
type pathValue struct {
	Name  string `json:"name"`
	Value any    `json:"value"`
	Alone bool   `json:"alone"` // the value is a whole segment
}

// testData is what the test script of a step needs.
type testData struct {
	Assert  []check   `json:"assert"`
	Extract []extract `json:"extract"`
}

type check struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"` // status, body, header or max_ms
	Status    int    `json:"status,omitempty"`
	Path      []any  `json:"path,omitempty"` // field names and indexes
	Header    string `json:"header,omitempty"`
	MaxMS     int    `json:"max,omitempty"`
	Exists    *bool  `json:"exists,omitempty"`
	Type      string `json:"type,omitempty"`
	In        []any  `json:"in,omitempty"`
	HasEquals bool   `json:"hasEquals,omitempty"`
	Equals    any    `json:"equals"`
}

type extract struct {
	Name   string `json:"name"`
	Source string `json:"source"` // as written in the scenario
	From   string `json:"from"`   // status, header, body or empty when unreadable
	Header string `json:"header,omitempty"`
	Path   []any  `json:"path"`
}

func (b *builder) item(index int, step scenario.Step, labels []scenario.AssertionLabel) (Item, error) {
	b.generated = nil
	request, err := b.request(step)
	if err != nil {
		return Item{}, err
	}
	pre := preData{ID: step.ID, First: index == 0, Always: step.Always, Paths: paths(step), Generate: b.generated}
	pre.Needs, pre.Env = needs(step)
	if pre.First {
		pre.Vars = b.in.Scenario.Vars
		pre.Reset = variables(b.in.Scenario)
		// Generators under vars are resolved by the script.
		for _, ref := range scenario.References(pre.Vars) {
			if ref.Kind == scenario.RefEnv {
				pre.Env = append(pre.Env, ref.Name)
			}
		}
	}
	b.env = append(b.env, pre.Env...)
	if step.Always {
		b.note(step.ID, "always",
			"the step runs after a failed step, but not when the collection run is stopped or cancelled")
	}

	test := testData{Assert: []check{}, Extract: []extract{}}
	for i, a := range step.Assert {
		c, err := b.check(step.ID, a, labels[i].Label)
		if err != nil {
			return Item{}, err
		}
		test.Assert = append(test.Assert, c)
	}
	for _, name := range slices.Sorted(maps.Keys(step.Extract)) {
		test.Extract = append(test.Extract, extraction(name, step.Extract[name]))
	}

	preEvent, err := event("prerequest", pre, preScript)
	if err != nil {
		return Item{}, err
	}
	testEvent, err := event("test", test, testScript)
	if err != nil {
		return Item{}, err
	}
	behavior := map[string]bool{"disableCookies": true, "followRedirects": b.in.Environment.FollowRedirects}
	return Item{Name: step.ID, Event: []Event{preEvent, testEvent}, Request: request, Behavior: behavior}, nil
}

// event puts data in front of a fixed script. json.Marshal escapes everything
// that could end the literal, so data stays data.
func event(listen string, data any, source string) (Event, error) {
	literal, err := json.Marshal(data)
	if err != nil {
		return Event{}, fmt.Errorf("encode %s data: %w", listen, err)
	}
	code := "var aw = " + string(literal) + ";\n" + commonScript + source
	code = strings.ReplaceAll(code, "\r\n", "\n")
	return Event{Listen: listen, Script: Script{
		Type: "text/javascript", Exec: strings.Split(strings.TrimRight(code, "\n"), "\n"),
	}}, nil
}

// paths returns the values that fill the path of a step.
func paths(step scenario.Step) []pathValue {
	out := []pathValue{}
	_, template, _ := strings.Cut(step.Operation, " ")
	segments := strings.Split(template, "/")
	for _, name := range slices.Sorted(maps.Keys(step.Request.Path)) {
		placeholder := "{" + name + "}"
		if strings.Contains(template, placeholder) {
			out = append(out, pathValue{Name: name, Value: step.Request.Path[name],
				Alone: slices.Contains(segments, placeholder)})
		}
	}
	return out
}

// needs returns the variables and the environment values a step uses.
func needs(step scenario.Step) (variables, env []string) {
	values := []any{step.Request.Path, step.Request.Query, step.Request.Headers, step.Request.Body}
	for _, a := range step.Assert {
		values = append(values, a.In, a.Equals)
	}
	variables, env = []string{}, []string{}
	for _, value := range values {
		for _, ref := range scenario.References(value) {
			switch ref.Kind {
			case scenario.RefVariable:
				variables = append(variables, ref.Name)
			case scenario.RefEnv:
				env = append(env, ref.Name)
			}
		}
	}
	slices.Sort(variables)
	slices.Sort(env)
	return slices.Compact(variables), slices.Compact(env)
}

// variables returns every variable a scenario sets.
func variables(s scenario.Scenario) []string {
	out := slices.Collect(maps.Keys(s.Vars))
	for _, step := range s.Steps {
		out = slices.AppendSeq(out, maps.Keys(step.Extract))
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func segments(path string) ([]any, error) {
	parsed, err := scenario.ParsePath(path)
	if err != nil {
		return nil, err
	}
	out := make([]any, len(parsed))
	for i, s := range parsed {
		if s.IsIndex {
			out[i] = s.Index
		} else {
			out[i] = s.Name
		}
	}
	return out, nil
}

// extraction reads a source the way the runner does: status, header.<name> or
// body.<path>. Anything else is left unreadable, so the step fails.
func extraction(name, source string) extract {
	out := extract{Name: name, Source: source, Path: []any{}}
	if source == "status" {
		out.From = "status"
	} else if header, ok := strings.CutPrefix(source, "header."); ok {
		out.From, out.Header = "header", header
	} else if rest, ok := scenario.BodySource(source); ok {
		if path, err := segments(rest); err == nil {
			out.From, out.Path = "body", path
		}
	}
	return out
}

// check converts one assertion. Its name starts with its label.
func (b *builder) check(step string, a scenario.Assertion, label knowledge.Label) (check, error) {
	c := check{Exists: a.Exists, Type: a.Type, In: a.In, Equals: a.Equals, HasEquals: a.HasEquals || a.Equals != nil}
	var subject string
	switch {
	case a.Status != nil:
		c.Kind, c.Status = "status", *a.Status
		subject = fmt.Sprintf("status is %d", c.Status)
	case a.MaxMS != nil:
		c.Kind, c.MaxMS = "max_ms", *a.MaxMS
		subject = fmt.Sprintf("response time is at most %d ms", c.MaxMS)
	case a.Header != "":
		c.Kind, c.Header = "header", a.Header
		subject = "header " + a.Header
	default:
		path, err := segments(a.Body)
		if err != nil {
			return check{}, err
		}
		c.Kind, c.Path = "body", path
		subject = "body " + a.Body
	}
	if c.Kind == "body" || c.Kind == "header" {
		text, err := expectation(c)
		if err != nil {
			return check{}, err
		}
		subject += text
	}
	values := []any{c.In, c.Equals}
	for _, ref := range scenario.References(values) {
		if ref.Kind == scenario.RefEnv {
			b.mapped(step, ref) // declares the environment variable
		}
	}
	if unsafeNumber(values) {
		b.note(step, "large number", "Postman compares numbers beyond 2^53 with less precision")
	}
	c.Name = fmt.Sprintf("[%s] %s", label, subject)
	return c, nil
}

// expectation says in words what a body or header assertion expects.
func expectation(c check) (string, error) {
	var parts []string
	if c.Exists != nil && !*c.Exists {
		parts = append(parts, "does not exist")
	}
	if c.Type != "" {
		parts = append(parts, "has type "+c.Type)
	}
	if c.In != nil {
		text, err := jsonText(c.In)
		if err != nil {
			return "", err
		}
		parts = append(parts, "is one of "+text)
	}
	if c.HasEquals {
		text, err := jsonText(c.Equals)
		if err != nil {
			return "", err
		}
		parts = append(parts, "equals "+text)
	}
	if len(parts) == 0 {
		parts = []string{"exists"}
	}
	return " " + strings.Join(parts, " and "), nil
}

// unsafeNumber reports whether a number does not fit a JavaScript number.
func unsafeNumber(value any) bool {
	switch v := value.(type) {
	case []any:
		return slices.ContainsFunc(v, unsafeNumber)
	case map[string]any:
		return slices.ContainsFunc(slices.Collect(maps.Values(v)), unsafeNumber)
	case json.Number:
		n, ok := new(big.Int).SetString(string(v), 10)
		return ok && n.BitLen() > 53
	}
	return false
}
