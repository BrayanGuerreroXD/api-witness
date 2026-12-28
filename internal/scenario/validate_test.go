package scenario

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

const (
	createOp = "POST /api/users"
	readOp   = "GET /api/users/{id}"
)

func yes() *bool { v := true; return &v }

func fact(kind knowledge.FactKind, operation, subject string, value knowledge.Value) knowledge.Fact {
	return knowledge.Fact{
		ID: knowledge.FactID(kind, operation, subject, value), Kind: kind,
		Operation: operation, Subject: subject, Value: value,
		Evidence: []knowledge.Evidence{{Type: knowledge.EvidenceSource, Source: &knowledge.SourceRef{Path: "a"}}},
	}
}

// userFacts is a small API built by hand.
func userFacts() []knowledge.Fact {
	operation := func(method, path string) knowledge.Fact {
		op := knowledge.OperationID(method, path)
		return fact(knowledge.KindOperation, op, "", knowledge.Value{Method: method, Path: path})
	}
	field := func(subject, typ string, required bool) knowledge.Fact {
		return fact(knowledge.KindSchemaField, "", subject, knowledge.Value{Type: typ, Required: &required})
	}
	rule := func(subject, name string, args map[string]string, enum ...string) knowledge.Fact {
		return fact(knowledge.KindConstraint, "", subject, knowledge.Value{Rule: name, Args: args, Enum: enum})
	}
	outcome := func(op string, c knowledge.Condition, status int) knowledge.Fact {
		return fact(knowledge.KindOutcome, op, "", knowledge.Value{Condition: c, Status: status})
	}
	return []knowledge.Fact{
		operation("POST", "/api/users"), operation("GET", "/api/users/{id}"), operation("DELETE", "/api/users/{id}"),
		fact(knowledge.KindParameter, createOp, "body.request",
			knowledge.Value{Location: "body", Name: "request", Schema: "CreateUser", Required: yes()}),
		fact(knowledge.KindParameter, readOp, "path.id",
			knowledge.Value{Location: "path", Name: "id", Type: "integer", Required: yes()}),
		fact(knowledge.KindParameter, readOp, "query.fields", knowledge.Value{Location: "query", Name: "fields", Type: "string"}),
		field("CreateUser.name", "string", true),
		field("CreateUser.email", "string", true),
		field("CreateUser.age", "integer", false),
		rule("CreateUser.name", "not_blank", nil),
		rule("CreateUser.email", "email", nil),
		rule("CreateUser.age", "min", map[string]string{"value": "18"}),
		outcome(createOp, knowledge.ConditionSuccess, 201),
		outcome(createOp, knowledge.ConditionInvalidInput, 400),
		fact(knowledge.KindResponseSchema, createOp, "", knowledge.Value{Condition: knowledge.ConditionSuccess, Schema: "User"}),
		field("User.id", "integer", true),
		field("User.role", "string", true),
		field("User.tags", "array<ref:Tag>", false),
		field("Tag.name", "string", true),
		rule("User.role", "enum", nil, "admin", "member"),
	}
}

