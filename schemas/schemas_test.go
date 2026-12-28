package schemas_test

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
	"github.com/BrayanGuerreroXD/api-witness/schemas"
	"github.com/goccy/go-yaml"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

func compile(t *testing.T, name string) *jsonschema.Schema {
	t.Helper()
	data, err := schemas.FS.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(name, doc); err != nil {
		t.Fatal(err)
	}
	schema, err := compiler.Compile(name)
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

// validate checks a YAML or JSON document against a schema.
func validate(t *testing.T, schema *jsonschema.Schema, document []byte) error {
	t.Helper()
	data, err := yaml.YAMLToJSON(document)
	if err != nil {
		t.Fatal(err)
	}
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return schema.Validate(value)
}

func factsDocument(t *testing.T) []byte {
	t.Helper()
	ref := knowledge.SourceRef{Path: "A.java", StartLine: 1, EndLine: 1, Symbol: "A.b", Hash: knowledge.HashSnippet("x")}
	required := true
	value := knowledge.Value{
		Condition: knowledge.ConditionInvalidInput, Status: 400, Type: "array<ref:User>",
		Required: &required, Args: map[string]string{"min": "1"},
	}
	document := knowledge.Extraction{
		Frameworks: []knowledge.Framework{{Name: "f", Version: "1", Evidence: ref}},
		Facts: []knowledge.Fact{{
			ID: "outcome:POST /a:invalid_input:400", Kind: knowledge.KindOutcome, Operation: "POST /a", Value: value,
			Evidence: []knowledge.Evidence{
				{Type: knowledge.EvidenceSource, Source: &ref, Parts: []knowledge.SourceRef{ref}},
				{Type: knowledge.EvidenceRule, Rule: &knowledge.RuleRef{ID: "r", Framework: "f"}},
				{Type: knowledge.EvidenceContract, Contract: &knowledge.ContractRef{Path: "p", Pointer: "/", Hash: "h"}},
				{Type: knowledge.EvidenceTrace, Trace: &knowledge.TraceRef{
					ID: "t", Agent: "a", Model: "m", Citations: []knowledge.SourceRef{ref},
				}},
			},
			Observation: &knowledge.Observation{
				Result: knowledge.ResultConfirmed, RunID: "r1", StepID: "s", Environment: "local", At: time.Unix(1, 0).UTC(),
			},
			Stale: true, Conflicts: []string{"other"},
		}, {ID: "call:a:b", Kind: knowledge.KindCall, ProposedBy: "agent:x"}},
		Gaps: []knowledge.Gap{{ID: "gap-1", Reason: knowledge.GapParseError, Message: "m", Source: ref}, {
			ID: "gap-2", Reason: knowledge.GapDynamicRoute, Message: "m", Candidates: []knowledge.SourceRef{ref},
		}},
	}
	if err := document.Facts[0].Validate(); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := knowledge.DecodeExtraction(data); err != nil {
		t.Fatal(err)
	}
	return data
}

func TestSchemasAcceptTheExamples(t *testing.T) {
	tests := []struct {
		schema   string
		document []byte
	}{
		{schemas.ScenarioV1, []byte(scenarioExample)},
		{schemas.TraceV1, []byte(traceExample)},
		{schemas.FactsV1, factsDocument(t)},
		{schemas.FactsV1, []byte(`{}`)},
	}
	for _, tt := range tests {
		if err := validate(t, compile(t, tt.schema), tt.document); err != nil {
			t.Errorf("%s: %v", tt.schema, err)
		}
	}
}

func TestAC_KM_2_SchemasRejectAnOrigin(t *testing.T) {
	tests := []struct{ name, schema, document string }{
		{"facts root", schemas.FactsV1, `{"origin": "declared"}`},
		{"fact", schemas.FactsV1, `{"facts": [{"id":"a","kind":"call","value":{},"proposed_by":"x","origin":"declared"}]}`},
		{"value", schemas.FactsV1, `{"facts": [{"id":"a","kind":"call","value":{"origin":"declared"},"proposed_by":"x"}]}`},
		{"trace root", schemas.TraceV1, "origin: declared\n" + traceExample},
		{"trace conclusion", schemas.TraceV1, `{gap_id: g, conclusion: {kind: call, operation: o, origin: declared},
			steps: [{from: a, to: b, relation: calls, cite: {path: p, lines: [1, 1], quote: q}}]}`},
		{"scenario root", schemas.ScenarioV1, "origin: declared\n" + scenarioExample},
		{"scenario step", schemas.ScenarioV1, scenarioExample + "    origin: declared\n"},
		{"scenario assertion", schemas.ScenarioV1, `{schema: apiwitness.scenario/v1, id: a, name: n,
			steps: [{id: s, operation: GET /a, assert: [{status: 200, origin: declared}]}]}`},
	}
	for _, tt := range tests {
		if validate(t, compile(t, tt.schema), []byte(tt.document)) == nil {
			t.Errorf("%s: accepted", tt.name)
		}
	}
}

func TestScenarioSchemaAssertions(t *testing.T) {
	schema := compile(t, schemas.ScenarioV1)
	tests := []struct {
		assertion string
		ok        bool
	}{
		{`{body: a, equals: null}`, true},
		{`{body: a, in: [x, y]}`, true},
		{`{body: a, type: "array<string>"}`, true},
		{`{header: Location, exists: true}`, true},
		{`{max_ms: 500}`, true},
		{`{body: a}`, false},
		{`{status: 200, body: a}`, false},
		{`{evidence: x}`, false},
		{`{status: "200"}`, false},
	}
	for _, tt := range tests {
		document := "{schema: apiwitness.scenario/v1, id: a, name: n, steps: [{id: s, operation: GET /a, assert: [" +
			tt.assertion + "]}]}"
		if err := validate(t, schema, []byte(document)); (err == nil) != tt.ok {
			t.Errorf("%s: err = %v", tt.assertion, err)
		}
	}
}

func TestScenarioTypesReadTheExample(t *testing.T) {
	var s scenario.Scenario
	if err := yaml.UnmarshalWithOptions([]byte(scenarioExample), &s, yaml.Strict()); err != nil {
		t.Fatal(err)
	}
	if s.Schema != scenario.SchemaV1 || len(s.Steps) != 3 || !s.Steps[2].Always ||
		*s.Steps[0].Assert[0].Status != 201 || !*s.Steps[0].Assert[1].Exists ||
		s.Steps[1].Request.Path["id"] != "{{userId}}" || s.Steps[0].Extract["userId"] != "body.id" {
		t.Errorf("unexpected scenario: %+v", s)
	}
}
