package core

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"

	"github.com/brayanguerrero/apiwitness/internal/investigate/fakeagent"
)

func TestMain(m *testing.M) {
	code := fakeagent.Main(m) // the test binary stands for the fake agent too
	_ = os.RemoveAll(product.dir)
	os.Exit(code)
}

// product holds the program compiled for the tests of this package.
var product struct {
	once      sync.Once
	dir, path string
	err       error
}

// buildProduct compiles apiwitness, the first time it is asked for.
func buildProduct(t *testing.T) string {
	t.Helper()
	product.once.Do(func() {
		if product.dir, product.err = os.MkdirTemp("", "apiwitness-test-"); product.err != nil {
			return
		}
		product.path = filepath.Join(product.dir, "apiwitness.exe")
		build := exec.Command("go", "build", "-o", product.path, "github.com/brayanguerrero/apiwitness/cmd/apiwitness")
		build.Env = append(os.Environ(), "CGO_ENABLED=0")
		if out, err := build.CombinedOutput(); err != nil {
			product.err = fmt.Errorf("%w: %s", err, out)
		}
	})
	if product.err != nil {
		t.Fatalf("build: %v", product.err)
	}
	return product.path
}
