package testapi

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/BrayanGuerreroXD/api-witness/schemas"
)

func scenarioSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	data, err := schemas.FS.ReadFile(schemas.ScenarioV1)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(schemas.ScenarioV1, doc); err != nil {
		t.Fatal(err)
	}
	schema, err := compiler.Compile(schemas.ScenarioV1)
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

func TestAC_SC_3_ScenariosMatchSchemaAndExpectations(t *testing.T) {
	schema := scenarioSchema(t)
	for folder, fixture := range map[string]string{
		"users-mvc":     "spring/users-mvc",
		"fastapi-users": "fastapi/users-api",
	} {
		t.Run(folder, func(t *testing.T) {
			dir := filepath.Join(testdataDir, "scenarios", folder)
			checkScenarios(t, schema, dir, loadExpectation(t, fixture))
		})
	}
}

// checkScenarios validates the scenarios of one folder against the schema and
// against the facts their assertions cite.
func checkScenarios(t *testing.T, schema *jsonschema.Schema, dir string, expected expectation) {
	t.Helper()
	facts := map[string]expectedFact{}
	for _, f := range expected.Facts {
		facts[f.ID] = f
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.scenario.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 4 {
		t.Fatalf("found %d scenarios, want 4", len(files))
	}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			converted, err := yaml.YAMLToJSON(data)
			if err != nil {
				t.Fatal(err)
			}
			doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(converted))
			if err != nil {
				t.Fatal(err)
			}
			if err := schema.Validate(doc); err != nil {
				t.Fatal(err)
			}
			var scenario struct {
				ID    string `json:"id"`
				Steps []struct {
					ID        string           `json:"id"`
					Operation string           `json:"operation"`
					Condition string           `json:"condition"`
					Assert    []map[string]any `json:"assert"`
				} `json:"steps"`
			}
			if err := json.Unmarshal(converted, &scenario); err != nil {
				t.Fatal(err)
			}
			if scenario.ID+".scenario.yaml" != filepath.Base(file) {
				t.Errorf("id %q does not name the file", scenario.ID)
			}
			for _, step := range scenario.Steps {
				if !slices.Contains(expected.Operations, step.Operation) {
					t.Errorf("%s: unknown operation %q", step.ID, step.Operation)
				}
				for _, a := range step.Assert {
					id, _ := a["evidence"].(string)
					fact, ok := facts[id]
					if !ok || strings.TrimSpace(id) == "" {
						t.Errorf("%s: evidence %q is not an expected fact", step.ID, id)
						continue
					}
					if !matches(a, step.Operation, step.Condition, fact) {
						t.Errorf("%s: assertion %v does not match %s", step.ID, a, id)
					}
				}
			}
		})
	}
}
