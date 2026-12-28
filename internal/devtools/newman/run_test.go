//go:build newman

// Package newman_test runs exported collections in Newman against the test API.
// Install first with "npm ci" in this folder, then run
// "go test -tags newman ./internal/devtools/newman".
package newman_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/brayanguerrero/apiwitness/internal/config"
	"github.com/brayanguerrero/apiwitness/internal/export/postman"
	"github.com/brayanguerrero/apiwitness/internal/scenario"
	"github.com/brayanguerrero/apiwitness/internal/testapi"
)

const token = "test-token"

// The step results, named as the runner names its states.
const (
	passed  = "passed"
	failed  = "assertion_failed"
	noReply = "unreachable"
	skipped = "skipped"
)

type report struct {
	Run struct {
		Executions []struct {
			Item         struct{ Name string } `json:"item"`
			Response     *struct{}             `json:"response"`
			RequestError any                   `json:"requestError"`
			Assertions   []struct {
				Assertion string `json:"assertion"`
				Error     *struct {
					Message string `json:"message"`
				} `json:"error"`
				Skipped bool `json:"skipped"`
			} `json:"assertions"`
		} `json:"executions"`
	} `json:"run"`
}

// run exports s, runs it in Newman and returns the result of each step.
func run(t *testing.T, s scenario.Scenario, baseURL, secret string) []string {
	t.Helper()
	result, err := postman.Build(postman.Input{
		Scenario: s, EnvironmentName: "local",
		Environment: config.Environment{BaseURL: baseURL, Auth: config.Auth{Type: config.AuthBearer, Token: "env:TOKEN"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	paths, err := postman.Write(t.Context(), dir, result.Files, false)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "report.json")
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", filepath.Join("node_modules", "newman", "bin", "newman.js"),
		"run", paths[0], "--environment", paths[1], "--env-var", "aw.token="+secret,
		"--timeout-request", "30000", "--reporters", "cli,json", "--reporter-json-export", out)
	output, runErr := cmd.CombinedOutput() // a failed assertion makes Newman exit 1

	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("newman wrote no report: %v %v\n%s", runErr, err, output)
	}
	var r report
	if err := json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	states := map[string]string{}
	for _, e := range r.Run.Executions {
		state := passed
		if e.Response == nil {
			state = skipped
			if e.RequestError != nil {
				state = noReply
			}
		}
		for _, a := range e.Assertions {
			if a.Error != nil {
				state = failed
				if strings.Contains(a.Error.Message, "TypeError") {
					t.Errorf("%s: %s: %s", e.Item.Name, a.Assertion, a.Error.Message)
				}
			}
		}
		states[e.Item.Name] = state
	}
	got := make([]string, len(s.Steps))
	for i, step := range s.Steps {
		got[i] = states[step.ID]
		if got[i] == "" {
			got[i] = skipped
		}
	}
	if t.Failed() || testing.Verbose() {
		t.Logf("%s", output)
	}
	return got
}

func fixture(t *testing.T, name string) scenario.Scenario {
	t.Helper()
	path := filepath.Join("..", "..", "..", "testdata", "scenarios", "users-mvc", name+".scenario.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := scenario.Decode(name, data)
	if err != nil {
		t.Fatal(err)
	}
	return doc.Scenario
}

func decode(t *testing.T, text string) scenario.Scenario {
	t.Helper()
	doc, err := scenario.Decode("inline", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return doc.Scenario
}

// every exercises each kind of assertion, generated variables, typed values in
// a body and in a URL, and cleanup after a failed step.
const every = `schema: apiwitness.scenario/v1
id: every-assertion
name: Every assertion
vars:
  email: "{{$randomEmail}}"
  name: 'Quote " and \ backslash'
steps:
  - id: create
    operation: POST /api/users
    request:
      body: { name: "{{name}}", email: "{{email}}", role: MEMBER }
    extract: { userId: body.id, userName: body.name, role: body.role }
    assert:
      - status: 201
      - body: id
        type: integer
      - body: name
        equals: "{{name}}"
      - body: email
        equals: "{{email}}"
      - body: role
        in: [ADMIN, MEMBER]
      - body: missing
        exists: false
      - header: Content-Type
        equals: application/json
      - max_ms: 20000
  - id: list
    operation: GET /api/users
    request:
      query: { page: 0, size: 5 }
    assert:
      - body: items
        type: array<ref:User>
      - body: items[0].id
        equals: "{{userId}}"
      - body: total
        equals: 1
  - id: update
    operation: PUT /api/users/{id}
    request:
      path: { id: "{{userId}}" }
      body: { name: "Hello {{userName}}", email: "{{email}}", role: "{{role}}" }
    assert:
      - body: id
        equals: "{{userId}}"
      - body: name
        equals: "Hello {{userName}}"
  - id: wrong
    operation: GET /api/users/{id}
    request:
      path: { id: "{{userId}}" }
    assert:
      - status: 418
  - id: not-reached
    operation: GET /api/users
    assert:
      - status: 200
  - id: cleanup
    operation: DELETE /api/users/{id}
    always: true
    request:
      path: { id: "{{userId}}" }
    assert:
      - status: 204
`

func TestAC_RN_5_NewmanMatchesExpectedStepResults(t *testing.T) {
	if _, err := os.Stat(filepath.Join("node_modules", "newman")); err != nil {
		t.Fatalf("run npm ci in internal/devtools/newman first: %v", err)
	}
	inline := decode(t, every)
	tests := []struct {
		name    string
		s       scenario.Scenario
		options testapi.Options
		secret  string
		want    []string
	}{
		{"blank-name", fixture(t, "blank-name"), testapi.Options{}, token, []string{passed}},
		{"create-and-fetch", fixture(t, "create-and-fetch"), testapi.Options{}, token, []string{passed, passed, passed}},
		{"duplicate-email", fixture(t, "duplicate-email"), testapi.Options{}, token, []string{passed, passed, passed}},
		{"unknown-id", fixture(t, "unknown-id"), testapi.Options{}, token, []string{passed}},
		{"wrong validation status", fixture(t, "blank-name"), testapi.Options{WrongValidationStatus: true}, token, []string{failed}},
		{"wrong token", fixture(t, "duplicate-email"), testapi.Options{}, "other", []string{failed, skipped, skipped}},
		{"every assertion", inline, testapi.Options{}, token, []string{passed, passed, passed, failed, skipped, passed}},
		{"invalid body", fixture(t, "create-and-fetch"), testapi.Options{InvalidJSON: true}, token, []string{failed, skipped, skipped}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			options := tt.options
			options.Token = token
			server := httptest.NewServer(testapi.New(options))
			defer server.Close()
			if got := run(t, tt.s, server.URL, tt.secret); !slices.Equal(got, tt.want) {
				t.Errorf("steps = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAC_RN_5_UnreachableSkipsLaterSteps(t *testing.T) {
	server := httptest.NewServer(testapi.New(testapi.Options{}))
	server.Close()
	got := run(t, fixture(t, "create-and-fetch"), server.URL, token)
	if want := []string{noReply, skipped, skipped}; !slices.Equal(got, want) {
		t.Errorf("steps = %q, want %q", got, want)
	}
}
