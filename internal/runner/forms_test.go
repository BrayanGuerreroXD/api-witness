package runner

import (
	"context"
	"crypto/rand"
	"net/http"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

// every uses each form of extraction source, body path and type that the
// validator accepts.
const every = `schema: apiwitness.scenario/v1
id: every-form
name: Every form
vars:
  tag: "{{$uuid}}"
steps:
  - id: list
    operation: GET /things
    request:
      query: { tag: "{{tag}}", who: "{{env.who}}", at: "{{$timestamp}}", n: "{{$randomInt}}", to: "{{$randomEmail}}" }
    extract:
      code: status
      kind: header.X-Kind
      first: body[0].id
      dotted: body.[0].id
      deep: body[0].grid[1][0]
      name: body[0].owner.name
    assert:
      - status: 200
      - body: "[0]"
        type: object
      - body: "[0]"
        type: map
      - body: "[0].grid"
        type: array
      - body: "[0].grid"
        type: array<array<integer>>
      - body: "[0].labels"
        type: map<string>
      - body: "[0].owner"
        type: ref:Owner
      - body: "[0].id"
        type: uuid
      - body: "[0].day"
        type: date
      - body: "[0].at"
        type: datetime
      - body: "[0].count"
        type: integer
      - body: "[0].count"
        type: number
      - body: "[0].ok"
        type: boolean
      - body: "[0].owner.name"
        type: string
      - body: "[0].owner.name"
        type: binary
      - body: "[0].ok"
        type: unknown
      - body: "[0].missing"
        exists: false
      - body: "[0].count"
        in: [1, 2]
      - body: "[0].owner.name"
        equals: "{{env.who}}"
      - header: X-Kind
        exists: true
      - header: X-Kind
        equals: list
      - max_ms: 60000
  - id: use
    operation: GET /things/{id}
    request:
      path: { id: "{{first}}" }
      headers: { X-Trace: "{{code}}-{{kind}}-{{dotted}}-{{deep}}-{{name}}" }
    assert:
      - status: 200
`

func TestEveryValidatedFormRuns(t *testing.T) {
	const id = "123e4567-e89b-12d3-a456-426614174000"
	list := `[{"id":"` + id + `","grid":[[1],[2]],"labels":{"a":"b"},"owner":{"name":"ana"},` +
		`"day":"2030-01-01","at":"2030-01-01T00:00:00Z","count":1,"ok":true}]`
	target := server(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/things" {
			w.Header().Set("X-Kind", "list")
			respond(w, 200, list)
			return
		}
		respond(w, 200, `{}`)
	})
	doc, err := scenario.Decode("every", []byte(every))
	if err != nil {
		t.Fatal(err)
	}
	var operations []knowledge.Fact
	for _, path := range []string{"/things", "/things/{id}"} {
		value := knowledge.Value{Method: "GET", Path: path}
		operations = append(operations, knowledge.Fact{Kind: knowledge.KindOperation, Value: value,
			ID: knowledge.FactID(knowledge.KindOperation, "", "", value)})
	}
	for _, name := range []string{"at", "n", "tag", "to", "who"} {
		value := knowledge.Value{Location: "query", Name: name, Type: "string"}
		operations = append(operations, knowledge.Fact{Kind: knowledge.KindParameter, Operation: "GET /things", Value: value,
			ID: knowledge.FactID(knowledge.KindParameter, "GET /things", "", value)})
	}
	if report := doc.Validate(scenario.NewFacts(operations)); !report.Valid {
		t.Fatalf("the validator refuses a form: %+v", report.Issues)
	}
	resolver := scenario.NewResolver(map[string]string{"who": "ana"}, time.Now, rand.Reader)
	if err := resolver.Define(doc.Scenario.Vars); err != nil {
		t.Fatal(err)
	}
	in := input(t, target.URL, `[]`)
	in.Scenario, in.Resolver, in.RunID = doc.Scenario, resolver, "run-chosen"
	out, err := New(Options{}).Run(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if out.ID != "run-chosen" {
		t.Errorf("run id = %q", out.ID)
	}
	for _, step := range out.Steps {
		if step.State != StatePassed {
			t.Errorf("step %s: %s %s %+v", step.StepID, step.State, step.Message, step.Assertions)
		}
	}
}

func TestEmptyEnvironmentValueIsMissing(t *testing.T) {
	in := input(t, "http://127.0.0.1:1", `[{"id":"a","operation":"GET /a","request":{"query":{"k":"{{env.key}}"}}}]`)
	in.Resolver = scenario.NewResolver(map[string]string{"key": ""}, time.Now, rand.Reader)
	if got := run(t, Options{}, in).Steps[0].State; got != StateSkipped {
		t.Errorf("state = %s, want skipped", got)
	}
}
