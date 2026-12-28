package core

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/packs"
	"github.com/BrayanGuerreroXD/api-witness/internal/runner"
)

func (f *runFixture) ask() app.ApprovalView {
	f.t.Helper()
	view, err := f.RequestRun(context.Background(), app.RunRequestByAgent{
		ProjectID: f.id, ScenarioID: "create-user", Environment: "local", RequestedBy: "agent",
	})
	if err != nil {
		f.t.Fatal(err)
	}
	return view
}

func (f *runFixture) decision(view app.ApprovalView) app.DecisionRequest {
	return app.DecisionRequest{ProjectID: f.id, ApprovalID: view.ID, Code: view.Code}
}

func (f *runFixture) state(id string) app.RunView {
	f.t.Helper()
	view, err := f.GetRun(context.Background(), app.GetRunRequest{ProjectID: f.id, RunID: id})
	if err != nil {
		f.t.Fatal(err)
	}
	return view
}

func TestAC_CL_7_NothingIsSentBeforeApprovalAndItRunsOnce(t *testing.T) {
	f := newRunFixture(t, app.AuthView{})
	ctx := context.Background()
	request := f.ask()
	if f.calls.Load() != 0 || request.State != app.StatusPending || len(request.Code) != codeLength ||
		len(request.Plan.Requests) != 2 || !strings.HasPrefix(request.Plan.BaseURL, f.url) {
		t.Fatalf("request: %+v, %d calls", request, f.calls.Load())
	}
	if again := f.ask(); again.ID != request.ID {
		t.Errorf("a second request for the same content: %s and %s", request.ID, again.ID)
	}
	wrong := f.decision(request)
	wrong.Code = "000000"
	_, err := f.ApproveRun(ctx, wrong, nil)
	wantCode(t, err, app.CodeInvalidInput)
	if got := f.state(request.ID); got.Status != app.StatusPending || f.calls.Load() != 0 {
		t.Fatalf("after a wrong code: %+v", got)
	}

	decision := f.decision(request)
	decision.Code = " " + strings.ToLower(decision.Code)
	view, err := f.ApproveRun(ctx, decision, nil)
	if err != nil || view.Run == nil || view.ApprovalID != request.ID || f.calls.Load() != 2 {
		t.Fatalf("approve: %+v %v, %d calls", view, err, f.calls.Load())
	}
	if got := f.state(request.ID); got.Status != app.StatusFinished || got.Run == nil || got.Run.ID != view.Run.ID {
		t.Errorf("status: %+v", got)
	}
	_, err = f.ApproveRun(ctx, decision, nil)
	wantCode(t, err, app.CodeConflict)
	if f.calls.Load() != 2 {
		t.Errorf("the approval ran twice")
	}
}

func TestAC_CL_7_AChangeVoidsTheApproval(t *testing.T) {
	cases := map[string]func(t *testing.T, f *runFixture){
		"edited scenario": func(t *testing.T, f *runFixture) {
			view, err := f.GetScenario(context.Background(), app.ScenarioRequest{ProjectID: f.id, ScenarioID: "create-user"})
			if err != nil {
				t.Fatal(err)
			}
			write(t, view.File, strings.Replace(view.YAML, "name: Ann", "name: Eve", 1))
		},
		"removed scenario": func(t *testing.T, f *runFixture) {
			view, err := f.GetScenario(context.Background(), app.ScenarioRequest{ProjectID: f.id, ScenarioID: "create-user"})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(view.File); err != nil {
				t.Fatal(err)
			}
		},
		"changed environment": func(t *testing.T, f *runFixture) {
			_, err := f.SaveEnvironment(context.Background(), app.SaveEnvironmentRequest{
				ProjectID:   f.id,
				Environment: app.EnvironmentView{Name: "local", BaseURL: f.url + "/other"},
			})
			if err != nil {
				t.Fatal(err)
			}
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			f := newRunFixture(t, app.AuthView{})
			request := f.ask()
			change(t, f)
			_, err := f.ApproveRun(context.Background(), f.decision(request), nil)
			wantCode(t, err, app.CodeApprovalExpired)
			if got := f.state(request.ID); got.Status != app.StatusExpired || f.calls.Load() != 0 {
				t.Errorf("status %+v, %d calls", got, f.calls.Load())
			}
		})
	}
}

func TestRunRequestsExpireAreRejectedAndListed(t *testing.T) {
	f := newRunFixture(t, app.AuthView{})
	ctx := context.Background()
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	f.opts.Now = func() time.Time { return now }

	first := f.ask()
	if first.ExpiresAt.Sub(first.CreatedAt) != 15*time.Minute {
		t.Errorf("lifetime: %v", first.ExpiresAt.Sub(first.CreatedAt))
	}
	now = now.Add(15 * time.Minute)
	_, err := f.ApproveRun(ctx, f.decision(first), nil)
	wantCode(t, err, app.CodeApprovalExpired)
	if got := f.state(first.ID); got.Status != app.StatusExpired {
		t.Errorf("status: %+v", got)
	}

	second := f.ask()
	if err := f.RejectRun(ctx, f.decision(second)); err != nil {
		t.Fatal(err)
	}
	wantCode(t, f.RejectRun(ctx, f.decision(second)), app.CodeConflict)
	_, err = f.ApproveRun(ctx, f.decision(second), nil)
	wantCode(t, err, app.CodeConflict)

	all, err := f.ListApprovals(ctx, app.ListApprovalsRequest{ProjectID: f.id})
	rejected, errRejected := f.ListApprovals(ctx, app.ListApprovalsRequest{ProjectID: f.id, State: app.StatusRejected})
	if err != nil || errRejected != nil || all.Total != 2 || rejected.Total != 1 || rejected.Items[0].ID != second.ID {
		t.Errorf("list: %+v %+v %v %v", all, rejected, err, errRejected)
	}
	_, err = f.ApproveRun(ctx, app.DecisionRequest{ProjectID: f.id, ApprovalID: "request-none"}, nil)
	wantCode(t, err, app.CodeNotFound)
	if f.calls.Load() != 0 {
		t.Errorf("%d requests were sent", f.calls.Load())
	}
}

