package reader

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/project"
)

func TestStampFollowsSizeTimeAndNames(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "A.java")
	old := time.Now().Add(-time.Hour)
	write := func(path, content string, at time.Time) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	root, err := project.NewRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	stamp := func() (string, bool) {
		t.Helper()
		s, settled, err := Stamp(context.Background(), root, Options{})
		if err != nil {
			t.Fatal(err)
		}
		return s, settled
	}

	write(file, "class A {}", old)
	first, settled := stamp()
	if again, _ := stamp(); again != first || !settled {
		t.Fatalf("unchanged files: %q %q %v", first, again, settled)
	}
	tests := []struct {
		name   string
		change func()
	}{
		{"size", func() { write(file, "class A {  }", old) }},
		{"time", func() { write(file, "class A {}", old.Add(time.Second)) }},
		{"new file", func() { write(filepath.Join(dir, "B.java"), "class B {}", old) }},
	}
	previous := first
	for _, tt := range tests {
		tt.change()
		if got, _ := stamp(); got == previous {
			t.Errorf("%s: the stamp did not change", tt.name)
		} else {
			previous = got
		}
	}
	write(file, "class A {}", time.Now())
	if _, settled := stamp(); settled {
		t.Error("a file written now must not be trusted")
	}
}
