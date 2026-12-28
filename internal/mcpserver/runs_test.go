package mcpserver_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// scenario returns the file text of the fixture's scenario.
func (f fixture) scenario(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "scenarios", "users-mvc", "blank-name.scenario.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func (f fixture) environment(t *testing.T, url string) {
	t.Helper()
	if _, err := f.service.SaveEnvironment(context.Background(), app.SaveEnvironmentRequest{
		ProjectID: f.project, Environment: app.EnvironmentView{Name: "local", BaseURL: url},
	}); err != nil {
		t.Fatal(err)
	}
}

// request creates a pending run request and returns its id.
func (f fixture) request(t *testing.T) string {
	t.Helper()
	view, err := f.service.RequestRun(context.Background(), app.RunRequestByAgent{
		ProjectID: f.project, ScenarioID: "blank-name", Environment: "local", RequestedBy: "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	return view.ID
}

func TestAC_CL_7_TheAgentAsksAndReadsButCannotApprove(t *testing.T) {
	f := newFixture(t)
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(strings.Repeat("a", 10_000)))
	}))
	t.Cleanup(server.Close)
	f.environment(t, server.URL)
	session := connect(t, f.service, f.project)

	res, text := call(t, session, "request_run", args{"scenario_id": "blank-name", "environment": "local"})
	id := structured[struct {
		ApprovalID string `json:"approval_id"`
	}](t, res).ApprovalID
	approvals, err := f.service.ListApprovals(context.Background(), app.ListApprovalsRequest{ProjectID: f.project})
	if err != nil || approvals.Total != 1 || approvals.Items[0].ID != id {
		t.Fatalf("approvals: %+v %v", approvals, err)
	}
	code := approvals.Items[0].Code
	if strings.Contains(text, code) || strings.Contains(text, `"code"`) || calls.Load() != 0 {
		t.Fatalf("the agent received a code, or %d requests were sent: %s", calls.Load(), text)
	}

	if _, err := f.service.ApproveRun(context.Background(),
		app.DecisionRequest{ProjectID: f.project, ApprovalID: id, Code: code}, nil); err != nil {
		t.Fatal(err)
	}
	res, text = call(t, session, "get_run", args{"run_id": id})
	view := structured[app.RunView](t, res)
	if res.IsError || view.Status != app.StatusFinished || view.Run == nil || calls.Load() != 1 {
		t.Fatalf("result: %s", text)
	}
	response := view.Run.Steps[0].Response
	if response == nil || !response.Truncated || len(response.Body) > 4096 || !strings.Contains(text, "cut") {
		t.Errorf("the body was not cut: %s", text)
	}
}
