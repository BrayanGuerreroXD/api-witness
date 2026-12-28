package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/runner"
)

func TestAC_SC_9_AFileRunsWithoutAProject(t *testing.T) {
	const token = "s3cret-token-value"
	// The fixture only lends its server; the colleague has a service of their own.
	server := newRunFixture(t, app.AuthView{})
	options := server.options
	options.Paths.ConfigFile = filepath.Join(t.TempDir(), "config.yaml")
	options.Paths.DataDir = filepath.Join(t.TempDir(), "data")
	server.env["API_TOKEN"] = token
	colleague := newService(t, options)
	file := filepath.Join(t.TempDir(), "create-user.scenario.yaml")
	write(t, file, strings.Replace(createUser, "name: Ann", `name: "{{env.who}}"`, 1))
	ctx := context.Background()
	target := app.FileTarget{File: file, BaseURL: server.url, Token: "env:API_TOKEN", Vars: map[string]string{"who": "Ann"}}

	plan, err := colleague.PlanRun(ctx, app.PlanRunRequest{Standalone: &target})
	if err != nil || len(plan.Unproven) != 2 || plan.Note == "" || plan.AllowUnattended {
		t.Fatalf("plan: %+v %v", plan, err)
	}
	view, err := colleague.Run(ctx, app.RunRequest{Standalone: &target, ScenarioHash: plan.ScenarioHash}, nil)
	if err != nil || view.Run.State != runner.RunPassed || view.Note == "" {
		t.Fatalf("run: %+v %v", view.Run, err)
	}
	for _, a := range view.Run.Steps[0].Assertions {
		if a.Label != knowledge.LabelNeedsReview {
			t.Errorf("label = %s", a.Label)
		}
	}
	if strings.Contains(view.Run.Steps[0].Response.Body, token) {
		t.Error("the token is in the result")
	}
	for _, path := range []string{options.Paths.ConfigFile, options.Paths.DataDir} {
		if _, err := os.Stat(path); err == nil {
			t.Errorf("%s was written", path)
		}
	}

	refused := []struct {
		change func(*app.FileTarget)
		code   string
	}{
		{func(f *app.FileTarget) { f.Vars = nil }, app.CodeValidationFailed},
		{func(f *app.FileTarget) { f.Token = "literal-token" }, app.CodeInvalidInput},
		{func(f *app.FileTarget) { f.Token = "keyring:api" }, app.CodeInvalidInput},
		{func(f *app.FileTarget) { f.File += ".none" }, app.CodeNotFound},
	}
	for _, tt := range refused {
		changed := target
		tt.change(&changed)
		_, err := colleague.PlanRun(ctx, app.PlanRunRequest{Standalone: &changed})
		wantCode(t, err, tt.code)
	}
	write(t, file, "schema: apiwitness.scenario/v1\nid: a\nname: a\nsteps:\n  - id: a\n    operation: GET /a\n    request: {query: {q: \"{{never}}\"}}\n")
	_, err = colleague.PlanRun(ctx, app.PlanRunRequest{Standalone: &target})
	wantCode(t, err, app.CodeValidationFailed)
}
