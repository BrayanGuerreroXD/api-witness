package security_test

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

func TestAC_SE_4_DeletingAProjectLeavesNothingOfIt(t *testing.T) {
	const name = "zz-deleted-project"
	for _, scenarios := range []bool{false, true} {
		t.Run(map[bool]string{false: "scenarios kept", true: "scenarios too"}[scenarios], func(t *testing.T) {
			ctx := context.Background()
			service, paths := newService(t)
			root := project(t, name, nil)
			id := analyze(t, service, root)
			if _, err := service.SaveEnvironment(ctx, app.SaveEnvironmentRequest{ProjectID: id,
				Environment: app.EnvironmentView{Name: "local", BaseURL: "http://127.0.0.1:1"}}); err != nil {
				t.Fatal(err)
			}
			if _, err := service.SaveScenario(ctx, app.SaveScenarioRequest{
				ProjectID: id, ScenarioContent: app.ScenarioContent{YAML: echoScenarioWithBody},
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := service.AcceptConsent(ctx, app.ConsentRequest{ProjectID: id, Agent: "claude"}); err != nil {
				t.Fatal(err)
			}
			if _, err := service.RequestRun(ctx, app.RunRequestByAgent{
				ProjectID: id, ScenarioID: "echo", Environment: "local", RequestedBy: "agent",
			}); err != nil {
				t.Fatal(err)
			}
			// What a killed process leaves behind.
			home := filepath.Dir(paths.ConfigFile)
			write(t, filepath.Join(paths.DataDir, "investigations", "run-1", "control", "mcp.json"),
				`{"args":["mcp","--project","`+id+`"]}`)
			write(t, paths.ConfigFile+".123.tmp", "projects: {"+id+": {}}")

			if err := service.DeleteProject(ctx, app.DeleteProjectRequest{
				ProjectID: id, DeleteScenarios: scenarios,
			}); err != nil {
				t.Fatal(err)
			}
			kept := false
			for path, data := range filesUnder(t, home) {
				if !scenarios && strings.HasSuffix(path, ".scenario.yaml") {
					kept = true
					continue
				}
				if strings.Contains(path, name) || bytes.Contains(data, []byte(name)) {
					t.Errorf("%s still names the project", path)
				}
				if strings.HasSuffix(path, "-wal") || strings.HasSuffix(path, ".db") || strings.HasSuffix(path, ".bak") {
					t.Errorf("a database file is left: %s", path)
				}
			}
			if kept == scenarios {
				t.Errorf("scenario kept = %v with delete_scenarios = %v", kept, scenarios)
			}
		})
	}
}
