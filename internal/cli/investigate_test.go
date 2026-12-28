package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

const agentText = "ev\x1b[2Jil\u202e"

type investigateFake struct {
	*fake
	accepted bool
	ran      []app.InvestigateRequest
	writes   []app.AgentConfigRequest
}

func (f *investigateFake) ListAgents(context.Context) ([]app.AgentStatus, error) {
	return []app.AgentStatus{{Name: "claude", Installed: true, Version: "1", Tested: true}}, nil
}

func (f *investigateFake) GetConsent(context.Context, app.ConsentRequest) (app.ConsentView, error) {
	return app.ConsentView{Agent: "claude", Accepted: f.accepted, Notice: "code goes to a provider"}, nil
}

func (f *investigateFake) AcceptConsent(context.Context, app.ConsentRequest) (app.ConsentView, error) {
	f.accepted = true
	return app.ConsentView{}, nil
}

func (f *investigateFake) Investigate(_ context.Context, req app.InvestigateRequest,
	_ app.ProgressFunc,
) (app.InvestigationView, error) {
	if !f.accepted {
		return app.InvestigationView{}, app.Error{Code: app.CodeConsentRequired, Message: "not accepted"}
	}
	f.ran = append(f.ran, req)
	return app.InvestigationView{ID: "i", GapID: req.GapID, Agent: "claude", Usage: agentText,
		Result: app.TraceResult{Accepted: true, TraceID: "trace-1", FactIDs: []string{"fact"}}}, nil
}

func (f *investigateFake) GetTrace(context.Context, app.TraceRequest) (app.TraceView, error) {
	step := map[string]any{"from": agentText, "to": "B", "relation": "calls",
		"cite": map[string]any{"path": "A.java", "lines": []int{1, 2}, "quote": agentText}}
	trace, _ := json.Marshal(map[string]any{"gap_id": "g", "conclusion": map[string]any{},
		"steps": []any{step}, "assumptions": []string{agentText}})
	return app.TraceView{ID: "trace-1", Agent: "claude", Model: agentText, Trace: trace}, nil
}

func (f *investigateFake) AgentConfig(_ context.Context, req app.AgentConfigRequest) (app.AgentConfigView, error) {
	f.writes = append(f.writes, req)
	return app.AgentConfigView{Content: "{}", Path: ".mcp.json", Written: req.Write}, nil
}

func (f *investigateFake) run(input string, interactive bool, args ...string) (int, string, string) {
	var out, errOut strings.Builder
	code := Run(context.Background(), Options{
		Open: func(OpenOptions) (app.Service, func() error, error) { return f, func() error { return nil }, nil },
		In:   strings.NewReader(input), Out: &out, Err: &errOut, Interactive: interactive, Dir: ".",
	}, args)
	return code, out.String(), errOut.String()
}

func TestAC_IN_3_InvestigateAsksOnceAndShowsTheTrace(t *testing.T) {
	args := []string{"investigate", "gap-1", "--agent", "claude"}
	tests := []struct {
		name, input string
		interactive bool
		code, runs  int
	}{
		{"no terminal", "y\n", false, ExitBlocked, 0},
		{"refused", "n\n", true, ExitBlocked, 0},
		{"accepted", "y\n", true, ExitOK, 1},
	}
	for _, tt := range tests {
		f := &investigateFake{fake: newFake()}
		code, out, errOut := f.run(tt.input, tt.interactive, args...)
		if code != tt.code || len(f.ran) != tt.runs {
			t.Errorf("%s: exit %d, %d runs\n%s%s", tt.name, code, len(f.ran), out, errOut)
		}
		if text := out + errOut; strings.ContainsAny(text, "\x1b\u202e") {
			t.Errorf("%s: %q", tt.name, text)
		}
		if tt.runs == 1 && (!strings.Contains(out, "Traced by agent") || !strings.Contains(out, "Assumes:") ||
			!strings.Contains(errOut, "provider")) {
			t.Errorf("output: %s%s", out, errOut)
		}
	}
}

func TestAC_CL_2_AgentCommandsMatchTheirSchema(t *testing.T) {
	for name, args := range map[string][]string{"agents": {"agents"}, "trace": {"trace", "trace-1"}} {
		f := &investigateFake{fake: newFake()}
		code, out, errOut := f.run("", false, append(args, "--json")...)
		if code != ExitOK {
			t.Fatalf("%v: %s", args, errOut)
		}
		validateData(t, name, out)
	}
}

func TestInstallWritesOnlyAfterAYesOnATerminal(t *testing.T) {
	tests := []struct {
		name, input string
		interactive bool
		code        int
		written     bool
	}{
		{"no terminal", "y\n", false, ExitBlocked, false},
		{"declined", "n\n", true, ExitFailed, false},
		{"confirmed", "y\n", true, ExitOK, true},
	}
	for _, tt := range tests {
		f := &investigateFake{fake: newFake()}
		code, out, errOut := f.run(tt.input, tt.interactive, "mcp", "install", "claude", "--write")
		written := len(f.writes) > 0 && f.writes[len(f.writes)-1].Write
		if code != tt.code || written != tt.written {
			t.Errorf("%s: exit %d written %t\n%s%s", tt.name, code, written, out, errOut)
		}
	}
}

func TestNoTraceIsNotShownAsRejected(t *testing.T) {
	var out strings.Builder
	printInvestigation(&out, app.InvestigationView{
		NoAnswer: true, CannotShow: agentText, AgentWords: "first\r\n" + agentText,
	}, nil)
	text := out.String()
	for _, want := range []string{"gave no answer", "cannot show it", "untrusted, not a fact", "  > first"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q lacks %q", text, want)
		}
	}
	if strings.Contains(text, "No trace was accepted") || strings.ContainsAny(text, "\x1b\u202e\r") {
		t.Errorf("output: %q", text)
	}
}
