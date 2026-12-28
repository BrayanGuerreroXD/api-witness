package cli

import (
	"bytes"
	"context"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// fake is a service with fixed answers that records what it was asked.
type fake struct {
	app.Unimplemented

	mu     sync.Mutex
	err    error // returned by every use case when set
	calls  []string
	opened []OpenOptions
	closed int

	gapMessage  string
	unhealthy   bool // doctor reports a failed check
	operations  []app.OperationSummary
	plan        app.RunPlan
	run         func(ctx context.Context, req app.RunRequest, progress app.ProgressFunc) (app.RunView, error)
	cancels     chan string
	runRequest  app.RunRequest
	folder      app.ScenarioFolder
	setConfig   app.SetConfigRequest
	environment app.EnvironmentView
	secrets     []app.SetSecretRequest
	saveErr     error
	secretErr   error
	removed     []string
	valid       bool
	resolved    []string
}

func newFake() *fake {
	return &fake{
		gapMessage: "route built at run time",
		operations: []app.OperationSummary{
			{ID: "POST /api/users", Method: "POST", Path: "/api/users", Handler: "Users.create", Facts: 3, Gaps: 1},
		},
		plan: app.RunPlan{
			ScenarioID: "create-user", ScenarioName: "Create user", ScenarioHash: "h1", Environment: "local",
			BaseURL: "http://localhost:8080", AllowUnattended: true,
			Requests: []app.RecordedRequest{{Method: "POST", URL: "http://localhost:8080/api/users"}},
			Unproven: []app.AssertionLabel{{StepID: "create", Label: app.LabelNeedsReview}},
		},
		cancels: make(chan string, 8),
		folder:  app.ScenarioFolder{Dir: "/old", Source: "default"},
		valid:   true,
	}
}

func (f *fake) note(call string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, call)
	return f.err
}

var project = app.ProjectSummary{ID: "users", Name: "users", Root: "/work/users"}

func (f *fake) projectView() app.ProjectView {
	return app.ProjectView{
		ProjectSummary: project, Operations: 1, Gaps: 2, Facts: 3,
		GapsByReason: map[app.GapReason]int{"dynamic_route": 2},
	}
}

func (f *fake) Analyze(_ context.Context, req app.AnalyzeRequest, progress app.ProgressFunc) (app.ProjectView, error) {
	if progress != nil {
		progress(app.Progress{Stage: "reading", Message: req.Path, Done: 1, Total: 2})
	}
	return f.projectView(), f.note("Analyze " + req.Path)
}

func (f *fake) ResolveProject(_ context.Context, req app.ResolveProjectRequest) (app.ProjectSummary, error) {
	f.mu.Lock()
	f.resolved = append(f.resolved, req.Path)
	f.mu.Unlock()
	return project, f.note("ResolveProject")
}

func (f *fake) GetProject(_ context.Context, _ app.ProjectRequest) (app.ProjectView, error) {
	return f.projectView(), f.note("GetProject")
}

func (f *fake) ListOperations(_ context.Context, req app.ListOperationsRequest) (app.Page[app.OperationSummary], error) {
	page := app.Page[app.OperationSummary]{Items: f.operations, Total: len(f.operations)}
	// The first of two pages is empty, so that the cursor is followed.
	if req.Cursor == "" {
		page.Items, page.NextCursor = nil, "2"
	}
	return page, f.note("ListOperations")
}

func (f *fake) gap() app.GapView {
	return app.GapView{Gap: app.Gap{
		ID: "gap-1", Reason: "dynamic_route", Operation: "POST /api/users", Message: f.gapMessage,
		Source: app.SourceRef{Path: "src/Users.java", StartLine: 7},
	}}
}

func (f *fake) GetOperation(_ context.Context, req app.OperationRequest) (app.OperationView, error) {
	ref := app.SourceRef{Path: "src/Users.java", StartLine: 12, EndLine: 12}
	view := app.OperationView{OperationSummary: f.operations[0], GapDetails: []app.GapView{f.gap()}}
	view.Parameters = []app.FactView{{
		ID: "p1", Kind: "parameter", Subject: "name", Label: app.LabelDeclared, Origin: "declared",
		Value:    app.Value{Location: "body", Type: "string"},
		Evidence: []app.EvidenceView{{ID: "p1#1", Evidence: app.Evidence{Type: "source", Source: &ref}}},
	}}
	return view, f.note("GetOperation " + req.Operation)
}

func (f *fake) ListGaps(_ context.Context, _ app.ListGapsRequest) (app.Page[app.GapView], error) {
	return app.Page[app.GapView]{Items: []app.GapView{f.gap()}, Total: 1}, f.note("ListGaps")
}

func (f *fake) NewScenario(_ context.Context, req app.NewScenarioRequest) (app.ScenarioView, error) {
	view := app.ScenarioView{YAML: "name: " + req.Name + "\n"}
	view.ID = "create-user"
	return view, f.note("NewScenario")
}

func (f *fake) SaveScenario(_ context.Context, req app.SaveScenarioRequest) (app.ScenarioView, error) {
	view := app.ScenarioView{YAML: req.YAML}
	view.ID, view.File = "create-user", "create-user.yaml"
	return view, f.note("SaveScenario")
}

