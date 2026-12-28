package cli

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

const hostile = "evil\x1b[2J\x1b]0;x\x07\u202ename"

// reviewFake holds one draft and one pending run request written by an agent.
type reviewFake struct {
	*fake
	decisions []app.DecisionRequest
	approved  []app.ApproveDraftRequest
}

func (f *reviewFake) view() app.ScenarioView {
	return app.ScenarioView{
		ScenarioSummary: app.ScenarioSummary{
			ID: "create-user", Name: hostile, File: "create-user.yaml", CreatedBy: "agent:" + hostile, Draft: true,
		},
		YAML: "name: " + hostile + "\n", Hash: "h1", Report: app.ValidationReport{Valid: true},
	}
}

func (f *reviewFake) GetScenario(context.Context, app.ScenarioRequest) (app.ScenarioView, error) {
	return f.view(), nil
}

func (f *reviewFake) ListScenarios(context.Context, app.ListScenariosRequest) (app.Page[app.ScenarioSummary], error) {
	return app.Page[app.ScenarioSummary]{Items: []app.ScenarioSummary{f.view().ScenarioSummary}, Total: 1}, nil
}

func (f *reviewFake) ApproveDraft(_ context.Context, req app.ApproveDraftRequest) (app.ScenarioView, error) {
	f.approved = append(f.approved, req)
	return f.view(), nil
}

func (f *reviewFake) ListApprovals(context.Context, app.ListApprovalsRequest) (app.Page[app.ApprovalView], error) {
	plan := f.plan
	plan.Requests = []app.RecordedRequest{{
		Method: "POST", URL: "http://localhost/api", Body: hostile,
		Headers: map[string][]string{"X-Note": {hostile}},
	}}
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	return app.Page[app.ApprovalView]{Total: 1, Items: []app.ApprovalView{{
		ID: "request-1", State: app.StatusPending, Code: "QX7KPM", RequestedBy: hostile,
		CreatedAt: at, ExpiresAt: at.Add(15 * time.Minute), Plan: plan,
	}}}, nil
}

func (f *reviewFake) ApproveRun(_ context.Context, req app.DecisionRequest, _ app.ProgressFunc) (app.RunView, error) {
	f.decisions = append(f.decisions, req)
	return app.RunView{Status: app.StatusFinished, Run: &app.Run{ID: "run-1", State: "passed"}}, nil
}

func (f *reviewFake) run(input string, interactive bool, args ...string) (code int, stdout, stderr string) {
	var out, errOut strings.Builder
	code = Run(context.Background(), Options{
		Open: func(OpenOptions) (app.Service, func() error, error) { return f, func() error { return nil }, nil },
		In:   strings.NewReader(input), Out: &out, Err: &errOut, Interactive: interactive, Dir: ".",
	}, args)
	return code, out.String(), errOut.String()
}

func TestCL_15_ApprovingNeedsATerminalAndTheTypedCode(t *testing.T) {
	tests := []struct {
		name, input string
		interactive bool
		args        []string
		code, runs  int
	}{
		{"piped code", "QX7KPM\n", false, nil, ExitBlocked, 0},
		{"code as a flag", "", true, []string{"--code", "QX7KPM"}, ExitInvalid, 0},
		{"yes flag", "", true, []string{"--yes"}, ExitInvalid, 0},
		{"wrong code", "nope\n", true, nil, ExitFailed, 0},
		{"no answer", "", true, nil, ExitFailed, 0},
		{"typed code", "qx7kpm\n", true, nil, ExitOK, 1},
	}
	for _, tt := range tests {
		f := &reviewFake{fake: newFake()}
		args := append([]string{"approvals", "approve", "request-1"}, tt.args...)
		code, out, errOut := f.run(tt.input, tt.interactive, args...)
		if code != tt.code || len(f.decisions) != tt.runs {
			t.Errorf("%s: exit %d, %d runs\n%s%s", tt.name, code, len(f.decisions), out, errOut)
		}
	}
}

func TestAgentTextIsNeutralisedAndCodesStayHidden(t *testing.T) {
	commands := [][]string{
		{"drafts", "list"},
		{"drafts", "show", "create-user"},
		{"drafts", "show", "create-user", "--json"},
		{"drafts", "approve", "create-user"},
		{"approvals", "list"},
		{"approvals", "list", "--json"},
		{"approvals", "show", "request-1"},
		{"approvals", "show", "request-1", "--json"},
		{"approvals", "approve", "request-1"},
	}
	for _, args := range commands {
		f := &reviewFake{fake: newFake()}
		_, out, errOut := f.run("n\n", true, args...)
		if text := out + errOut; strings.ContainsAny(text, "\x1b\x07\u202e") || !strings.Contains(text, "evil") {
			t.Errorf("%v: %q", args, text)
		}
		if args[1] != "approve" && strings.Contains(out+errOut, "QX7KPM") {
			t.Errorf("%v shows the code", args)
		}
	}
}

func TestDraftApprovalSendsTheHashThatWasShown(t *testing.T) {
	f := &reviewFake{fake: newFake()}
	if code, _, _ := f.run("y\n", false, "drafts", "approve", "create-user"); code != ExitBlocked || len(f.approved) != 0 {
		t.Errorf("without a terminal: %d %v", code, f.approved)
	}
	code, _, errOut := f.run("y\n", true, "drafts", "approve", "create-user")
	if code != ExitOK || len(f.approved) != 1 || f.approved[0].Hash != "h1" {
		t.Errorf("exit %d, %+v, %s", code, f.approved, errOut)
	}
}

func TestAC_CL_2_ReviewCommandsMatchTheirSchema(t *testing.T) {
	tests := map[string][]string{
		"drafts-list": {"drafts", "list"}, "drafts-show": {"drafts", "show", "create-user"},
		"approvals-list": {"approvals", "list"}, "approvals-show": {"approvals", "show", "request-1"},
	}
	for name, args := range tests {
		f := &reviewFake{fake: newFake()}
		code, out, errOut := f.run("", false, append(args, "--json")...)
		if code != ExitOK {
			t.Fatalf("%v: %s", args, errOut)
		}
		validateData(t, name, out)
	}
}
