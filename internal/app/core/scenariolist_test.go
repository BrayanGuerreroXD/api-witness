package core

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// What is kept of a scenario file must follow the file.
func TestTheListOfScenariosFollowsTheFiles(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	id := f.analyze().ID
	fresh, err := f.NewScenario(ctx, app.NewScenarioRequest{ProjectID: id, Name: "First", Operations: []string{operation}})
	if err != nil {
		t.Fatal(err)
	}
	saved, err := f.SaveScenario(ctx, app.SaveScenarioRequest{ProjectID: id, ScenarioContent: app.ScenarioContent{YAML: fresh.YAML}})
	if err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	touch := func() {
		t.Helper()
		if err := os.Chtimes(saved.File, old, old); err != nil {
			t.Fatal(err)
		}
	}
	names := func() []string {
		t.Helper()
		page, err := f.ListScenarios(ctx, app.ListScenariosRequest{ProjectID: id})
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, row := range page.Items {
			out = append(out, row.Name)
		}
		return out
	}
	touch()
	for range 2 { // the second answer comes from what is kept
		if got := names(); len(got) != 1 || got[0] != "First" {
			t.Fatalf("names: %v", got)
		}
	}
	write(t, saved.File, "schema: apiwitness.scenario/v1\nid: first\nname: Second one\nsteps:\n  - id: a\n    operation: "+operation+"\n")
	old = old.Add(time.Minute)
	touch()
	if got := names(); len(got) != 1 || got[0] != "Second one" {
		t.Errorf("an edit was not seen: %v", got)
	}
	if err := os.Remove(saved.File); err != nil {
		t.Fatal(err)
	}
	if got := names(); len(got) != 0 {
		t.Errorf("a removed file is still listed: %v", got)
	}
}
