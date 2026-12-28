package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

func compileSchema(t *testing.T, name string) *jsonschema.Schema {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "schemas", "cli", name+".v1.json"))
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

func TestAC_CL_2_ReadCommandsMatchTheirSchema(t *testing.T) {
	tests := []struct {
		schema string
		args   []string
	}{
		{"ops", []string{"ops"}},
		{"show", []string{"show", "POST", "/api/users"}},
		{"gaps", []string{"gaps"}},
		{"scenario-list", []string{"scenario", "list"}},
		{"scenario-validate", []string{"scenario", "validate", "create-user"}},
		{"config-get", []string{"config", "get", "scenarios-dir"}},
		{"config-list", []string{"config", "list"}},
		{"env-list", []string{"env", "list"}},
		{"doctor", []string{"doctor"}},
	}
	for _, tt := range tests {
		t.Run(tt.schema, func(t *testing.T) {
			got := newFake().do(t, invocation{args: append(tt.args, "--json")})
			if got.code != ExitOK || got.stderr != "" {
				t.Fatalf("%+v", got)
			}
			var document struct {
				Version int             `json:"version"`
				Data    json.RawMessage `json:"data"`
			}
			if err := json.Unmarshal([]byte(got.stdout), &document); err != nil || document.Version != 1 {
				t.Fatalf("document %q: %v", got.stdout, err)
			}
			value, err := jsonschema.UnmarshalJSON(bytes.NewReader(document.Data))
			if err != nil {
				t.Fatal(err)
			}
			if err := compileSchema(t, tt.schema).Validate(value); err != nil {
				t.Errorf("%v\n%s", err, document.Data)
			}
		})
	}
}

func TestTextOutput(t *testing.T) {
	tests := []struct {
		args []string
		want []string
	}{
		{[]string{"ops"}, []string{"METHOD", "POST", "1 operation, 2 gaps in the project"}},
		{[]string{"show", "POST /api/users"}, []string{"[Declared] name", "evidence: src/Users.java:12", "at: src/Users.java:7", "1 gap"}},
		{[]string{"gaps"}, []string{"dynamic_route", "1 gap, 1 operation in the project"}},
		{[]string{"scenario", "list"}, []string{"Folder: /old (from default)", "Ready", "1 scenario"}},
		{[]string{"scenario", "validate", "create-user"}, []string{"Valid", "[Declared] step create assertion 1"}},
		{[]string{"scenario", "new", "Create user"}, []string{"Created create-user", "File: create-user.yaml"}},
		{[]string{"scenario", "new", "Create user", "--print"}, []string{"name: Create user"}},
		{[]string{"config", "list"}, []string{"scenarios-dir", "/old", "default"}},
		{[]string{"env", "list"}, []string{"local", "bearer", "env:TOKEN"}},
		{[]string{"env", "remove", "local"}, []string{"Removed local"}},
		{[]string{"export", "postman", "create-user", "--out", "c.json"}, []string{"Wrote ", "c.json"}},
		{[]string{"doctor"}, []string{"ApiWitness dev", "OK", "database"}},
	}
	for _, tt := range tests {
		got := newFake().do(t, invocation{args: tt.args})
		if got.code != ExitOK || got.stderr != "" || strings.Contains(got.stdout, "\x1b") {
			t.Errorf("%v: %+v", tt.args, got)
		}
		for _, want := range tt.want {
			if !strings.Contains(got.stdout, want) {
				t.Errorf("%v: %q lacks %q", tt.args, got.stdout, want)
			}
		}
	}
}

func TestProgressStaysOutOfResults(t *testing.T) {
	got := newFake().do(t, invocation{args: []string{"analyze"}})
	if got.code != ExitOK || !strings.Contains(got.stderr, "reading 1/2") || strings.Contains(got.stdout, "reading") {
		t.Errorf("%+v", got)
	}
	got = newFake().do(t, invocation{args: []string{"analyze", "--json"}})
	if got.stderr != "" || !json.Valid([]byte(got.stdout)) {
		t.Errorf("%+v", got)
	}
}

func TestEscapeSequencesAreNeutralised(t *testing.T) {
	const hostile = "a\x1b[31mb\x1b]0;title\x07c\u009bd\u202ee\rf"
	for _, args := range [][]string{{"gaps"}, {"gaps", "--json"}, {"show", "x"}} {
		f := newFake()
		f.gapMessage = hostile
		got := f.do(t, invocation{args: args})
		if got.code != ExitOK || strings.ContainsAny(got.stdout, "\x1b\x07\u009b\u202e\r") {
			t.Errorf("%v: %q", args, got.stdout)
		}
	}
	if got := cleanBlock("a\x1b\n\tb"); got != "a<U+001B>\n\tb" {
		t.Errorf("cleanBlock = %q", got)
	}
}

func TestColourNeedsATerminalWithoutNoColor(t *testing.T) {
	tests := []struct {
		terminal bool
		noColor  string
		want     bool
	}{{true, "", true}, {true, "1", false}, {false, "", false}}
	for _, tt := range tests {
		if got := useColour(tt.terminal, func(string) string { return tt.noColor }); got != tt.want {
			t.Errorf("%+v: %v", tt, got)
		}
	}
}

// An operation without gaps keeps both the count and an empty list.
func TestAC_CL_2_ShowWithoutGaps(t *testing.T) {
	f := newFake()
	view, err := f.GetOperation(t.Context(), app.OperationRequest{})
	if err != nil {
		t.Fatal(err)
	}
	view.GapDetails = []app.GapView{}
	data, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"gaps":1`, `"gap_details":[]`} {
		if !bytes.Contains(data, []byte(want)) {
			t.Errorf("missing %s in %s", want, data)
		}
	}
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if err := compileSchema(t, "show").Validate(value); err != nil {
		t.Errorf("%v\n%s", err, data)
	}
}

// validateData checks the data of a --json document against its schema.
func validateData(t *testing.T, name, stdout string) {
	t.Helper()
	var document struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &document); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(document.Data))
	if err != nil {
		t.Fatal(err)
	}
	if err := compileSchema(t, name).Validate(value); err != nil {
		t.Errorf("%s: %v\n%s", name, err, document.Data)
	}
}

func TestConfigGetPrintsOnlyTheValue(t *testing.T) {
	got := newFake().do(t, invocation{args: []string{"config", "get", "scenarios-dir"}})
	if got.code != ExitOK || got.stdout != "/old\n" {
		t.Errorf("%+v", got)
	}
	got = newFake().do(t, invocation{args: []string{"config", "get", "scenarios-dir", "--json"}})
	if !strings.Contains(got.stdout, `"source":"default"`) {
		t.Errorf("json: %+v", got)
	}
}

func TestScenarioFilesAreShownRelativeToTheFolder(t *testing.T) {
	dir := t.TempDir()
	tests := map[string]string{
		filepath.Join(dir, "a.yaml"):           "a.yaml",
		filepath.Join(dir, "drafts", "b.yaml"): filepath.Join("drafts", "b.yaml"),
		"elsewhere.yaml":                       "elsewhere.yaml",
	}
	for file, want := range tests {
		if got := relative(dir, file); got != want {
			t.Errorf("%s: %s, want %s", file, got, want)
		}
	}
}
