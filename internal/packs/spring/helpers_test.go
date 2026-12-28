package spring

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// write creates a project in a temporary folder.
func write(t *testing.T, files map[string]string) string {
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

func factsByID(out knowledge.Extraction) map[string]knowledge.Fact {
	byID := map[string]knowledge.Fact{}
	for _, f := range out.Facts {
		byID[f.ID] = f
	}
	return byID
}
