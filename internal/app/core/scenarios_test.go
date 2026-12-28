package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

func (f *fixture) draft(id string) app.ScenarioView {
	f.t.Helper()
	view, err := f.NewScenario(context.Background(), app.NewScenarioRequest{
		ProjectID: id, Name: "Create user", Operations: []string{operation},
	})
	if err != nil {
		f.t.Fatal(err)
	}
	return view
}

func TestNewScenarioIsValid(t *testing.T) {
	f := newFixture(t)
	view := f.draft(f.analyze().ID)
	if !view.Report.Valid || view.ID != "create-user" {
		t.Fatalf("report: %+v\n%s", view.Report, view.YAML)
	}
	for _, want := range []string{"{{$randomEmail}}", "name: Examp", "status: 201", "id: body.id"} {
		if !strings.Contains(view.YAML, want) {
			t.Errorf("missing %q in\n%s", want, view.YAML)
		}
	}
}

func TestAC_SC_8_EditingAnApprovedAgentScenarioRemovesApproval(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	id := f.analyze().ID
	content := app.ScenarioContent{YAML: "# keep me\n" + f.draft(id).YAML}
	saved, err := f.SaveScenarioDraft(ctx, app.SaveDraftRequest{ProjectID: id, ScenarioContent: content, CreatedBy: "claude"})
	if err != nil || !saved.Draft || saved.Approved || saved.CreatedBy != "agent:claude" ||
		!strings.Contains(saved.YAML, "# keep me") {
		t.Fatalf("draft: %+v %v", saved.ScenarioSummary, err)
	}
	request := app.ScenarioRequest{ProjectID: id, ScenarioID: saved.ID}
	approval := app.ApproveDraftRequest{ProjectID: id, ScenarioID: saved.ID, Hash: saved.Hash}
	_, err = f.ApproveDraft(ctx, app.ApproveDraftRequest{ProjectID: id, ScenarioID: saved.ID})
	wantCode(t, err, app.CodeInvalidInput)
	// An edit between reading and approving is refused.
	write(t, saved.File, strings.Replace(saved.YAML, "id:", "# edited\nid:", 1))
	_, err = f.ApproveDraft(ctx, approval)
	wantCode(t, err, app.CodeConflict)
	write(t, saved.File, saved.YAML)
	approved, err := f.ApproveDraft(ctx, approval)
	if err != nil || !approved.Approved || approved.Draft {
		t.Fatalf("approve: %+v %v", approved.ScenarioSummary, err)
	}
	// Edited in a text editor, even with the author removed.
	write(t, approved.File, strings.Replace(approved.YAML, "created_by: agent:claude\n", "", 1))
	view, err := f.GetScenario(ctx, request)
	if err != nil || view.Approved {
		t.Fatalf("still approved: %+v %v", view.ScenarioSummary, err)
	}
	_, err = f.ApproveDraft(ctx, approval)
	wantCode(t, err, app.CodeConflict)
	approval.Hash = view.Hash
	if again, err := f.ApproveDraft(ctx, approval); err != nil || !again.Approved {
		t.Errorf("approve again: %+v %v", again.ScenarioSummary, err)
	}
}

func TestSaveConflictsAndRejects(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	id := f.analyze().ID
	start := f.draft(id)
	saved, err := f.SaveScenario(ctx, app.SaveScenarioRequest{ProjectID: id, ScenarioContent: app.ScenarioContent{Scenario: &start.Scenario}})
	if err != nil || !saved.Approved {
		t.Fatalf("save: %+v %v", saved.ScenarioSummary, err)
	}
	write(t, saved.File, "# mine\n"+saved.YAML)
	changed := saved.Scenario
	changed.Name = "Other"
	_, err = f.SaveScenario(ctx, app.SaveScenarioRequest{
		ProjectID: id, ScenarioContent: app.ScenarioContent{Scenario: &changed}, ExpectedHash: saved.Hash,
	})
	wantCode(t, err, app.CodeConflict)
	report, err := f.ValidateScenario(ctx, app.ValidateScenarioRequest{ProjectID: id, ScenarioContent: app.ScenarioContent{YAML: "nope: 1\n"}})
	if err != nil || report.Valid || len(report.Issues) == 0 {
		t.Errorf("unreadable content: %+v %v", report, err)
	}
	if _, err := f.SaveScenarioDraft(ctx, app.SaveDraftRequest{
		ProjectID: id, ScenarioContent: app.ScenarioContent{Scenario: &changed}, CreatedBy: "agent:x",
	}); err != nil {
		t.Fatal(err)
	}
	list, err := f.ListScenarios(ctx, app.ListScenariosRequest{ProjectID: id})
	if err != nil || list.Total != 2 {
		t.Fatalf("list: %+v %v", list, err)
	}
	if err := f.RejectDraft(ctx, app.ScenarioRequest{ProjectID: id, ScenarioID: changed.ID}); err != nil {
		t.Fatal(err)
	}
	list, err = f.ListScenarios(ctx, app.ListScenariosRequest{ProjectID: id, DraftsOnly: true})
	if err != nil || list.Total != 0 {
		t.Errorf("drafts left: %+v %v", list, err)
	}
}

func TestFolderChangeMovesOrKeeps(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	id := f.analyze().ID
	start := f.draft(id)
	saved, err := f.SaveScenario(ctx, app.SaveScenarioRequest{ProjectID: id, ScenarioContent: app.ScenarioContent{YAML: start.YAML}})
	if err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(t.TempDir(), "moved")
	_, err = f.SetScenarioFolder(ctx, app.SetScenarioFolderRequest{ProjectID: id, Dir: moved})
	wantCode(t, err, app.CodeInvalidInput)
	folder, err := f.SetScenarioFolder(ctx, app.SetScenarioFolderRequest{ProjectID: id, Dir: moved, Existing: app.FolderMove})
	if err != nil || folder.Files != 1 || folder.Source != "project" {
		t.Fatalf("move: %+v %v", folder, err)
	}
	if _, err := os.Stat(saved.File); !os.IsNotExist(err) {
		t.Errorf("the old file remains: %v", err)
	}
	folder, err = f.SetScenarioFolder(ctx, app.SetScenarioFolderRequest{ProjectID: id, Dir: t.TempDir(), Existing: app.FolderKeep})
	if err != nil || folder.Files != 0 {
		t.Fatalf("keep: %+v %v", folder, err)
	}
	if _, err := os.Stat(filepath.Join(moved, filepath.Base(saved.File))); err != nil {
		t.Errorf("kept file: %v", err)
	}
	f.env["APIWITNESS_SCENARIOS_DIR"] = moved
	folder, err = f.GetScenarioFolder(ctx, app.ProjectRequest{ProjectID: id})
	if err != nil || folder.Source != "environment" || folder.Files != 1 {
		t.Errorf("environment: %+v %v", folder, err)
	}
}
