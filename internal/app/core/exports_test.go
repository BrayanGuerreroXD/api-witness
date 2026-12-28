package core

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

func TestExportPostmanWritesAndProtectsFiles(t *testing.T) {
	const token = "s3cret-token-value"
	f := newRunFixture(t, app.AuthView{Type: "bearer", Token: "env:API_TOKEN"})
	f.env["API_TOKEN"] = token
	ctx := context.Background()
	request := app.ExportRequest{ProjectID: f.id, ScenarioID: "create-user", Environment: "local"}

	first, err := f.ExportPostman(ctx, request)
	if err != nil || len(first.Files) != 2 || !strings.HasSuffix(first.Files[0], ".postman_collection.json") {
		t.Fatalf("export: %+v %v", first, err)
	}
	for _, file := range first.Files {
		data, err := os.ReadFile(file)
		if err != nil || !json.Valid(data) || strings.Contains(string(data), token) {
			t.Errorf("%s: %v", file, err)
		}
	}
	// The same content needs no permission; another content does.
	if _, err := f.ExportPostman(ctx, request); err != nil {
		t.Errorf("same export: %v", err)
	}
	write(t, first.Files[0], "mine")
	_, err = f.ExportPostman(ctx, request)
	wantCode(t, err, app.CodeAlreadyExists)
	request.Overwrite = true
	if _, err := f.ExportPostman(ctx, request); err != nil {
		t.Errorf("overwrite: %v", err)
	}

	request.Out = filepath.Join(t.TempDir(), "users.json")
	named, err := f.ExportPostman(ctx, request)
	if err != nil || named.Files[0] != request.Out ||
		filepath.Base(named.Files[1]) != "users.postman_environment.json" {
		t.Errorf("out: %+v %v", named, err)
	}
}

func TestExportPostmanCanRequireApproval(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	id := f.analyze().ID
	start := f.draft(id)
	draft, err := f.SaveScenarioDraft(ctx, app.SaveDraftRequest{
		ProjectID: id, ScenarioContent: app.ScenarioContent{YAML: start.YAML}, CreatedBy: "claude",
	})
	if err != nil {
		t.Fatal(err)
	}
	request := app.ExportRequest{ProjectID: id, ScenarioID: draft.ID, RequireApproved: true}
	_, err = f.ExportPostman(ctx, request)
	wantCode(t, err, app.CodeApprovalRequired)
	if _, err := f.ApproveDraft(ctx, app.ApproveDraftRequest{ProjectID: id, ScenarioID: draft.ID, Hash: draft.Hash}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.ExportPostman(ctx, request); err != nil {
		t.Errorf("approved: %v", err)
	}
}
