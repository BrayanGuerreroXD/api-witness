package reader

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/brayanguerrero/apiwitness/internal/project"
)

// writeProject writes files, keyed by slash path, to a temporary folder.
func writeProject(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func openRoot(t *testing.T, dir string) *project.Root {
	t.Helper()
	root, err := project.NewRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	return root
}
