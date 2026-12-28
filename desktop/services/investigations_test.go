package services

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/app/core"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/investigate/agents"
	"github.com/BrayanGuerreroXD/api-witness/internal/investigate/fakeagent"
)

// TestStoppingAnInvestigationEndsTheAgent runs the fake agent, which would
// sleep for a minute, and stops it from the window.
func TestStoppingAnInvestigationEndsTheAgent(t *testing.T) {
	ctx := context.Background()
	fake := fakeagent.Build(t)
	t.Setenv(config.HomeEnv, t.TempDir())
	paths, err := config.DefaultPaths()
	if err != nil {
		t.Fatal(err)
	}
	service, err := core.New(core.Options{Paths: paths, ServerPath: fake, Agents: []agents.Adapter{
		agents.Claude{LookPath: func(string) (string, error) { return fake, nil }},
	}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = service.Close() })
	folder := filepath.Join(t.TempDir(), "shop")
	if err := os.CopyFS(folder, os.DirFS(filepath.Join("..", "..", "testdata", "spring", "ambiguous"))); err != nil {
		t.Fatal(err)
	}
	project, err := service.Analyze(ctx, app.AnalyzeRequest{Path: folder}, nil)
	if err != nil {
		t.Fatal(err)
	}
	gaps, err := service.ListGaps(ctx, app.ListGapsRequest{ProjectID: project.ID})
	if err != nil || len(gaps.Items) == 0 {
		t.Fatalf("gaps %+v %v", gaps, err)
	}

	started := make(chan InvestigationProgress, 16)
	binding := NewInvestigations(service, func(_ string, data any) {
		if event := data.(InvestigationProgress); event.Progress.Stage == "running" {
			started <- event
		}
	})
	consent := app.ConsentRequest{ProjectID: project.ID, Agent: "claude"}
	if view, err := binding.AcceptConsent(ctx, consent); err != nil || !view.Accepted || view.Notice == "" {
		t.Fatalf("consent %+v %v", view, err)
	}
	t.Setenv(fakeagent.EnvSleep, "1m")
	request := app.InvestigateRequest{ProjectID: project.ID, GapID: gaps.Items[0].ID, Agent: "claude"}

	for name, stop := range map[string]func(){
		"the stop button": func() { binding.Stop("op") },
		"quitting":        binding.StopAll,
	} {
		done := make(chan error, 1)
		go func() {
			_, err := binding.Investigate(ctx, "op", request)
			done <- err
		}()
		select {
		case event := <-started:
			if event.OperationID != "op" {
				t.Errorf("%s: progress of %q", name, event.OperationID)
			}
		case err := <-done:
			t.Fatalf("%s: ended before it ran: %v", name, err)
		}
		stop()
		select {
		case err := <-done:
			if !errors.Is(err, app.Error{Code: app.CodeCancelled}) {
				t.Errorf("%s: %v", name, err)
			}
		case <-time.After(20 * time.Second):
			t.Fatalf("%s: the agent was not ended", name)
		}
	}
}