func oneStep(t *testing.T, step string) Report {
	t.Helper()
	text := header + "steps:\n  - id: s\n" + step
	doc, err := Decode("f.yaml", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return doc.Validate(NewFacts(userFacts()))
}

func issues(r Report, severity string) []string {
	var out []string
	for _, i := range r.Issues {
		if i.Severity == severity {
			out = append(out, i.Code+": "+i.Message)
		}
	}
	return out
}

const create = `    operation: POST /api/users
    request:
      body: {name: Ana, email: "{{$randomEmail}}"}
    assert:
`

func TestAC_SC_1_SpecExampleValidates(t *testing.T) {
	doc, err := Decode("f.yaml", []byte(specExample))
	if err != nil {
		t.Fatal(err)
	}
	r := doc.Validate(NewFacts(userFacts()))
	if !r.Valid {
		t.Fatalf("issues: %+v", r.Issues)
	}
	want := []knowledge.Label{knowledge.LabelDeclared, knowledge.LabelDeclared, knowledge.LabelNeedsReview}
	for i, label := range want {
		if r.Labels[i].Label != label {
			t.Errorf("label %d = %s, want %s", i, r.Labels[i].Label, label)
		}
	}
}

func TestAC_SC_2_CitingTheWrongKindIsRejected(t *testing.T) {
	cited := knowledge.FactID(knowledge.KindSchemaField, "", "CreateUser.email", knowledge.Value{})
	r := oneStep(t, create+"      - status: 409\n        evidence: \""+cited+"\"\n")
	if r.Valid || len(r.Issues) != 1 || r.Issues[0].Code != CodeMismatch || r.Issues[0].Line != 11 {
		t.Fatalf("issues: %+v", r.Issues)
	}
	if m := r.Issues[0].Message; !strings.Contains(m, "needs an outcome fact") || !strings.Contains(m, "schema_field") {
		t.Errorf("message = %s", m)
	}
	if r.Labels[0].Label != knowledge.LabelNeedsReview {
		t.Errorf("label = %s", r.Labels[0].Label)
	}
}

func TestAC_SC_3_EvidenceTable(t *testing.T) {
	const (
		ok201    = "outcome:POST /api/users:success:201"
		bad400   = "outcome:POST /api/users:invalid_input:400"
		response = "response_schema:POST /api/users:success"
		id       = "schema_field:User.id"
		role     = "schema_field:User.role"
		enum     = "constraint:User.role:enum"
	)
	cite := func(assertion, fact string) string { return "{" + assertion + ", evidence: \"" + fact + "\"}" }
	tests := []struct {
		name, assertion string
		label           knowledge.Label
		code            string // of the expected error
	}{
		{"status matches", cite("status: 201", ok201), knowledge.LabelDeclared, ""},
		{"status differs", cite("status: 200", ok201), "", CodeMismatch},
		{"status of another condition", cite("status: 400", bad400), "", CodeMismatch},
		{"exists from response", cite("body: id, exists: true", response), knowledge.LabelDeclared, ""},
		{"exists from field", cite("body: id, exists: true", id), knowledge.LabelDeclared, ""},
		{"exists nested", cite(`body: "tags[0].name", exists: true`, "schema_field:Tag.name"), knowledge.LabelDeclared, ""},
		{"path not in response", cite("body: nope, exists: true", response), "", CodeMismatch},
		{"field of another path", cite("body: id, exists: true", role), "", CodeMismatch},
		{"absence is not backed", cite("body: id, exists: false", response), "", CodeMismatch},
		{"type matches", cite("body: id, type: integer", id), knowledge.LabelDeclared, ""},
		{"array family", cite("body: tags, type: array", response), knowledge.LabelDeclared, ""},
		{"type differs", cite("body: id, type: string", id), "", CodeMismatch},
		{"in matches", cite("body: role, in: [member, admin]", enum), knowledge.LabelDeclared, ""},
		{"in differs", cite("body: role, in: [admin]", enum), "", CodeMismatch},
		{"in needs enum", cite("body: role, in: [admin, member]", role), "", CodeMismatch},
		{"equals uncited", "{body: id, equals: 1}", knowledge.LabelNeedsReview, ""},
		{"equals cited", cite("body: id, equals: 1", id), "", CodeMismatch},
		{"header uncited", "{header: Location, exists: true}", knowledge.LabelNeedsReview, ""},
		{"header cited", cite("header: Location, exists: true", ok201), "", CodeMismatch},
		{"max_ms uncited", "{max_ms: 500}", knowledge.LabelUserLimit, ""},
		{"max_ms cited", cite("max_ms: 500", ok201), "", CodeMismatch},
		{"unknown fact", cite("status: 201", "outcome:none"), "", CodeUnknownFact},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := oneStep(t, create+"      - "+tt.assertion+"\n")
			if tt.code != "" {
				if r.Valid || len(r.Issues) != 1 || r.Issues[0].Code != tt.code || r.Labels[0].Label != knowledge.LabelNeedsReview {
					t.Fatalf("want error %s, got %+v", tt.code, r.Issues)
				}
				return
			}
			if !r.Valid || r.Labels[0].Label != tt.label {
				t.Errorf("label = %s, issues %+v", r.Labels[0].Label, r.Issues)
			}
		})
	}
}

func TestMatchingFactIsSuggested(t *testing.T) {
	for assertion, want := range map[string]string{
		"{status: 201}":                     "outcome:POST /api/users:success:201",
		"{body: id, exists: true}":          "schema_field:User.id",
		"{body: role, in: [admin, member]}": "constraint:User.role:enum",
	} {
		r := oneStep(t, create+"      - "+assertion+"\n")
		if !r.Valid || len(r.Issues) != 1 || r.Issues[0].Suggestion != want || r.Labels[0].Label != knowledge.LabelNeedsReview {
			t.Errorf("%s: %+v", assertion, r.Issues)
		}
	}
}

func TestBackedAssertionTakesTheOriginOfItsFact(t *testing.T) {
	facts := userFacts()
	for i := range facts {
		facts[i].Evidence, facts[i].ProposedBy = nil, "agent"
	}
	s := Scenario{Steps: []Step{{ID: "s", Operation: createOp, Condition: knowledge.ConditionInvalidInput,
		Assert: []Assertion{{Status: new(int), Evidence: "outcome:POST /api/users:invalid_input:400"}}}}}
	*s.Steps[0].Assert[0].Status = 400
	r := Validate(s, NewFacts(facts))
	if r.Labels[0].Label != knowledge.LabelNeedsReview || !r.Valid {
		t.Errorf("%+v", r)
	}
}

