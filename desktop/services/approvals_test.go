package services

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/testapi"
)

// TestAC_DK_3_ARequestOfAnAgentAppearsInTimeAndRunsWhenApproved asks for a run
// with a second service instance, as the MCP server does, and decides it
// through the bindings of the window.
func TestAC_DK_3_ARequestOfAnAgentAppearsInTimeAndRunsWhenApproved(t *testing.T) {
	ctx := context.Background()
	t.Setenv(config.HomeEnv, t.TempDir())
	paths, err := config.DefaultPaths()
	if err != nil {
		t.Fatal(err)
	}
	api := httptest.NewServer(testapi.New(testapi.Options{}))
	t.Cleanup(api.Close)
	folder := filepath.Join(t.TempDir(), "users-mvc")
	if err := os.CopyFS(folder, os.DirFS(filepath.Join("..", "..", "testdata", "spring", "users-mvc"))); err != nil {
		t.Fatal(err)
	}

	agent, window := newCore(t, paths), newCore(t, paths)
	project, err := window.Analyze(ctx, app.AnalyzeRequest{Path: folder}, nil)
	if err != nil {
		t.Fatal(err)
	}
	settings, scenarios := NewSettings(window), NewScenarios(window)
	_, err = settings.SaveEnvironment(ctx, app.SaveEnvironmentRequest{ProjectID: project.ID,
		Environment: app.EnvironmentView{Name: "local", BaseURL: api.URL, Auth: app.AuthView{Type: "none"}}})
	if err != nil {
		t.Fatal(err)
	}
	draft, err := scenarios.NewScenario(ctx, app.NewScenarioRequest{
		ProjectID: project.ID, Name: "Create a user", Operations: []string{"POST /api/users"}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = scenarios.SaveScenario(ctx, app.SaveScenarioRequest{
		ProjectID: project.ID, ScenarioContent: app.ScenarioContent{YAML: draft.YAML}})
	if err != nil {
		t.Fatal(err)
	}

	watcher := NewWatcher(window)
	seen, err := watcher.Changes(ctx, app.ChangesRequest{ProjectID: project.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := agent.RequestRun(ctx, app.RunRequestByAgent{
		ProjectID: project.ID, ScenarioID: draft.ID, Environment: "local", RequestedBy: "claude"}); err != nil {
		t.Fatal(err)
	}
	asked := time.Now()

	var events []RunProgress
	runs := NewRuns(window, func(_ string, data any) { events = append(events, data.(RunProgress)) })
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	var pending []app.ApprovalView
	for range ticker.C {
		set, err := watcher.Changes(ctx, app.ChangesRequest{ProjectID: project.ID, SinceID: seen.LastID})
		if err != nil {
			t.Fatal(err)
		}
		if slices.ContainsFunc(set.Changes, func(c app.Change) bool { return c.Topic == "approvals" }) {
			page, err := runs.ListApprovals(ctx, app.ListApprovalsRequest{ProjectID: project.ID, State: app.StatusPending})
			if err != nil {
				t.Fatal(err)
			}
			pending = page.Items
		}
		if time.Since(asked) > 2*time.Second || len(pending) > 0 {
			break
		}
	}
	if len(pending) != 1 || time.Since(asked) > 2*time.Second {
		t.Fatalf("not seen within two seconds: %d requests after %v", len(pending), time.Since(asked))
	}

	view, err := runs.ApproveRun(ctx, "op", app.DecisionRequest{
		ProjectID: project.ID, ApprovalID: pending[0].ID, Code: pending[0].Code})
	if err != nil || view.Run == nil || view.Run.State != "passed" {
		t.Fatalf("approve: %+v %v", view.Run, err)
	}
	if len(events) == 0 || events[0].OperationID != "op" || events[0].Progress.ID != view.Run.ID {
		t.Errorf("progress %+v", events)
	}
}
