//go:build newman

// Package newman_test runs exported collections in Newman against the test API.
// Install first with "npm ci" in this folder, then run
// "go test -tags newman ./internal/devtools/newman".
package newman_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/export/postman"
	"github.com/BrayanGuerreroXD/api-witness/internal/runner"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
	"github.com/BrayanGuerreroXD/api-witness/internal/testapi"
)

const token = "test-token"

// The verdict of a step, comparable between the runner and Newman.
const (
	passed  = "passed"
	failed  = "failed" // a failed test in Newman
	noReply = "unreachable"
	silent  = "not sent" // skipped without failing anything
)

// target is what one scenario runs against.
type target struct {
	baseURL string
	token   string
	env     map[string]string // values of {{env.name}}
}

func (tg target) environment() config.Environment {
	return config.Environment{
		BaseURL: tg.baseURL, Auth: config.Auth{Type: config.AuthBearer, Token: "env:TOKEN"}, Vars: tg.env,
	}
}

// withRunner runs s with the real runner.
func withRunner(t *testing.T, s scenario.Scenario, tg target) []string {
	t.Helper()
	values, err := runner.Variables(tg.environment(), nil, scenario.EnvNames(s))
	if err != nil {
		t.Fatal(err)
	}
	resolver := scenario.NewResolver(values, time.Now, rand.Reader)
	if err := resolver.Define(s.Vars); err != nil {
		t.Fatal(err)
	}
	run, err := runner.New(runner.Options{}).Run(t.Context(), runner.Input{
		Scenario: s, EnvironmentName: "local", Environment: tg.environment(), Resolver: resolver,
		Secrets: config.Secrets{LookupEnv: func(string) (string, bool) { return tg.token, true }},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, len(run.Steps))
	for i, step := range run.Steps {
		switch step.State {
		case runner.StatePassed:
			got[i] = passed
		case runner.StateAssertionFailed, runner.StateInvalidResponse:
			got[i] = failed
		case runner.StateUnreachable:
			got[i] = noReply
		case runner.StateSkipped:
			// A normal step that lacks a value fails the run.
			got[i] = failed
			if step.Always || step.Message == "an earlier step failed" {
				got[i] = silent
			}
		default:
			t.Fatalf("step %s: unexpected state %s: %s", step.StepID, step.State, step.Message)
		}
	}
	return got
}

type report struct {
	Run struct {
		Executions []struct {
			Item         struct{ Name string } `json:"item"`
			Response     *struct{}             `json:"response"`
			RequestError any                   `json:"requestError"`
		} `json:"executions"`
		Failures []struct {
			Source struct{ Name string }                `json:"source"`
			Error  struct{ Name, Message, Test string } `json:"error"`
		} `json:"failures"`
	} `json:"run"`
}

// withNewman exports s and runs the collection in Newman. It also reports
// whether Newman ended successfully.
func withNewman(t *testing.T, s scenario.Scenario, tg target) ([]string, bool) {
	t.Helper()
	result, err := postman.Build(postman.Input{Scenario: s, EnvironmentName: "local", Environment: tg.environment()})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	paths, err := postman.Write(t.Context(), dir, result.Files, false)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "report.json")
	args := []string{filepath.Join("node_modules", "newman", "bin", "newman.js"),
		"run", paths[0], "--environment", paths[1], "--env-var", "aw.token=" + tg.token,
		"--timeout-request", "30000", "--reporters", "cli,json", "--reporter-json-export", out}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	output, runErr := exec.CommandContext(ctx, "node", args...).CombinedOutput()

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
		switch {
		case e.Response != nil:
			states[e.Item.Name] = passed
		case e.RequestError != nil:
			states[e.Item.Name] = noReply
		}
	}
	for _, f := range r.Run.Failures {
		if f.Error.Name == "AssertionError" || f.Error.Name == "Error" && states[f.Source.Name] != noReply {
			states[f.Source.Name] = failed
		}
		if f.Error.Name == "TypeError" || f.Error.Name == "ReferenceError" || f.Error.Name == "SyntaxError" {
			t.Errorf("%s: broken script: %s: %s", f.Source.Name, f.Error.Name, f.Error.Message)
		}
	}
	got := make([]string, len(s.Steps))
	for i, step := range s.Steps {
		if got[i] = states[step.ID]; got[i] == "" {
			got[i] = silent
		}
	}
	if testing.Verbose() {
		t.Logf("%s", output)
	}
	return got, runErr == nil
}

