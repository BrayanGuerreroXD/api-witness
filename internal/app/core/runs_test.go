package core

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/runner"
)

// createUser creates a user and then cleans up.
const createUser = `schema: apiwitness.scenario/v1
id: create-user
name: Create a user
steps:
  - id: create
    operation: POST /api/users
    request:
      headers: {X-Session-Token: hunter2-hunter2}
      body: {name: Ann, email: "{{$randomEmail}}"}
    assert:
      - status: 201
        evidence: "outcome:POST /api/users:success:201"
      - header: X-Kind
        exists: true
  - id: cleanup
    operation: POST /api/users
    always: true
    request:
      body: {name: Bo, email: "{{$randomEmail}}"}
`

type runFixture struct {
	*fixture
	id     string
	url    string
	calls  *atomic.Int32
	status *atomic.Int32
	// hold, when set, makes a request wait until the client gives up.
	hold *atomic.Bool
}

// newRunFixture analyses the small project, saves the scenario and points the
// environment "local" at a server that echoes the authorization it gets.
func newRunFixture(t *testing.T, auth app.AuthView) *runFixture {
	t.Helper()
	f := &runFixture{fixture: newFixture(t), calls: &atomic.Int32{}, status: &atomic.Int32{}, hold: &atomic.Bool{}}
	f.status.Store(201)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.calls.Add(1)
		// The server notices a client that gives up only once the body is read.
		_, _ = io.Copy(io.Discard, r.Body)
		if f.hold.Load() {
			<-r.Context().Done()
			return
		}
		w.Header().Set("X-Kind", "user")
		w.WriteHeader(int(f.status.Load()))
		_, _ = fmt.Fprintf(w, `{"seen":%q}`, r.Header.Get("Authorization"))
	}))
	t.Cleanup(server.Close)
	f.url = server.URL
	f.id = f.analyze().ID
	ctx := context.Background()
	if _, err := f.SaveEnvironment(ctx, app.SaveEnvironmentRequest{
		ProjectID: f.id, Environment: app.EnvironmentView{Name: "local", BaseURL: server.URL, Auth: auth},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.SaveScenario(ctx, app.SaveScenarioRequest{
		ProjectID: f.id, ScenarioContent: app.ScenarioContent{YAML: createUser},
	}); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *runFixture) request() app.RunRequest {
	return app.RunRequest{ProjectID: f.id, ScenarioID: "create-user", Environment: "local"}
}

func TestRunIsPlannedRecordedAndListed(t *testing.T) {
	const token = "s3cret-token-value"
	f := newRunFixture(t, app.AuthView{Type: "bearer", Token: "env:API_TOKEN"})
	f.env["API_TOKEN"] = token
	ctx := context.Background()

	plan, err := f.PlanRun(ctx, app.PlanRunRequest{ProjectID: f.id, ScenarioID: "create-user", Environment: "local"})
	if err != nil || len(plan.Requests) != 2 || plan.BaseURL != f.url || len(plan.Unproven) != 1 {
		t.Fatalf("plan: %+v %v", plan, err)
	}
	if body := plan.Requests[0].Body; !strings.Contains(body, "{{$randomEmail}}") ||
		strings.Contains(fmt.Sprint(plan.Requests[0].Headers), "hunter2") {
		t.Errorf("planned body = %s", body)
	}
	if f.calls.Load() != 0 {
		t.Fatal("planning sent a request")
	}

	var events []app.Progress
	request := f.request()
	request.ScenarioHash = plan.ScenarioHash
	view, err := f.Run(ctx, request, func(p app.Progress) { events = append(events, p) })
	if err != nil || view.Run == nil || view.Run.State != runner.RunPassed {
		t.Fatalf("run: %+v %v", view.Run, err)
	}
	if len(events) != 3 || events[0].ID != view.Run.ID || events[2].Done != 2 {
		t.Errorf("events = %+v", events)
	}
	first := view.Run.Steps[0].Assertions
	if first[0].Label != knowledge.LabelDeclared && first[0].Label != knowledge.LabelDerived || len(first[0].Evidence) == 0 ||
		first[1].Label != knowledge.LabelNeedsReview {
		t.Errorf("labels = %+v", first)
	}

	stored, err := f.GetRun(ctx, app.GetRunRequest{ProjectID: f.id, RunID: view.Run.ID})
	if err != nil || stored.Status != app.StatusFinished || strings.Contains(fmt.Sprintf("%+v", stored.Run.Steps), token) ||
		strings.Contains(stored.Run.Steps[0].Response.Body, token) {
		t.Errorf("stored run: %+v %v", stored.Run, err)
	}
	list, err := f.ListRuns(ctx, app.ListRunsRequest{ProjectID: f.id})
	if err != nil || list.Total != 1 || list.Items[0].Steps[runner.StatePassed] != 2 {
		t.Errorf("runs: %+v %v", list, err)
	}
	overview, err := f.GetProject(ctx, app.ProjectRequest{ProjectID: f.id})
	if err != nil || len(overview.LastRuns) != 1 {
		t.Errorf("last runs: %+v %v", overview.LastRuns, err)
	}
	if err := f.DeleteHistory(ctx, app.ProjectRequest{ProjectID: f.id}); err != nil {
		t.Fatal(err)
	}
	_, err = f.GetRun(ctx, app.GetRunRequest{ProjectID: f.id, RunID: view.Run.ID})
	wantCode(t, err, app.CodeNotFound)
}

func TestAC_RN_4_RunsConfirmAndContradictOutcomes(t *testing.T) {
	for status, want := range map[int32]knowledge.ObservationResult{
		201: knowledge.ResultConfirmed, 422: knowledge.ResultContradicted,
	} {
		f := newRunFixture(t, app.AuthView{})
		f.status.Store(status)
		ctx := context.Background()
		if _, err := f.Run(ctx, f.request(), nil); err != nil {
			t.Fatal(err)
		}
		view, err := f.GetOperation(ctx, app.OperationRequest{ProjectID: f.id, Operation: operation})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, outcome := range view.Outcomes {
			if o := outcome.Observation; o != nil && o.Result == want && o.Environment == "local" && !o.At.IsZero() {
				found = true
			}
		}
		if !found {
			t.Errorf("%d: no %s observation in %+v", status, want, view.Outcomes)
		}
	}
}

func TestRunRefusalsSendNothing(t *testing.T) {
	f := newRunFixture(t, app.AuthView{Type: "bearer", Token: "env:MISSING"})
	ctx := context.Background()
	tests := []struct {
		change func(*app.RunRequest)
		code   string
	}{
		{func(r *app.RunRequest) { r.ScenarioHash = "sha256:old" }, app.CodeConflict},
		{func(r *app.RunRequest) { r.Unattended = true }, app.CodeBlockedByPolicy},
		{func(r *app.RunRequest) { r.Environment = "other" }, app.CodeNotFound},
		{func(r *app.RunRequest) { r.ScenarioID = "other" }, app.CodeNotFound},
		{func(*app.RunRequest) {}, app.CodeInvalidInput}, // the secret is missing
	}
	for _, tt := range tests {
		request := f.request()
		tt.change(&request)
		_, err := f.Run(ctx, request, nil)
		wantCode(t, err, tt.code)
	}
	write(t, f.scenarioFile(t), strings.Replace(createUser, "status: 201", "status: 418", 1))
	_, err := f.Run(ctx, f.request(), nil)
	wantCode(t, err, app.CodeValidationFailed)
	if n := f.calls.Load(); n != 0 {
		t.Errorf("%d requests sent", n)
	}
}

func (f *runFixture) scenarioFile(t *testing.T) string {
	t.Helper()
	view, err := f.GetScenario(context.Background(), app.ScenarioRequest{ProjectID: f.id, ScenarioID: "create-user"})
	if err != nil {
		t.Fatal(err)
	}
	return view.File
}

func TestCancelRunKeepsCleanupUntilTheSecondCall(t *testing.T) {
	for cancels, want := range map[int]runner.StepState{1: runner.StatePassed, 2: runner.StateCancelled} {
		f := newRunFixture(t, app.AuthView{})
		f.hold.Store(true)
		ctx := context.Background()
		var id string
		view, err := f.Run(ctx, f.request(), func(p app.Progress) {
			switch {
			case p.Stage == "starting":
				id = p.ID
				go f.cancelWhenHeld(t, id, cancels)
			case p.Stage == "step" && p.Done == 1:
				f.hold.Store(cancels == 2)
			}
		})
		if err != nil || view.Run.State != runner.RunCancelled || view.Run.Steps[1].State != want {
			t.Errorf("%d cancels: %+v %v", cancels, view.Run, err)
		}
		wantCode(t, f.CancelRun(ctx, app.GetRunRequest{ProjectID: f.id, RunID: id}), app.CodeNotFound)
	}
}

// cancelWhenHeld cancels once the first request is waiting and, for a second
// cancel, once the cleanup request is waiting too.
func (f *runFixture) cancelWhenHeld(t *testing.T, id string, cancels int) {
	for n := 1; n <= cancels; n++ {
		for f.calls.Load() < int32(n) {
			time.Sleep(5 * time.Millisecond)
		}
		if err := f.CancelRun(context.Background(), app.GetRunRequest{ProjectID: f.id, RunID: id}); err != nil {
			t.Error(err)
		}
	}
}
