package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

func TestAC_RD_6_UnchangedProjectParsesNothing(t *testing.T) {
	f := newFixture(t)
	first := f.analyze()
	before := f.caches[first.ID].Stats()
	second := f.analyze()
	if after := f.caches[first.ID].Stats(); after != before || before.Parsed != 1 {
		t.Errorf("same process parsed again: %+v then %+v", before, after)
	}
	other := newService(t, f.options)
	if _, err := other.Analyze(context.Background(), app.AnalyzeRequest{Path: f.root}, nil); err != nil {
		t.Fatal(err)
	}
	if len(other.caches) != 0 {
		t.Errorf("a second process built an index: %+v", other.caches[first.ID].Stats())
	}
	if second.ID != "users" || second.Operations != 1 || second.Facts != 12 || second.AnalyzedAt.IsZero() {
		t.Errorf("unexpected view: %+v", second)
	}
}

func TestAC_RD_7_CancelledAnalysisKeepsTheResults(t *testing.T) {
	f := newFixture(t)
	before := f.analyze()
	write(t, filepath.Join(f.root, "src", "more.py"), "x = 1\n")
	ctx, cancel := context.WithCancel(context.Background())
	f.pack.cancel = cancel
	_, err := f.Analyze(ctx, app.AnalyzeRequest{Path: f.root}, nil)
	wantCode(t, err, app.CodeCancelled)
	f.pack.cancel = nil
	view, err := f.GetProject(context.Background(), app.ProjectRequest{ProjectID: before.ID})
	if err != nil || view.Facts != before.Facts {
		t.Errorf("results changed: %+v %v", view, err)
	}

	// A new project that is cancelled is not registered.
	ctx, cancel = context.WithCancel(context.Background())
	f.pack.cancel = cancel
	other := filepath.Join(t.TempDir(), "other")
	write(t, filepath.Join(other, "a.py"), "x = 1\n")
	_, err = f.Analyze(ctx, app.AnalyzeRequest{Path: other}, nil)
	wantCode(t, err, app.CodeCancelled)
	list, err := f.ListProjects(context.Background(), app.PageRequest{})
	if err != nil || list.Total != 1 {
		t.Errorf("projects: %+v %v", list, err)
	}
}

func TestProjectIDsResolveAndDelete(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.analyze()
	twin := filepath.Join(t.TempDir(), "Users")
	write(t, filepath.Join(twin, "a.py"), "x = 1\n")
	view, err := f.Analyze(ctx, app.AnalyzeRequest{Path: twin}, nil)
	if err != nil || view.ID != "Users-2" || view.Name != "Users" {
		t.Fatalf("collision: %+v %v", view, err)
	}
	found, err := f.ResolveProject(ctx, app.ResolveProjectRequest{Path: filepath.Join(f.root, "src")})
	if err != nil || found.ID != "users" {
		t.Errorf("resolve: %+v %v", found, err)
	}
	_, err = f.ResolveProject(ctx, app.ResolveProjectRequest{Path: t.TempDir()})
	wantCode(t, err, app.CodeProjectNotFound)

	saved, err := f.NewScenario(ctx, app.NewScenarioRequest{ProjectID: "users", Name: "Keep", Operations: []string{operation}})
	if err != nil {
		t.Fatal(err)
	}
	stored, err := f.SaveScenario(ctx, app.SaveScenarioRequest{ProjectID: "users", ScenarioContent: app.ScenarioContent{YAML: saved.YAML}})
	if err != nil {
		t.Fatal(err)
	}
	database, _ := f.options.Paths.ProjectDatabase("users")
	if err := f.DeleteProject(ctx, app.DeleteProjectRequest{ProjectID: "users"}); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]bool{database: false, stored.File: true, f.root: true} {
		if _, err := os.Stat(path); (err == nil) != want {
			t.Errorf("%s exists: want %v", path, want)
		}
	}
	f.analyze()
	if err := f.DeleteProject(ctx, app.DeleteProjectRequest{ProjectID: "users", DeleteScenarios: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(f.options.Paths.UserRoot, "users")); !os.IsNotExist(err) {
		t.Errorf("the project left files behind: %v", err)
	}
}
