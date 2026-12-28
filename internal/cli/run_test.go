package cli

import (
	"context"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

func TestRunConfirmation(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		stdin       string
		interactive bool
		unattended  bool // the environment allows it
		exit        int
		ran         bool
		asUnattend  bool
	}{
		{name: "accepted", stdin: "y\n", interactive: true, exit: 0, ran: true},
		{name: "declined", stdin: "n\n", interactive: true, exit: 1},
		{name: "no answer", interactive: true, exit: 1},
		{name: "no terminal", stdin: "y\n", unattended: true, exit: 2},
		{name: "yes without terminal", args: []string{"--yes"}, unattended: true, exit: 0, ran: true, asUnattend: true},
		{name: "yes on terminal", args: []string{"--yes"}, interactive: true, unattended: true, exit: 0, ran: true, asUnattend: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFake()
			f.plan.AllowUnattended = tt.unattended
			got := f.do(t, invocation{
				args:  append([]string{"run", "create-user", "--env", "local"}, tt.args...),
				stdin: tt.stdin, interactive: tt.interactive,
			})
			ran := f.runRequest.ScenarioID != ""
			if got.code != tt.exit || ran != tt.ran || f.runRequest.Unattended != tt.asUnattend {
				t.Fatalf("%+v ran=%v %+v", got, ran, f.runRequest)
			}
			for _, want := range []string{"Create user", "Environment: local", "http://localhost:8080",
				"Requests:    1", "[Needs review] step create assertion 1"} {
				if !strings.Contains(got.stderr, want) {
					t.Errorf("stderr lacks %q: %q", want, got.stderr)
				}
			}
			if ran && (f.runRequest.ScenarioHash != "h1" || !strings.Contains(got.stdout, "Run r1: passed")) {
				t.Errorf("request %+v, stdout %q", f.runRequest, got.stdout)
			}
			if !ran && got.stdout != "" {
				t.Errorf("stdout = %q", got.stdout)
			}
		})
	}
}

func TestAC_CL_9_YesNeedsAnEnvironmentThatAllowsIt(t *testing.T) {
	for _, interactive := range []bool{false, true} {
		f := newFake()
		f.plan.AllowUnattended = false
		got := f.do(t, invocation{args: []string{"run", "s", "--env", "local", "--yes"}, interactive: interactive})
		if got.code != ExitBlocked || f.runRequest.ScenarioID != "" {
			t.Errorf("interactive %v: %+v", interactive, got)
		}
	}
}

func TestRunJSONAndFailures(t *testing.T) {
	f := newFake()
	f.run = func(context.Context, app.RunRequest, app.ProgressFunc) (app.RunView, error) {
		view := finished("failed", "assertion_failed")
		view.Run.Steps[0].Assertions = []app.AssertionResult{{
			Label: app.LabelDeclared, Expected: "201", Received: "500", Message: "The API does not do what its code says.",
			Assertion: app.Assertion{Status: new(int)},
			Evidence:  []app.Evidence{{Source: &app.SourceRef{Path: "src/A.java", StartLine: 51, EndLine: 51}}},
		}}
		view.Run.Steps[0].Message = "status: expected 201, received 500. src/A.java:51"
		return view, nil
	}
	got := f.do(t, invocation{args: []string{"run", "s", "--env", "local", "--yes", "--json"}})
	if got.code != ExitFailed || got.stderr != "" || !json.Valid([]byte(got.stdout)) {
		t.Errorf("json: %+v", got)
	}
	got = f.do(t, invocation{args: []string{"run", "s", "--env", "local", "--yes"}})
	if got.code != ExitFailed || !strings.Contains(got.stdout, "[Declared] status: expected 201, received 500\n      The API does not do what its code says.\n"+
		"      evidence: src/A.java:51\n") || strings.Count(got.stdout, "src/A.java") != 1 {
		t.Errorf("text: %+v", got)
	}
}

