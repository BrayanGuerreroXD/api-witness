package reader

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

func TestRelevant(t *testing.T) {
	java := Options{Languages: []syntax.Language{syntax.Java}}
	read := []string{
		"A.java", "pom.xml", "app/build.gradle", "settings.gradle.kts", "gradle.properties",
		"package.json", "tsconfig.app.json", "pyproject.toml", "requirements-dev.txt", "setup.cfg", "setup.py",
		"gradle/libs.versions.toml", "application.yaml", "src/main/resources/mapper.xml",
		"openapi.json", "api/swagger.yaml",
	}
	ignored := []string{
		"logo.png", "README.md", "Makefile", "web/app.ts", "web/app.js", "tool.py",
		"data.json", "notes.txt", "layout.xml", "openapi.png",
	}
	for _, name := range read {
		if !java.relevant(name) {
			t.Errorf("%s is not read", name)
		}
	}
	for _, name := range ignored {
		if java.relevant(name) {
			t.Errorf("%s is read", name)
		}
	}
	ts := Options{Languages: []syntax.Language{syntax.TypeScript}}
	if !ts.relevant("a.tsx") || !(Options{}).relevant("web/app.js") {
		t.Error("TSX goes with TypeScript, and no language means all")
	}
}

func TestOtherFilesAreCountedAndNeverOpened(t *testing.T) {
	dir := writeProject(t, map[string]string{
		"A.java": "class A {}", "setup.py": "x = 1", "web/a.ts": "export const a = 1", "img/logo.png": "x",
	})
	root := openRoot(t, dir)
	// Opening it would report it as unreadable.
	lockFile(t, filepath.Join(root.Dir(), "img", "logo.png"))
	cache := NewMemoryCache()
	opts := Options{Languages: []syntax.Language{syntax.Java}}
	ix, err := Build(context.Background(), root, opts, cache, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := ix.Files(); !slices.Equal(got, []string{"A.java", "setup.py"}) {
		t.Errorf("files = %v", got)
	}
	if got := ix.Skipped(); !slices.Equal(got, []Skipped{{Reason: SkipNotRelevant, Count: 2}}) {
		t.Errorf("skipped = %v", got)
	}
	if f, _ := ix.File("setup.py"); f.Tree != nil || cache.Stats().Parsed != 1 {
		t.Errorf("parsed %d files", cache.Stats().Parsed)
	}
	got, err := Digest(context.Background(), root, opts)
	if err != nil || got != ix.Digest() {
		t.Errorf("Digest = %s, %v; want %s", got, err, ix.Digest())
	}
}

func TestReadFile(t *testing.T) {
	root := openRoot(t, writeProject(t, map[string]string{
		"docs/notes.md": "hi", ".env": "A=1", "node_modules/x.js": "x", "bin.dat": "a\x00",
	}))
	tests := []struct {
		rel, want string
		reason    SkipReason
		missing   bool
	}{
		{rel: "docs/notes.md", want: "hi"},
		{rel: ".env", reason: SkipSecret},
		{rel: "node_modules/x.js", reason: SkipExcluded},
		{rel: "bin.dat", reason: SkipBinary},
		{rel: "Docs/notes.md", missing: true},
		{rel: "docs", missing: true},
		{rel: "docs/notes.md/x", missing: true},
		{rel: "nothing", missing: true},
	}
	for _, tt := range tests {
		content, reason, err := ReadFile(root, tt.rel, Options{})
		if string(content) != tt.want || reason != tt.reason || errors.Is(err, fs.ErrNotExist) != tt.missing {
			t.Errorf("ReadFile(%q) = %q, %q, %v", tt.rel, content, reason, err)
		}
	}
}
