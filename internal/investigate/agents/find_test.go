package agents

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestATestFindsNoAgentOfTheMachine(t *testing.T) {
	name := "claude"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	put := func(dir string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", dir)
	}
	put(t.TempDir())
	if _, err := find("claude"); err != nil {
		t.Errorf("a program of the test: %v", err)
	}
	// A folder outside the temporary one stands for an installation.
	installed, err := os.MkdirTemp(".", "installed-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(installed) })
	absolute, err := filepath.Abs(installed)
	if err != nil {
		t.Fatal(err)
	}
	put(absolute)
	if path, err := find("claude"); !errors.Is(err, errRealAgent) {
		t.Errorf("an installed program was found: %q %v", path, err)
	}
}
