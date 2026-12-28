package agents

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// errRealAgent is what a test gets when it would reach an agent of the machine.
var errRealAgent = errors.New("a test may not start an agent installed on this machine; use the fake agent")

// find looks a program up on PATH. In a test only a program the test put under
// the temporary folder is found, so that no test can run a real agent, on any
// machine and however its PATH is set.
func find(name string) (string, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return "", err
	}
	if testing.Testing() && !below(os.TempDir(), path) {
		return "", errRealAgent
	}
	return path, nil
}

// below reports whether path lies under dir.
func below(dir, path string) bool {
	rel, err := filepath.Rel(long(dir), long(path))
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// long resolves short names and links, which differ between the ways the same
// folder is written.
func long(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}