func TestRunSignals(t *testing.T) {
	tests := []struct {
		name    string
		signals int
		cancels int // CancelRun calls before the run ends
	}{
		{"first cancels and cleanup runs", 1, 1},
		{"second stops the cleanup", 2, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFake()
			signals := make(chan os.Signal)
			f.run = func(_ context.Context, _ app.RunRequest, progress app.ProgressFunc) (app.RunView, error) {
				progress(app.Progress{ID: "r1", Stage: "step"})
				for range tt.signals {
					signals <- os.Interrupt
					if id := <-f.cancels; id != "r1" {
						t.Errorf("cancelled %q", id)
					}
				}
				return finished("cancelled", "cancelled"), nil
			}
			got := f.do(t, invocation{args: []string{"run", "s", "--env", "local", "--yes"}, signals: signals})
			if got.code != ExitFailed || !strings.Contains(got.stdout, "Run r1: cancelled") || len(f.cancels) != 0 {
				t.Errorf("%+v", got)
			}
		})
	}
}

func TestRunSignalBeforeTheRunIDCancelsTheContext(t *testing.T) {
	f := newFake()
	signals := make(chan os.Signal)
	f.run = func(ctx context.Context, _ app.RunRequest, _ app.ProgressFunc) (app.RunView, error) {
		signals <- os.Interrupt
		<-ctx.Done()
		return finished("cancelled", "cancelled"), nil
	}
	got := f.do(t, invocation{args: []string{"run", "s", "--env", "local", "--yes"}, signals: signals})
	if got.code != ExitFailed || len(f.cancels) != 0 {
		t.Errorf("%+v", got)
	}
}

func TestRunThirdSignalAbandons(t *testing.T) {
	f := newFake()
	signals := make(chan os.Signal)
	release := make(chan struct{})
	defer close(release)
	f.run = func(context.Context, app.RunRequest, app.ProgressFunc) (app.RunView, error) {
		for range 3 {
			signals <- os.Interrupt
		}
		<-release
		return app.RunView{}, nil
	}
	got := f.do(t, invocation{args: []string{"run", "s", "--env", "local", "--yes"}, signals: signals})
	if got.code != ExitFailed || !strings.Contains(got.stderr, "stopped before the run ended") {
		t.Errorf("%+v", got)
	}
}

func TestEnvAddTakesVariables(t *testing.T) {
	f := newFake()
	got := f.do(t, invocation{args: []string{"env", "add", "local", "--url", "http://localhost:1",
		"--var", "tenant=a=b", "--var", "key=env:API_KEY"}})
	want := map[string]string{"tenant": "a=b", "key": "env:API_KEY"}
	if got.code != ExitOK || !maps.Equal(f.environment.Vars, want) {
		t.Errorf("%+v %v", got, f.environment.Vars)
	}
	for _, bad := range [][]string{{"--var", "hunter2"}, {"--var", "a=1", "--var", "a=2"}} {
		got := newFake().do(t, invocation{args: append([]string{"env", "add", "local", "--url", "http://x"}, bad...)})
		if got.code != ExitInvalid || strings.Contains(got.stderr, "hunter2") {
			t.Errorf("%v: %+v", bad, got)
		}
	}
}

func TestRunOfAFileAsksAPersonAndOpensNoProject(t *testing.T) {
	args := []string{"run", "--file", "s.yaml", "--url", "http://localhost:1", "--var", "a=1", "--token", "env:T"}
	f := newFake()
	f.plan.Note = "citations cannot be checked"
	got := f.do(t, invocation{args: args, interactive: true, stdin: "y\n"})
	target := f.runRequest.Standalone
	if got.code != ExitOK || target == nil || target.Vars["a"] != "1" || target.Token != "env:T" ||
		!filepath.IsAbs(target.File) || len(f.resolved) != 0 || !strings.Contains(got.stderr, "citations cannot") {
		t.Errorf("%+v %+v %v", got, target, f.resolved)
	}
	for _, refused := range []invocation{{args: append(args, "--yes"), interactive: true}, {args: args}} {
		if got := newFake().do(t, refused); got.code != ExitBlocked {
			t.Errorf("%v: %+v", refused.args, got)
		}
	}
	for _, bad := range [][]string{
		{"run", "--file", "s.yaml"}, {"run", "s", "--file", "s.yaml", "--url", "http://x"},
		{"run", "--file", "s.yaml", "--url", "http://x", "--env", "local"}, {"run", "s", "--env", "local", "--url", "u"},
	} {
		if got := newFake().do(t, invocation{args: bad}); got.code != ExitInvalid {
			t.Errorf("%v: %+v", bad, got)
		}
	}
}
