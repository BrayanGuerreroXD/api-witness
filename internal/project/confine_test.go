package project

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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

// linkDir makes a junction on Windows, which needs no special rights, and a
// symlink elsewhere.
func linkDir(t *testing.T, link, target string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput()
		if err != nil {
			t.Fatalf("mklink: %v: %s", err, out)
		}
		return
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

func TestOpenReadsInsideTheRoot(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a", "b.txt"), "hello")
	linkDir(t, filepath.Join(dir, "alias"), filepath.Join(dir, "a"))
	root, err := NewRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"a/b.txt", "./a/b.txt", "alias/b.txt"} {
		f, err := root.Open(rel)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		data, err := io.ReadAll(f)
		_ = f.Close()
		if err != nil || string(data) != "hello" {
			t.Fatalf("%s: %q %v", rel, data, err)
		}
	}
}

func TestResolveRejects(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	write(t, filepath.Join(dir, "a.txt"), "in")
	write(t, filepath.Join(outside, "secret.txt"), "out")
	linkDir(t, filepath.Join(dir, "out"), outside)
	linkDir(t, filepath.Join(dir, "chain"), filepath.Join(dir, "out"))
	root, err := NewRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		rel  string
		want error
	}{
		{"", ErrInvalidPath},
		{"/etc/passwd", ErrInvalidPath},
		{`\windows\win.ini`, ErrInvalidPath},
		{filepath.Join(outside, "secret.txt"), ErrInvalidPath},
		{"C:secret.txt", ErrInvalidPath},
		{"../secret.txt", ErrInvalidPath},
		{`a\..\..\secret.txt`, ErrInvalidPath},
		{"a.txt:stream", ErrInvalidPath},
		{"a.txt::$DATA", ErrInvalidPath},
		{"NUL", ErrInvalidPath},
		{"sub/con.txt", ErrInvalidPath},
		{"com1", ErrInvalidPath},
		{"LPT9.java", ErrInvalidPath},
		{"a.txt.", ErrInvalidPath},
		{"a.txt ", ErrInvalidPath},
		{"out/secret.txt", ErrOutsideRoot},
		{"chain/secret.txt", ErrOutsideRoot},
		{"out", ErrOutsideRoot},
	}
	for _, tt := range tests {
		if _, err := root.Resolve(tt.rel); !errors.Is(err, tt.want) {
			t.Errorf("Resolve(%q) = %v, want %v", tt.rel, err, tt.want)
		}
		if f, err := root.Open(tt.rel); err == nil {
			_ = f.Close()
			t.Errorf("Open(%q) succeeded", tt.rel)
		}
	}
	if _, err := root.Resolve("console.java"); errors.Is(err, ErrInvalidPath) {
		t.Errorf("console.java is not a device: %v", err)
	}
}

func TestNewRootThroughAJunction(t *testing.T) {
	real, holder := t.TempDir(), t.TempDir()
	write(t, filepath.Join(real, "a.txt"), "in")
	link := filepath.Join(holder, "link")
	linkDir(t, link, real)
	root, err := NewRoot(link)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := root.Resolve("a.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := NewRoot(filepath.Join(real, "a.txt")); err == nil {
		t.Fatal("a file was accepted as root")
	}
}

func TestFolderReplacedByAJunctionIsRefused(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	write(t, filepath.Join(dir, "src", "a.txt"), "in")
	write(t, filepath.Join(outside, "a.txt"), "out")
	root, err := NewRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dir, "src")); err != nil {
		t.Fatal(err)
	}
	linkDir(t, filepath.Join(dir, "src"), outside)
	if f, err := root.Open("src/a.txt"); !errors.Is(err, ErrOutsideRoot) {
		if err == nil {
			_ = f.Close()
		}
		t.Fatalf("Open = %v, want %v", err, ErrOutsideRoot)
	}
}
