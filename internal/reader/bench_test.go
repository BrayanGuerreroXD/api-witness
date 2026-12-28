package reader

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// benchmarkProject has 3,000 files, 600 of them sources.
func benchmarkProject() map[string]string {
	files := map[string]string{}
	for i := range 600 {
		files[fmt.Sprintf("src/main/java/p%d/C%d.java", i%20, i)] =
			fmt.Sprintf("package p%d;\nclass C%d {\n  String get(int id) { return \"x\" + id; }\n}\n", i%20, i)
	}
	for i := range 2400 {
		files[fmt.Sprintf("web/assets/a%d/f%d.svg", i%40, i)] = "<svg/>"
	}
	return files
}

func BenchmarkBuild(b *testing.B) {
	dir := b.TempDir()
	writeFiles(b, dir, benchmarkProject())
	root := openRoot(b, dir)
	for b.Loop() {
		if _, err := Build(context.Background(), root, Options{}, nil, nil); err != nil {
			b.Fatal(err)
		}
	}
}

// The limit is generous: it catches a return to one file at a time over every
// file, not a slow machine.
func TestLargeProjectIsIndexedQuickly(t *testing.T) {
	if testing.Short() {
		t.Skip("writes 3,000 files")
	}
	root := openRoot(t, writeProject(t, benchmarkProject()))
	cache := NewMemoryCache()
	for run := 1; run <= 2; run++ {
		start := time.Now()
		ix, err := Build(context.Background(), root, Options{}, cache, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("run %d: %v", run, time.Since(start))
		if took := time.Since(start); took > time.Minute {
			t.Errorf("run %d took %v", run, took)
		}
		if len(ix.Files()) != 600 || cache.Stats().Parsed != 600 {
			t.Fatalf("files = %d, parsed = %d", len(ix.Files()), cache.Stats().Parsed)
		}
	}
}
