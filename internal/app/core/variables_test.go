package core

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/runner"
)

func TestEnvironmentVariablesReachOnlyWhatIsDeclared(t *testing.T) {
	const secret = "quiet-value-1234"
	f := newRunFixture(t, app.AuthView{})
	f.env["TENANT_KEY"], f.env["OTHER"] = secret, "never"
	write(t, f.scenarioFile(t), strings.Replace(createUser, "name: Ann", `name: "{{env.who}}"`, 1))
	ctx := context.Background()

	_, err := f.Run(ctx, f.request(), nil)
	wantCode(t, err, app.CodeValidationFailed)
	if f.calls.Load() != 0 {
		t.Fatal("a request was sent")
	}
	environment := app.EnvironmentView{Name: "local", BaseURL: f.url, Vars: map[string]string{"who": "env:TENANT_KEY"}}
	if _, err := f.SaveEnvironment(ctx, app.SaveEnvironmentRequest{ProjectID: f.id, Environment: environment}); err != nil {
		t.Fatal(err)
	}
	view, err := f.Run(ctx, f.request(), nil)
	if err != nil || view.Run.State != runner.RunPassed {
		t.Fatalf("run: %+v %v", view.Run, err)
	}
	if body := view.Run.Steps[0].Request.Body; strings.Contains(body, secret) || !strings.Contains(body, "[masked]") {
		t.Errorf("recorded body = %s", body)
	}
	exported, err := f.ExportPostman(ctx, app.ExportRequest{ProjectID: f.id, ScenarioID: "create-user", Environment: "local"})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(exported.Files[1])
	if err != nil || !strings.Contains(string(data), `"env.who"`) || strings.Contains(string(data), secret) {
		t.Errorf("environment file: %s %v", data, err)
	}
}