func TestARequestNeedsAnApprovedScenario(t *testing.T) {
	f := newRunFixture(t, app.AuthView{})
	ctx := context.Background()
	draft := strings.Replace(createUser, "id: create-user", "id: agent-made", 1)
	if _, err := f.SaveScenarioDraft(ctx, app.SaveDraftRequest{
		ProjectID: f.id, CreatedBy: "agent", ScenarioContent: app.ScenarioContent{YAML: draft},
	}); err != nil {
		t.Fatal(err)
	}
	_, err := f.RequestRun(ctx, app.RunRequestByAgent{
		ProjectID: f.id, ScenarioID: "agent-made", Environment: "local", RequestedBy: "agent",
	})
	wantCode(t, err, app.CodeApprovalRequired)
}

// The variables that turn a test process into a second approver.
const (
	approveEnv = "APIWITNESS_TEST_APPROVE" // project,id,code
	startEnv   = "APIWITNESS_TEST_START"   // a file that starts the race
)

// TestHelperApprover is not a test: it is the other process of the next one.
func TestHelperApprover(t *testing.T) {
	values := strings.Split(os.Getenv(approveEnv), ",")
	if len(values) != 3 {
		return
	}
	paths, err := config.DefaultPaths()
	if err != nil {
		t.Fatal(err)
	}
	registry := &packs.Registry{}
	if err := registry.Register(&fakePack{}); err != nil {
		t.Fatal(err)
	}
	service := newService(t, Options{Paths: paths, Registry: registry})
	write(t, os.Getenv(startEnv)+"."+strconv.Itoa(os.Getpid()), "ready")
	for deadline := time.Now().Add(time.Minute); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if _, err := os.Stat(os.Getenv(startEnv)); err == nil {
			break
		}
	}
	_, err = service.ApproveRun(context.Background(),
		app.DecisionRequest{ProjectID: values[0], ApprovalID: values[1], Code: values[2]}, nil)
	switch {
	case err == nil:
		t.Log("approved")
	case errors.Is(err, app.Error{Code: app.CodeConflict}):
		t.Log("too late")
	default:
		t.Fatal(err)
	}
}

func TestTwoProcessesApprovingAtOnceRunOnce(t *testing.T) {
	f := newRunFixture(t, app.AuthView{})
	request := f.ask()
	start := filepath.Join(t.TempDir(), "start")
	var outputs [2]strings.Builder
	var processes [2]*exec.Cmd
	for i := range processes {
		cmd := exec.Command(os.Args[0], "-test.run=^TestHelperApprover$", "-test.v")
		cmd.Env = append(os.Environ(), approveEnv+"="+f.id+","+request.ID+","+request.Code, startEnv+"="+start)
		cmd.Stdout, cmd.Stderr = &outputs[i], &outputs[i]
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		processes[i] = cmd
	}
	for deadline := time.Now().Add(time.Minute); ; time.Sleep(5 * time.Millisecond) {
		if ready, err := filepath.Glob(start + ".*"); err == nil && len(ready) == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the processes did not start")
		}
	}
	write(t, start, "go")
	for i, cmd := range processes {
		if err := cmd.Wait(); err != nil {
			t.Errorf("process %d: %v\n%s", i, err, outputs[i].String())
		}
	}
	all := outputs[0].String() + outputs[1].String()
	if strings.Count(all, ": approved") != 1 || strings.Count(all, "too late") != 1 || f.calls.Load() != 2 {
		t.Errorf("%d requests sent\n%s", f.calls.Load(), all)
	}
}

func TestARunningRequestOfADeadProcessEndsWithoutAResult(t *testing.T) {
	f := newRunFixture(t, app.AuthView{})
	ctx := context.Background()
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	f.opts.Now = func() time.Time { return now }
	request := f.ask()
	// The approver claimed the request and then died.
	_, db, err := f.open(ctx, f.id)
	if err != nil {
		t.Fatal(err)
	}
	if won, err := db.decide(ctx, request.ID, app.StatusRunning, now); err != nil || !won {
		t.Fatal(won, err)
	}
	longest := 2*runner.DefaultTimeout + runMargin // the scenario has two steps
	now = now.Add(longest - time.Second)
	if got := f.state(request.ID); got.Status != app.StatusRunning || got.Note != "" {
		t.Errorf("too early: %+v", got)
	}
	now = now.Add(time.Second)
	got := f.state(request.ID)
	if got.Status != app.StatusFinished || got.Run != nil || got.Note != lostRunNote {
		t.Errorf("status: %+v", got)
	}
	list, err := f.ListApprovals(ctx, app.ListApprovalsRequest{ProjectID: f.id, State: app.StatusFinished})
	if err != nil || list.Total != 1 {
		t.Errorf("list: %+v %v", list, err)
	}
	_, err = f.ApproveRun(ctx, f.decision(request), nil)
	wantCode(t, err, app.CodeConflict)
}
