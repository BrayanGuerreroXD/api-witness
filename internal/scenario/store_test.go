package scenario

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func scenarioText(id string) string {
	return "# kept\nschema: apiwitness.scenario/v1\nid: " + id + "\nname: n\nsteps:\n  - id: s\n    operation: GET /a\n"
}

func TestAC_SC_1_StoreSaveUnchangedKeepsFile(t *testing.T) {
	ctx := context.Background()
	store := NewStore(t.TempDir())
	path := filepath.Join(store.Dir(), "register-and-fetch-user.scenario.yaml")
	write(t, path, specExample)
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	f, err := store.Read(ctx, "register-and-fetch-user", false)
	if err != nil || f.Problem != nil {
		t.Fatal(err, f.Problem)
	}
	saved, err := store.Save(ctx, f.Document.Scenario, SaveOptions{ExpectedHash: f.Hash})
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil || saved.Hash != f.Hash || read(t, path) != specExample || !after.ModTime().Equal(before.ModTime()) {
		t.Errorf("the file was touched (%v)", err)
	}
}

func TestAC_SC_1_ExternalEditRefusesSave(t *testing.T) {
	ctx := context.Background()
	store := NewStore(filepath.Join(t.TempDir(), "new"))
	created, err := store.Save(ctx, Scenario{Schema: SchemaV1, ID: "a", Name: "n", Steps: []Step{{ID: "s", Operation: "GET /a"}}}, SaveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Save(ctx, created.Document.Scenario, SaveOptions{}); !errors.Is(err, ErrExists) {
		t.Errorf("second create: %v", err)
	}

	edited := scenarioText("a")
	write(t, created.Path, edited)
	wanted := created.Document.Scenario
	wanted.Name = "mine"
	var conflict *ConflictError
	_, err = store.Save(ctx, wanted, SaveOptions{ExpectedHash: created.Hash})
	if !errors.As(err, &conflict) || string(conflict.Current) != edited || !strings.Contains(string(conflict.Proposed), "mine") {
		t.Fatalf("err = %v", err)
	}
	if read(t, created.Path) != edited {
		t.Error("the edit was overwritten")
	}

	if err := os.Remove(created.Path); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Save(ctx, wanted, SaveOptions{ExpectedHash: created.Hash}); !errors.As(err, &conflict) || conflict.Current != nil {
		t.Errorf("removed file: %v", err)
	}
}

func TestReplaceChecksAgainBeforeWriting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.scenario.yaml")
	write(t, path, "changed")
	var conflict *ConflictError
	if err := replaceFile(path, Hash([]byte("opened")), []byte("new")); !errors.As(err, &conflict) {
		t.Fatalf("err = %v", err)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 || read(t, path) != "changed" {
		t.Errorf("left behind: %v %v", entries, err)
	}
}

func TestSaveTextAndCommentLoss(t *testing.T) {
	ctx := context.Background()
	store := NewStore(t.TempDir())
	first, err := store.SaveText(ctx, []byte(scenarioText("a")), SaveOptions{})
	if err != nil || read(t, first.Path) != scenarioText("a") {
		t.Fatal(err)
	}
	without := strings.TrimPrefix(scenarioText("a"), "# kept\n")
	if _, err := store.SaveText(ctx, []byte(without), SaveOptions{ExpectedHash: first.Hash}); !errors.Is(err, ErrCommentLoss) {
		t.Errorf("err = %v", err)
	}
	if _, err := store.SaveText(ctx, []byte(without), SaveOptions{ExpectedHash: first.Hash, AllowCommentLoss: true}); err != nil {
		t.Error(err)
	}
	if _, err := store.SaveText(ctx, []byte("origin: declared"), SaveOptions{}); err == nil {
		t.Error("saved an invalid file")
	}
}

func TestFileNamesStayInTheFolder(t *testing.T) {
	store := NewStore(t.TempDir())
	for _, id := range []string{"", "..", "../x", `a\b`, "a/b", "c:", "A", "a.b", "con", "nul", strings.Repeat("a", 101)} {
		if _, err := store.Read(context.Background(), id, false); !errors.Is(err, ErrInvalidID) {
			t.Errorf("%q: %v", id, err)
		}
	}
	if _, err := store.Read(context.Background(), "none", false); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
}

func TestListAndApprove(t *testing.T) {
	ctx := context.Background()
	store := NewStore(t.TempDir())
	write(t, filepath.Join(store.Dir(), "b.scenario.yaml"), "origin: declared\n")
	write(t, filepath.Join(store.Dir(), "c.scenario.yaml"), scenarioText("other"))
	write(t, filepath.Join(store.Dir(), "notes.txt"), "x")
	draft, err := store.SaveText(ctx, []byte(scenarioText("a")), SaveOptions{Draft: true})
	if err != nil {
		t.Fatal(err)
	}
	list, err := store.List(ctx)
	if err != nil || len(list) != 3 || list[0].ID != "b" || list[0].Problem == nil || list[1].Problem == nil || !list[2].Draft {
		t.Fatalf("list = %+v, %v", list, err)
	}

	var conflict *ConflictError
	if _, err := store.Approve(ctx, "a", "sha256:old"); !errors.As(err, &conflict) {
		t.Errorf("stale approval: %v", err)
	}
	approved, err := store.Approve(ctx, "a", draft.Hash)
	if err != nil || approved.Draft || approved.Hash != draft.Hash {
		t.Fatal(approved, err)
	}
	if _, err := os.Stat(draft.Path); !errors.Is(err, os.ErrNotExist) {
		t.Error("the draft remains")
	}

	draft, err = store.SaveText(ctx, []byte(scenarioText("a")+"# newer\n"), SaveOptions{Draft: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Approve(ctx, "a", draft.Hash); !errors.Is(err, ErrExists) {
		t.Errorf("err = %v", err)
	}
	if read(t, approved.Path) != scenarioText("a") {
		t.Error("overwritten")
	}
}

func TestMoveAcrossVolumesCopies(t *testing.T) {
	dir := t.TempDir()
	source, target := filepath.Join(dir, "s"), filepath.Join(dir, "t")
	write(t, source, "data")
	f := diskFiles()
	f.link = func(string, string) error { return errors.New("different volume") }
	if err := f.move(source, target); err != nil || read(t, target) != "data" {
		t.Fatal(err)
	}
	write(t, source, "other")
	if err := f.move(source, target); !errors.Is(err, ErrExists) || read(t, target) != "data" || read(t, source) != "other" {
		t.Errorf("err = %v", err)
	}
}
