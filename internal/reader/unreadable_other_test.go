//go:build !windows

package reader

import (
	"os"
	"testing"
)

// lockFile makes a file unreadable.
func lockFile(t *testing.T, path string) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root reads every file")
	}
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
}
