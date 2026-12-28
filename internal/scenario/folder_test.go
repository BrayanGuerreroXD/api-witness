package scenario

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// folderPair returns a folder with two scenarios and a draft, and an empty one.
func folderPair(t *testing.T) (from, to string, names []string) {
	t.Helper()
	from, to = t.TempDir(), filepath.Join(t.TempDir(), "new")
	names = []string{"a.scenario.yaml", "b.scenario.yaml", filepath.Join(DraftsDir, "c.scenario.yaml")}
	for _, name := range names {
		write(t, filepath.Join(from, name), name)
	}
	return from, to, names
}

func counts(t *testing.T, from, to string, wantFrom, wantTo int) {
	t.Helper()
	a, errA := CountFiles(from)
	b, errB := CountFiles(to)
	if errA != nil || errB != nil || a != wantFrom || b != wantTo {
		t.Errorf("files = %d and %d (%v %v), want %d and %d", a, b, errA, errB, wantFrom, wantTo)
	}
}

func TestAC_SC_5_MoveMovesEveryFile(t *testing.T) {
	from, to, names := folderPair(t)
	moved, err := ChangeFolder(context.Background(), from, to, FolderMove)
	if err != nil || len(moved) != 3 {
		t.Fatal(moved, err)
	}
	for _, name := range names {
		if read(t, filepath.Join(to, name)) != name {
			t.Error("wrong content in", name)
		}
	}
	counts(t, from, to, 0, 3)
}

func TestAC_SC_5_MoveNeverOverwrites(t *testing.T) {
	from, to, names := folderPair(t)
	write(t, filepath.Join(to, names[2]), "theirs")
	_, err := ChangeFolder(context.Background(), from, to, FolderMove)
	if !errors.Is(err, ErrExists) || !strings.Contains(err.Error(), "drafts/c.scenario.yaml") {
		t.Fatalf("err = %v", err)
	}
	if read(t, filepath.Join(to, names[2])) != "theirs" {
		t.Error("overwritten")
	}
	counts(t, from, to, 3, 1)
}

func TestAC_SC_5_AFailureMovesNothing(t *testing.T) {
	broken := errors.New("disk full")
	tests := map[string]func(f *files){
		"third copy fails": func(f *files) {
			n := 0
			f.create = func(path string, data []byte) error {
				if n++; n == 3 {
					return broken
				}
				return createFile(path, data)
			}
		},
		"second removal fails": func(f *files) {
			n, remove := 0, f.remove
			f.remove = func(path string) error {
				if n++; n == 2 {
					return broken
				}
				return remove(path)
			}
		},
	}
	for name, breakIt := range tests {
		t.Run(name, func(t *testing.T) {
			from, to, names := folderPair(t)
			f := diskFiles()
			breakIt(&f)
			if _, err := f.changeFolder(context.Background(), from, to, FolderMove); !errors.Is(err, broken) {
				t.Fatalf("err = %v", err)
			}
			counts(t, from, to, 3, 0)
			for _, file := range names {
				if read(t, filepath.Join(from, file)) != file {
					t.Error("wrong content in", file)
				}
			}
		})
	}
}

func TestAC_SC_5_ExternalEditWhileMovingMovesNothing(t *testing.T) {
	from, to, names := folderPair(t)
	f := diskFiles()
	f.create = func(path string, data []byte) error {
		write(t, filepath.Join(from, names[0]), "edited")
		return createFile(path, data)
	}
	if _, err := f.changeFolder(context.Background(), from, to, FolderMove); err == nil {
		t.Fatal("moved a file that changed")
	}
	counts(t, from, to, 3, 0)
}

func TestChangeFolderChoices(t *testing.T) {
	from, to, _ := folderPair(t)
	ctx := context.Background()
	if _, err := ChangeFolder(ctx, from, to, ""); !errors.Is(err, ErrChoiceRequired) {
		t.Error(err)
	}
	if _, err := ChangeFolder(ctx, from, to, "copy"); err == nil {
		t.Error("accepted an unknown choice")
	}
	if _, err := ChangeFolder(ctx, from, filepath.Join(from, DraftsDir), FolderMove); err == nil {
		t.Error("moved into its drafts")
	}
	for _, c := range [][2]string{{to, FolderKeep}, {from, FolderMove}} {
		if moved, err := ChangeFolder(ctx, from, c[0], c[1]); err != nil || moved != nil {
			t.Error(moved, err)
		}
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := ChangeFolder(cancelled, from, to, FolderMove); !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
	counts(t, from, to, 3, 0)
}
