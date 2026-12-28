package core

import (
	"context"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

func TestAC_KM_4_FourMarksAreReadableTogether(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	id := f.analyze().ID
	db, err := f.db(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	run := knowledge.Run{RunID: "r1", StepID: "s", Operation: operation, Environment: "local", At: time.Now()}
	if _, err := db.RecordObservation(ctx, knowledge.ConditionSuccess, 500, run); err != nil {
		t.Fatal(err)
	}
	// Changing the cited lines makes the fact stale without a new analysis.
	write(t, filepath.Join(f.root, filepath.FromSlash(sourceFile)), strings.Replace(source, "201", "202", 1))
	view, err := f.GetOperation(ctx, app.OperationRequest{ProjectID: id, Operation: operation})
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, o := range view.Outcomes {
		if o.Value.Status != 201 {
			continue
		}
		found = true
		if o.Origin != knowledge.OriginDeclared || !o.Stale || len(o.Conflicts) == 0 ||
			o.Observation == nil || o.Observation.Result != knowledge.ResultContradicted {
			t.Errorf("marks: %+v", o)
		}
	}
	if !found || view.StaleFacts == 0 || view.Handler != "create" {
		t.Errorf("view: %+v", view.OperationSummary)
	}
}

func TestOperationsSchemasAndAcceptance(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	id := f.analyze().ID
	list, err := f.ListOperations(ctx, app.ListOperationsRequest{ProjectID: id, Filter: "api/users"})
	if err != nil || list.Total != 1 || list.Items[0].Method != "POST" {
		t.Fatalf("operations: %+v %v", list, err)
	}
	view, err := f.GetOperation(ctx, app.OperationRequest{ProjectID: id, Operation: operation})
	if err != nil {
		t.Fatal(err)
	}
	// User refers to itself and is listed once; Created comes from the response.
	if len(view.SchemaFields) != 4 || len(view.Constraints) != 2 || len(view.Auth) != 1 {
		t.Errorf("fields %d, constraints %d, auth %d", len(view.SchemaFields), len(view.Constraints), len(view.Auth))
	}
	accepted, err := f.AcceptHypothesis(ctx, app.FactRequest{ProjectID: id, FactID: view.Auth[0].ID})
	if err != nil || !accepted.Accepted || accepted.Origin != knowledge.OriginHypothesis {
		t.Errorf("accept: %+v %v", accepted, err)
	}
	_, err = f.AcceptHypothesis(ctx, app.FactRequest{ProjectID: id, FactID: view.Outcomes[0].ID})
	wantCode(t, err, app.CodeInvalidInput)
	_, err = f.GetOperation(ctx, app.OperationRequest{ProjectID: id, Operation: "GET /nothing"})
	wantCode(t, err, app.CodeNotFound)

	symbols, err := f.SearchSymbols(ctx, app.SearchSymbolsRequest{ProjectID: id, Query: "CRE"})
	if err != nil || symbols.Total != 1 || symbols.Items[0].StartLine != 2 {
		t.Errorf("symbols: %+v %v", symbols, err)
	}
}

func TestGetSource(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	outside := t.TempDir()
	write(t, filepath.Join(outside, "x.py"), "secret\n")
	if runtime.GOOS == "windows" {
		link := filepath.Join(f.root, "out")
		// A junction needs no privilege, unlike a symlink.
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, outside).CombinedOutput(); err != nil {
			t.Fatalf("make junction: %v %s", err, out)
		}
	}
	write(t, filepath.Join(f.root, "long.py"), strings.Repeat("x = 1\n", 250))
	id := f.analyze().ID
	get := func(path string, start int) (app.SourceView, error) {
		return f.GetSource(ctx, app.SourceRequest{ProjectID: id, Path: path, StartLine: start})
	}
	view, err := get(sourceFile, 4)
	if err != nil || view.UntrustedText != "    return ***" || view.TotalLines != 4 || view.Truncated {
		t.Errorf("excerpt: %+v %v", view, err)
	}
	view, err = get("long.py", 1)
	if err != nil || view.EndLine != 200 || !view.Truncated {
		t.Errorf("long file: %d %v %v", view.EndLine, view.Truncated, err)
	}
	refused := map[string]string{
		"../x.py": app.CodeOutsideProject, filepath.Join(outside, "x.py"): app.CodeOutsideProject,
		".env": app.CodeBlockedByPolicy, "src/../.env": app.CodeOutsideProject, "none.py": app.CodeNotFound,
	}
	if runtime.GOOS == "windows" {
		refused["out/x.py"] = app.CodeOutsideProject
	}
	for path, code := range refused {
		_, err := get(path, 1)
		t.Run(path, func(t *testing.T) { wantCode(t, err, code) })
	}
}