func TestStructureAndRequestValues(t *testing.T) {
	post := func(body string) string {
		return "    operation: POST /api/users\n    request:\n      body: " + body + "\n"
	}
	tests := []struct{ name, step, errorCode string }{
		{"unknown operation", "    operation: GET /nope\n", CodeUnknownOperation},
		{"undefined variable", "    operation: GET /api/users/{id}\n    request: {path: {id: \"{{userId}}\"}}\n", CodeUndefined},
		{"use before definition", "    operation: GET /api/users/{id}\n    request: {path: {id: \"{{userId}}\"}}\n    extract: {userId: body.id}\n", CodeUndefined},
		{"unknown generator", post(`{name: "{{$nope}}", email: a@b.com}`), CodeUnknownGenerator},
		{"missing path value", "    operation: GET /api/users/{id}\n", CodePathParameter},
		{"extra path value", "    operation: GET /api/users/{id}\n    request: {path: {id: 1, x: 2}}\n", CodePathParameter},
		{"unknown query", "    operation: GET /api/users/{id}\n    request: {path: {id: 1}, query: {page: 1}}\n", CodeUnknownField},
		{"unknown field", post("{name: A, email: a@b.com, nick: x}"), CodeUnknownField},
		{"blank", post(`{name: " ", email: a@b.com}`), CodeConstraint},
		{"not an email", post("{name: A, email: nope}"), CodeConstraint},
		{"below minimum", post("{name: A, email: a@b.com, age: 3}"), CodeConstraint},
		{"missing field", post("{name: A}"), CodeConstraint},
		{"missing body", "    operation: POST /api/users\n", CodeConstraint},
		{"blank as invalid input", post(`{name: ""}`) + "    condition: invalid_input\n", ""},
		{"bad extract", "    operation: GET /api/users/{id}\n    request: {path: {id: 1}}\n    extract: {x: \"cookie\"}\n", CodeInvalidPath},
		{"env and generator", post(`{name: "{{env.who}}", email: "{{$randomEmail}}", age: 18}`), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := oneStep(t, tt.step)
			got := issues(r, SeverityError)
			if tt.errorCode == "" && len(got) != 0 || tt.errorCode != "" && (len(got) == 0 || !strings.HasPrefix(got[0], tt.errorCode)) {
				t.Errorf("errors = %v, want %q", got, tt.errorCode)
			}
		})
	}
}

func TestVarsDuplicateStepsAndSecrets(t *testing.T) {
	doc, err := Decode("f.yaml", []byte(header+`vars: {email: "{{$randomEmail}}"}
steps:
  - {id: s, operation: POST /api/users, request: {body: {name: A, email: "{{email}}"}, headers: {Authorization: Bearer x}}, extract: {userId: body.id}}
  - {id: s, operation: "GET /api/users/{id}", request: {path: {id: "{{userId}}"}}}
`))
	if err != nil {
		t.Fatal(err)
	}
	r := doc.Validate(NewFacts(userFacts()))
	if got := issues(r, SeverityError); len(got) != 1 || !strings.HasPrefix(got[0], CodeDuplicateStep) {
		t.Errorf("errors = %v", got)
	}
	if got := issues(r, SeverityWarning); len(got) != 1 || !strings.HasPrefix(got[0], CodeSecret) {
		t.Errorf("warnings = %v", got)
	}
}

func TestBreaks(t *testing.T) {
	number := func(s string) json.Number { return json.Number(s) }
	tests := []struct {
		rule   string
		args   map[string]string
		value  any
		broken bool
	}{
		{"not_null", nil, nil, true},
		{"not_empty", nil, []any{}, true},
		{"size", map[string]string{"min": "2", "max": "3"}, "abcd", true},
		{"size", map[string]string{"min": "2"}, "éé", false},
		{"max_length", map[string]string{"value": "1"}, "ab", true},
		{"max", map[string]string{"value": "9007199254740992"}, number("9007199254740993"), true},
		{"positive", nil, number("0"), true},
		{"positive_or_zero", nil, number("0"), false},
		{"pattern", map[string]string{"regexp": "[a-z]+"}, "A1", true},
		{"pattern", map[string]string{"regexp": "(?<=x)y"}, "A1", false},
		{"custom", nil, "anything", false},
		{"email", nil, nil, false},
	}
	for _, tt := range tests {
		got := breaks(tt.value, knowledge.Value{Rule: tt.rule, Args: tt.args})
		if (got != "") != tt.broken {
			t.Errorf("%s %v: %q", tt.rule, tt.value, got)
		}
	}
}