func (f *fake) ValidateScenario(context.Context, app.ValidateScenarioRequest) (app.ValidationReport, error) {
	report := app.ValidationReport{Valid: f.valid, Labels: []app.AssertionLabel{{StepID: "create", Label: app.LabelDeclared}}}
	if !f.valid {
		report.Issues = []app.Issue{{Severity: "error", Code: "unknown_operation", Line: 3, Message: "no such operation"}}
	}
	return report, f.note("ValidateScenario")
}

func (f *fake) ListScenarios(context.Context, app.ListScenariosRequest) (app.Page[app.ScenarioSummary], error) {
	items := []app.ScenarioSummary{{ID: "create-user", Name: "Create user", File: "create-user.yaml", Approved: true}}
	return app.Page[app.ScenarioSummary]{Items: items, Total: 1}, f.note("ListScenarios")
}

func (f *fake) GetScenarioFolder(context.Context, app.ProjectRequest) (app.ScenarioFolder, error) {
	return f.folder, f.note("GetScenarioFolder")
}

func (f *fake) PlanRun(context.Context, app.PlanRunRequest) (app.RunPlan, error) {
	return f.plan, f.note("PlanRun")
}

func (f *fake) Run(ctx context.Context, req app.RunRequest, progress app.ProgressFunc) (app.RunView, error) {
	err := f.note("Run")
	f.runRequest = req
	if f.run != nil {
		return f.run(ctx, req, progress)
	}
	if err != nil {
		return app.RunView{}, err
	}
	return finished("passed", "passed"), nil
}

func finished(run, step string) app.RunView {
	return app.RunView{Status: app.StatusFinished, Run: &app.Run{
		ID: "r1", State: app.RunState(run), StartedAt: time.Unix(0, 0).UTC(),
		Steps: []app.StepResult{{StepID: "create", Operation: "POST /api/users", State: app.StepState(step)}},
	}}
}

func (f *fake) CancelRun(_ context.Context, req app.GetRunRequest) error {
	f.cancels <- req.RunID
	return nil
}

func (f *fake) ExportPostman(_ context.Context, req app.ExportRequest) (app.ExportResult, error) {
	return app.ExportResult{Files: []string{req.Out}}, f.note("ExportPostman")
}

func (f *fake) ListConfig(context.Context, app.ProjectRequest) ([]app.ConfigEntry, error) {
	return []app.ConfigEntry{{Key: "scenarios-dir", Value: "/old", Source: "default"}}, f.note("ListConfig")
}

func (f *fake) GetConfig(_ context.Context, req app.ConfigRequest) (app.ConfigEntry, error) {
	return app.ConfigEntry{Key: req.Key, Value: "/old", Source: "default"}, f.note("GetConfig")
}

func (f *fake) SetConfig(_ context.Context, req app.SetConfigRequest) (app.ConfigEntry, error) {
	f.setConfig = req
	return app.ConfigEntry{Key: req.Key, Value: req.Value, Source: "project"}, f.note("SetConfig")
}

func (f *fake) ListEnvironments(context.Context, app.ProjectRequest) ([]app.EnvironmentView, error) {
	return []app.EnvironmentView{{
		Name: "local", BaseURL: "http://localhost:8080", Auth: app.AuthView{Type: "bearer", Token: "env:TOKEN"},
	}}, f.note("ListEnvironments")
}

func (f *fake) SaveEnvironment(_ context.Context, req app.SaveEnvironmentRequest) (app.EnvironmentView, error) {
	f.environment = req.Environment
	if f.saveErr != nil {
		return app.EnvironmentView{}, f.saveErr
	}
	return req.Environment, f.note("SaveEnvironment")
}

func (f *fake) RemoveEnvironment(_ context.Context, req app.EnvironmentRequest) error {
	f.removed = append(f.removed, req.Name)
	return f.note("RemoveEnvironment")
}

func (f *fake) SetSecret(_ context.Context, req app.SetSecretRequest) error {
	if f.secretErr != nil {
		return f.secretErr
	}
	f.secrets = append(f.secrets, req)
	return f.note("SetSecret")
}

func (f *fake) Doctor(context.Context, app.ProjectRequest) (app.DoctorReport, error) {
	return app.DoctorReport{Version: "dev", Checks: []app.DoctorCheck{{Name: "database", OK: !f.unhealthy}}}, f.note("Doctor")
}

// invocation is one run of the command line against a fake.
type invocation struct {
	args        []string
	stdin       string
	interactive bool
	env         map[string]string
	signals     chan os.Signal
}

type outcome struct {
	code           int
	stdout, stderr string
}

func (f *fake) options(in invocation, out, errOut *bytes.Buffer) Options {
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	return Options{
		Open: func(o OpenOptions) (app.Service, func() error, error) {
			f.opened = append(f.opened, o)
			return f, func() error { f.closed++; return nil }, nil
		},
		In: strings.NewReader(in.stdin), Out: out, Err: errOut, Interactive: in.interactive,
		Getenv: func(k string) string { return in.env[k] }, Dir: dir, Signals: in.signals,
	}
}

func (f *fake) do(t *testing.T, in invocation) outcome {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Run(t.Context(), f.options(in, &out, &errOut), in.args)
	return outcome{code: code, stdout: out.String(), stderr: errOut.String()}
}
