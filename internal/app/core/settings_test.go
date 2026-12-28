package core

import (
	"context"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

func TestConfigChangesAreSeenByAnotherService(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	id := f.analyze().ID
	other := newService(t, f.options)
	start, err := other.Changes(ctx, app.ChangesRequest{ProjectID: id})
	if err != nil {
		t.Fatal(err)
	}
	for key, value := range map[string]string{
		keyHistoryRuns: "7", keyHistoryDays: "3", keyAgentTimeout: "90s",
		keyExportsDir: t.TempDir(), keyScenariosDir: t.TempDir(),
	} {
		if _, err := f.SetConfig(ctx, app.SetConfigRequest{ProjectID: id, Key: key, Value: value}); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
	}
	theme, editor := "dark", "code"
	if _, err := f.UpdateSettings(ctx, app.UpdateSettingsRequest{ProjectID: id, Theme: &theme, Editor: &editor}); err != nil {
		t.Fatal(err)
	}
	environment := app.EnvironmentView{Name: "local", BaseURL: "http://127.0.0.1:8080", Auth: app.AuthView{Type: "bearer", Token: "env:TOKEN"}}
	if _, err := f.SaveEnvironment(ctx, app.SaveEnvironmentRequest{ProjectID: id, Environment: environment}); err != nil {
		t.Fatal(err)
	}
	got, err := other.GetSettings(ctx, app.ProjectRequest{ProjectID: id})
	if err != nil || got.HistoryMaxRuns != 7 || got.HistoryMaxDays != 3 || got.AgentTimeoutSeconds != 90 ||
		got.Theme != theme || got.Editor != editor || got.ScenarioFolder.Source != "project" || len(got.Environments) != 1 {
		t.Errorf("settings: %+v %v", got, err)
	}
	entries, err := other.ListConfig(ctx, app.ProjectRequest{ProjectID: id})
	if err != nil || len(entries) != len(configKeys) {
		t.Errorf("config: %+v %v", entries, err)
	}
	after, err := other.Changes(ctx, app.ChangesRequest{ProjectID: id, SinceID: start.LastID})
	if err != nil || len(after.Changes) == 0 || after.LastID <= start.LastID {
		t.Errorf("changes: %+v %v", after, err)
	}
	if err := other.RemoveEnvironment(ctx, app.EnvironmentRequest{ProjectID: id, Name: "local"}); err != nil {
		t.Fatal(err)
	}
	wantCode(t, f.RemoveEnvironment(ctx, app.EnvironmentRequest{ProjectID: id, Name: "local"}), app.CodeNotFound)

	environment.Auth.Token = "literal"
	_, err = f.SaveEnvironment(ctx, app.SaveEnvironmentRequest{ProjectID: id, Environment: environment})
	wantCode(t, err, app.CodeInvalidInput)
	_, err = f.GetConfig(ctx, app.ConfigRequest{ProjectID: id, Key: "nope"})
	wantCode(t, err, app.CodeInvalidInput)

	report, err := other.Doctor(ctx, app.ProjectRequest{ProjectID: id})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range report.Checks {
		if !c.OK {
			t.Errorf("doctor: %+v", c)
		}
	}
}