// compare runs s with both and reports any step that differs. Each gets its
// own target, so that neither sees what the other created.
func compare(t *testing.T, s scenario.Scenario, fresh func(t *testing.T) target) {
	t.Helper()
	want := withRunner(t, s, fresh(t))
	got, green := withNewman(t, s, fresh(t))
	if !slices.Equal(got, want) {
		t.Errorf("newman = %q, runner = %q", got, want)
	}
	if clean := !slices.Contains(want, failed) && !slices.Contains(want, noReply); green != clean {
		t.Errorf("newman ended successfully = %v, runner steps = %q", green, want)
	}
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

func TestAC_RN_5_NewmanMatchesTheRunner(t *testing.T) {
	if _, err := os.Stat(filepath.Join("node_modules", "newman")); err != nil {
		t.Fatalf("run npm ci in internal/devtools/newman first: %v", err)
	}
	tests := []struct {
		name    string
		s       scenario.Scenario
		options testapi.Options
		token   string // sent by the client; empty means the right one
		env     map[string]string
	}{
		{name: "blank-name", s: fixture(t, "blank-name")},
		{name: "create-and-fetch", s: fixture(t, "create-and-fetch")},
		{name: "duplicate-email", s: fixture(t, "duplicate-email")},
		{name: "unknown-id", s: fixture(t, "unknown-id")},
		{name: "wrong validation status", s: fixture(t, "blank-name"), options: testapi.Options{WrongValidationStatus: true}},
		{name: "wrong token", s: fixture(t, "duplicate-email"), token: "other"},
		{name: "invalid body", s: fixture(t, "create-and-fetch"), options: testapi.Options{InvalidJSON: true}},
		{name: "every assertion", s: decode(t, every)},
		{name: "missing extraction", s: decode(t, missingExtraction)},
		{name: "missing env value", s: decode(t, missingEnv)},
		{name: "env value given", s: decode(t, missingEnv), env: map[string]string{"tenant": "a&b #c/d"}},
		{name: "step authorization", s: decode(t, ownHeader), env: map[string]string{"tenant": "wrong"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			options := tt.options
			options.Token = token
			if tt.token == "" {
				tt.token = token
			}
			compare(t, tt.s, func(t *testing.T) target {
				server := httptest.NewServer(testapi.New(options))
				t.Cleanup(server.Close)
				return target{baseURL: server.URL, token: tt.token, env: tt.env}
			})
		})
	}
}

func TestAC_RN_5_UnreachableSkipsLaterSteps(t *testing.T) {
	server := httptest.NewServer(testapi.New(testapi.Options{}))
	server.Close()
	compare(t, fixture(t, "create-and-fetch"), func(*testing.T) target {
		return target{baseURL: server.URL, token: token}
	})
}

func TestExtractedValuesAreEncodedInTheURL(t *testing.T) {
	const awkward = "a&b=1 #c/d?e%f+g"
	var seen []string
	mux := http.NewServeMux()
	mux.HandleFunc("POST /things", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"id": awkward})
	})
	mux.HandleFunc("GET /things/{id}", func(_ http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.PathValue("id"), r.URL.Query().Get("q"), r.URL.Query().Get("e"))
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	compare(t, decode(t, encoded), func(*testing.T) target {
		return target{baseURL: server.URL, token: token, env: map[string]string{"value": awkward}}
	})
	if want := slices.Repeat([]string{awkward}, 6); !slices.Equal(seen, want) {
		t.Errorf("received %q, want %q from the runner and from newman", seen, want)
	}
}
