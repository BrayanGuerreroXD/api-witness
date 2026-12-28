package core

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/project"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/schemas"
)

// factsOf analyses a fixture with the shipped packs.
func factsOf(t *testing.T, fixture string) knowledge.Extraction {
	t.Helper()
	registry, err := DefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	root, err := project.NewRoot(filepath.Join("..", "..", "..", "testdata", filepath.FromSlash(fixture)))
	if err != nil {
		t.Fatal(err)
	}
	index, err := reader.Build(context.Background(), root, reader.Options{Languages: registry.Languages()}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	out, err := registry.Analyze(context.Background(), index)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func factsSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	data, err := schemas.FS.ReadFile(schemas.FactsV1)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(schemas.FactsV1, doc); err != nil {
		t.Fatal(err)
	}
	compiled, err := compiler.Compile(schemas.FactsV1)
	if err != nil {
		t.Fatal(err)
	}
	return compiled
}

// TestAC_RD_9_TheModelIsUnchanged pins the fields of the neutral types, and
// checks that both frameworks fit the published schema of the model.
func TestAC_RD_9_TheModelIsUnchanged(t *testing.T) {
	fields := func(v any) string {
		var names []string
		for i := range reflect.TypeOf(v).NumField() {
			names = append(names, reflect.TypeOf(v).Field(i).Name)
		}
		return strings.Join(names, " ")
	}
	for _, tt := range []struct{ got, want string }{
		{fields(knowledge.Fact{}), "ID Kind Operation Subject Value Evidence ProposedBy Observation Stale Conflicts"},
		{fields(knowledge.Value{}), "Method Path Location Name Type Rule Args Enum Required Nullable Condition Status Schema From To Scheme"},
		{fields(knowledge.Evidence{}), "Type Source Parts Rule Contract Trace"},
		{fields(knowledge.Gap{}), "ID Reason Operation Symbol Message Source Candidates Blocks"},
	} {
		if tt.got != tt.want {
			t.Errorf("fields %q, want %q", tt.got, tt.want)
		}
	}
	schema := factsSchema(t)
	for _, fixture := range []string{"spring/users-mvc", "fastapi/users-api"} {
		data, err := json.Marshal(factsOf(t, fixture))
		if err != nil {
			t.Fatal(err)
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(doc); err != nil {
			t.Errorf("%s: %v", fixture, err)
		}
	}
}

// shape is what a consumer of a fact relies on.
func shape(t *testing.T, f knowledge.Fact) string {
	t.Helper()
	data, err := json.Marshal(f.Value)
	if err != nil {
		t.Fatal(err)
	}
	var value map[string]any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	var evidence []string
	for _, e := range f.Evidence {
		evidence = append(evidence, string(e.Type))
	}
	return strings.Join([]string{string(f.Kind), f.Operation, string(f.Origin()),
		strings.Join(slices.Sorted(maps.Keys(value)), ","), strings.Join(evidence, ",")}, " | ")
}

// TestAC_KM_7_BothFrameworksStateTheSameBehaviourAlike compares the facts of
// the two "users" projects, which behave the same.
func TestAC_KM_7_BothFrameworksStateTheSameBehaviourAlike(t *testing.T) {
	byID := func(fixture string) map[string]knowledge.Fact {
		out := map[string]knowledge.Fact{}
		for _, f := range factsOf(t, fixture).Facts {
			out[f.ID] = f
		}
		return out
	}
	spring, python := byID("spring/users-mvc"), byID("fastapi/users-api")
	const create = "POST /api/users"
	same := []string{
		"operation:" + create,
		"parameter:" + create + ":body",
		"parameter:GET /api/users/{id}:path.id",
		"outcome:" + create + ":success:201",
		"outcome:GET /api/users/{id}:not_found:404",
		"response_schema:" + create + ":success",
		"schema_field:CreateUserRequest.email",
		"constraint:CreateUserRequest.email:email",
		"constraint:CreateUserRequest.role:enum",
		"call:UserService.delete:UserRepository.delete",
	}
	pairs := map[string]string{
		// What differs is the status and the name of the exception.
		"outcome:" + create + ":invalid_input:400":                     "outcome:" + create + ":invalid_input:422",
		"outcome:" + create + ":exception:DuplicateEmailException:409": "outcome:" + create + ":exception:DuplicateEmailError:409",
	}
	for _, id := range same {
		pairs[id] = id
	}
	for _, left := range slices.Sorted(maps.Keys(pairs)) {
		a, inSpring := spring[left]
		b, inPython := python[pairs[left]]
		if !inSpring || !inPython {
			t.Errorf("%s: spring %v, fastapi %v", left, inSpring, inPython)
			continue
		}
		if x, y := shape(t, a), shape(t, b); x != y {
			t.Errorf("%s:\n  spring  %s\n  fastapi %s", left, x, y)
		}
	}
}
