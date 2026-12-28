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
	// A temporary folder of this test with an installation beside it, so that
	// the result does not depend on where the repository was cloned.
	root := t.TempDir()
	temporary, installed := filepath.Join(root, "tmp"), filepath.Join(root, "installed")
	for _, dir := range []string{temporary, installed} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, temporary)
	}
	put(temporary)
	if _, err := find("claude"); err != nil {
		t.Errorf("a program of the test: %v", err)
	}
	put(installed)
	if path, err := find("claude"); !errors.Is(err, errRealAgent) {
		t.Errorf("an installed program was found: %q %v", path, err)
	}
}
