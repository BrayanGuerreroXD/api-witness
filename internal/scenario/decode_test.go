package scenario

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// specExample is the file of spec 05 section 2.
const specExample = `schema: apiwitness.scenario/v1
id: register-and-fetch-user
name: Register a user and fetch it
purpose: The id returned on creation can be used to read the user.
created_by: agent:claude-code
steps:
  - id: create-user
    operation: POST /api/users
    condition: success
    request:
      body:
        name: Example User
        email: "{{$randomEmail}}"
    extract:
      userId: body.id
    assert:
      - status: 201
        evidence: "outcome:POST /api/users:success:201"
      - body: id
        exists: true
        evidence: "response_schema:POST /api/users:success"

  - id: fetch-user
    operation: GET /api/users/{id}
    condition: success
    request:
      path: { id: "{{userId}}" }
    assert:
      - status: 200

  - id: delete-user
    operation: DELETE /api/users/{id}
    always: true
    request:
      path: { id: "{{userId}}" }
`

const header = "schema: apiwitness.scenario/v1\nid: a\nname: n\n"

func TestDecodeKeepsNumbersAndNull(t *testing.T) {
	doc, err := Decode("f.yaml", []byte(header+`steps:
  - id: s
    operation: GET /a
    request:
      body: {big: 9007199254740993, huge: 123456789012345678901234567890, dec: 1.10, text: "1"}
    assert:
      - body: a
        equals: null
      - body: b
        exists: false
`))
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(doc.Scenario.Steps[0].Request.Body)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"big":9007199254740993,"dec":1.10,"huge":123456789012345678901234567890,"text":"1"}`
	if string(body) != want {
		t.Errorf("body = %s, want %s", body, want)
	}
	assert := doc.Scenario.Steps[0].Assert
	if !assert[0].HasEquals || assert[0].Equals != nil || assert[1].HasEquals {
		t.Errorf("equals presence lost: %+v", assert)
	}
	if got := doc.Line("steps[0].assert[1]"); got != 12 {
		t.Errorf("line = %d, want 12", got)
	}
}

func TestAC_SC_6_DeclaredOriginIsRejected(t *testing.T) {
	tests := []struct {
		name, text string
		line       int
	}{
		{"root", header + "origin: declared\nsteps: [{id: s, operation: GET /a}]\n", 4},
		{"step", header + "steps:\n  - id: s\n    operation: GET /a\n    origin: declared\n", 7},
		{"assertion", header + "steps:\n  - id: s\n    operation: GET /a\n    assert:\n      - status: 200\n        origin: declared\n", 9},
		{"request", header + "steps:\n  - id: s\n    operation: GET /a\n    request:\n      origin: declared\n", 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Decode("f.yaml", []byte(tt.text))
			var decodeErr *DecodeError
			if !errors.As(err, &decodeErr) {
				t.Fatalf("err = %v", err)
			}
			p := decodeErr.Problems[0]
			if p.Line != tt.line || p.Column == 0 || !strings.Contains(p.Message, `unknown key "origin"`) {
				t.Errorf("problem = %+v, want line %d", p, tt.line)
			}
		})
	}
}

func TestDecodeRejects(t *testing.T) {
	step := header + "steps:\n  - id: s\n    operation: GET /a\n"
	tests := []struct{ name, text, want string }{
		{"syntax", "a: [\n", "f.yaml:1:"},
		{"duplicate key", step + "    id: t\n", "f.yaml:7:"},
		{"two documents", step + "---\nid: b\n", "exactly one"},
		{"empty", "# nothing\n", "exactly one"},
		{"alias bomb", "a: &a [x, x]\nb: &b [*a, *a]\n", "aliases"},
		{"tag", step + "    condition: !!str success\n", "tags"},
		{"deep flow", step + "    request: {body: " + strings.Repeat("[", 200000), "too deeply"},
		{"deep block", "a:\n " + strings.Repeat("- ", 200000) + "x\n", "too deeply"},
		{"too large", step + "# " + strings.Repeat("x", MaxFileSize), "larger than"},
		{"infinity", step + "    request: {body: .inf}\n", "not allowed"},
		{"huge exponent", step + "    request: {body: 1e999999}\n", "out of range"},
		{"two subjects", step + "    assert:\n      - {status: 200, body: a}\n", "exactly one of"},
		{"wrong type", step + "    assert:\n      - status: abc\n", "f.yaml:8:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Decode("f.yaml", []byte(tt.text))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}
