package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

type billedFake struct{ *fake }

func (billedFake) ListAgents(context.Context) ([]app.AgentStatus, error) {
	return []app.AgentStatus{
		{Name: "claude", Installed: true, Tested: true, Billing: "uses your Claude subscription"},
		{Name: "opencode", Installed: true, Tested: true, Blocked: "not launched: cannot be told"},
	}, nil
}

func TestAgentsSaysWhoPays(t *testing.T) {
	f := newFake()
	var out, errOut bytes.Buffer
	options := f.options(invocation{}, &out, &errOut)
	options.Open = func(OpenOptions) (app.Service, func() error, error) {
		return billedFake{f}, func() error { return nil }, nil
	}
	if code := Run(t.Context(), options, []string{"agents"}); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	got := out.String()
	for _, want := range []string{"BILLING", "uses your Claude subscription", "not launched: cannot be told"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}
