package reader

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

var sample = map[string]string{
	"package.json": `{"scripts":{"preinstall":"echo x > marker","prepare":"echo x > marker"}}`,
	"setup.py":     "open('marker', 'w').write('x')\n",
	"build.gradle": "new File('marker').createNewFile()\n",
	"Makefile":     "all:\n\ttouch marker\n",
	"src/a/A.java": "package a;\nclass A {}\n",
	"app/main.py":  "def f():\n    pass\n",
	"web/x.ts":     "export const x = 1;\n",
}

// snapshot records the content and modification time of every file.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		out[path] = fmt.Sprintf("%s|%x", info.ModTime().Format(time.RFC3339Nano), data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestAC_RD_5_AC_AR_3_NothingRunsOrChanges(t *testing.T) {
	dir := writeProject(t, sample)
	before := snapshot(t, dir)
	if _, err := Build(context.Background(), openRoot(t, dir), Options{}, nil, nil); err != nil {
		t.Fatal(err)
	}
	// A marker would be a new file and change the snapshot.
	if after := snapshot(t, dir); !reflect.DeepEqual(before, after) {
		t.Errorf("project changed:\n%v\n%v", before, after)
	}
}

func TestAC_RD_6_UnchangedFilesAreNotParsedAgain(t *testing.T) {
	dir := writeProject(t, sample)
	root, cache := openRoot(t, dir), NewMemoryCache()
	var calls []Progress
	run := func() *Index {
		ix, err := Build(context.Background(), root, Options{}, cache, func(p Progress) { calls = append(calls, p) })
		if err != nil {
			t.Fatal(err)
		}
		return ix
	}
	first := run()
	parsed := cache.Stats().Parsed
	if parsed != 4 { // setup.py, A.java, main.py, x.ts
		t.Fatalf("parsed %d files", parsed)
	}
	// Nothing reads the Makefile.
	if last := calls[len(calls)-1]; last.Done != last.Total || last.Total != len(sample)-1 {
		t.Errorf("last progress = %+v", last)
	}
	second := run()
	if got := cache.Stats(); got.Parsed != parsed || got.Reused != parsed || first.Digest() != second.Digest() {
		t.Errorf("stats = %+v", got)
	}
	if err := os.WriteFile(filepath.Join(dir, "web", "x.ts"), []byte("export const y = 2;\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	third := run()
	if got := cache.Stats(); got.Parsed != parsed+1 || third.Digest() == first.Digest() {
		t.Errorf("after a change: %+v", got)
	}
}

func TestAC_RD_7_CancelStopsWithinOneSecond(t *testing.T) {
	files := map[string]string{}
	body := strings.Repeat("  public String get(int id) { return \"x\" + id; }\n", 400)
	for i := range 200 {
		files[fmt.Sprintf("src/C%d.java", i)] = fmt.Sprintf("class C%d {\n%s}\n", i, body)
	}
	root := openRoot(t, writeProject(t, files))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var cancelledAt time.Time
	ix, err := Build(ctx, root, Options{}, nil, func(Progress) {
		if cancelledAt.IsZero() {
			cancelledAt = time.Now()
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) || ix != nil {
		t.Fatalf("Build = %v, %v", ix, err)
	}
	if took := time.Since(cancelledAt); took > time.Second {
		t.Errorf("stopped after %v", took)
	}
}

func TestUnreadableFileIsReported(t *testing.T) {
	dir := writeProject(t, map[string]string{"a.java": "class A {}", "b.java": "class B {}"})
	root := openRoot(t, dir)
	lockFile(t, filepath.Join(root.Dir(), "b.java"))
	ix, err := Build(context.Background(), root, Options{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := ix.Files(); len(got) != 1 || got[0] != "a.java" {
		t.Errorf("files = %v", got)
	}
	if got := ix.Skipped(); len(got) != 1 || got[0] != (Skipped{Path: "b.java", Reason: SkipUnreadable}) {
		t.Errorf("skipped = %v", got)
	}
}

func TestSnippetsAndReferences(t *testing.T) {
	ix := build(t, map[string]string{"A.java": "class A {\r\n  int x;\r\n}\r\n", ".env": "SECRET=1"})
	if got, ok := ix.Snippet("A.java", 1, 2); !ok || got != "class A {\n  int x;" {
		t.Errorf("snippet = %q %v", got, ok)
	}
	if _, ok := ix.Snippet("A.java", 1, 4); ok {
		t.Error("snippet past the end")
	}
	s, _ := ix.Symbol("A.x")
	want := knowledge.SourceRef{Path: "A.java", StartLine: 2, EndLine: 2, Symbol: "A.x",
		Hash: knowledge.HashSnippet("  int x;")}
	if got := ix.Ref("A.java", s.Node, s.Qualified); got != want {
		t.Errorf("ref = %+v", got)
	}
	for _, path := range []string{".env", "../A.java", "missing"} {
		if _, ok := ix.TextFile(path); ok {
			t.Errorf("TextFile(%q) returned content", path)
		}
	}
}

func TestParseGaps(t *testing.T) {
	ix := build(t, map[string]string{
		"Broken.java": "class Broken {\n  void ok() {}\n  int = ;\n}\n",
		"broken.js":   "const x = = ;\n\nfunction later() { return 1 }\n\nfunction other() {}\n",
		"fine.py":     "x = 1\n",
	})
	gaps := ix.ParseGaps()
	if len(gaps) != 2 || gaps[0].Source.Path != "Broken.java" || gaps[1].Source.Path != "broken.js" ||
		gaps[0].Symbol != "" || gaps[1].Symbol != "" {
		t.Fatalf("gaps = %+v", gaps)
	}
	if got := gaps[1].Source; got.StartLine != 1 || got.EndLine < 3 {
		t.Errorf("the gap does not cover the recovered function: %+v", got)
	}
	if _, ok := ix.Symbol("Broken.Broken.ok"); ok {
		t.Error("unexpected qualified name")
	}
	for _, name := range []string{"Broken.ok", "broken#other"} {
		if _, ok := ix.Symbol(name); !ok {
			t.Errorf("%s: what can be read is kept", name)
		}
	}
}

func build(t *testing.T, files map[string]string) *Index {
	t.Helper()
	ix, err := Build(context.Background(), openRoot(t, writeProject(t, files)), Options{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return ix
}

func TestFolderReplacedByAJunctionAfterDiscoveryIsNotRead(t *testing.T) {
	outside := writeProject(t, map[string]string{"A.java": "class Secret {}"})
	dir := writeProject(t, map[string]string{"src/A.java": "class A {}"})
	root := openRoot(t, dir)
	paths, _, err := walk(context.Background(), root, Options{})
	if err != nil || len(paths) != 1 {
		t.Fatalf("walk = %v, %v", paths, err)
	}
	src := filepath.Join(dir, "src")
	if err := os.RemoveAll(src); err != nil {
		t.Fatal(err)
	}
	linkDir(t, src, outside)
	file, reason, err := load(context.Background(), root, paths[0], Options{}, NewMemoryCache(), make(chan struct{}, 1))
	if file != nil || reason != SkipOutsideRoot || err != nil {
		t.Errorf("load = %v, %q, %v", file, reason, err)
	}
}
