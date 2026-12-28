package security_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

func TestDeletedHistoryIsGoneFromTheFiles(t *testing.T) {
	ctx := context.Background()
	service, paths := newService(t)
	id := analyze(t, service, project(t, "history", nil))
	marker := strings.Repeat("Zq9marker", 3)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		// Long enough to spill into overflow pages.
		_, _ = w.Write([]byte(strings.Repeat(marker+" ", 2000)))
	}))
	t.Cleanup(api.Close)
	if _, err := service.SaveEnvironment(ctx, app.SaveEnvironmentRequest{ProjectID: id,
		Environment: app.EnvironmentView{Name: "local", BaseURL: api.URL}}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SaveScenario(ctx, app.SaveScenarioRequest{
		ProjectID: id, ScenarioContent: app.ScenarioContent{YAML: echoScenarioWithBody},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Run(ctx, app.RunRequest{ProjectID: id, ScenarioID: "echo", Environment: "local"}, nil); err != nil {
		t.Fatal(err)
	}
	database, err := paths.ProjectDatabase(id)
	if err != nil {
		t.Fatal(err)
	}
	backup := database + ".v1-1-1.bak"
	write(t, backup, marker)

	holding := func() (names []string) {
		for path, data := range filesUnder(t, filepath.Dir(database)) {
			if bytes.Contains(data, []byte(marker)) {
				names = append(names, filepath.Base(path))
			}
		}
		return names
	}
	if len(holding()) < 2 {
		t.Fatalf("the run was not stored: %v", holding())
	}
	if err := service.DeleteHistory(ctx, app.ProjectRequest{ProjectID: id}); err != nil {
		t.Fatal(err)
	}
	if left := holding(); len(left) > 0 {
		t.Fatalf("deleted history is still in %v", left)
	}
}
