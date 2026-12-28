package security_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/app/core"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/investigate/agents"
	"github.com/BrayanGuerreroXD/api-witness/internal/investigate/fakeagent"
)

// write creates a file and its folders.
func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// newService returns the real core over a home folder of its own, with a
// keyring in memory.
func newService(t *testing.T) (*core.Service, config.Paths) {
	t.Helper()
	t.Setenv(config.HomeEnv, t.TempDir())
	paths, err := config.DefaultPaths()
	if err != nil {
		t.Fatal(err)
	}
	fake := fakeagent.Build(t)
	claude := agents.Claude{LookPath: func(string) (string, error) { return fake, nil }}
	service, err := core.New(core.Options{
		Paths: paths, Keyring: &config.MemoryKeyring{}, ServerPath: fake, Agents: []agents.Adapter{claude},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = service.Close() })
	return service, paths
}

// project copies the Spring fixture into a folder of the given name and adds
// files to it.
func project(t *testing.T, name string, files map[string]string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), name)
	if err := os.CopyFS(root, os.DirFS(filepath.Join("..", "..", "testdata", "spring", "users-mvc"))); err != nil {
		t.Fatal(err)
	}
	for path, content := range files {
		write(t, filepath.Join(root, filepath.FromSlash(path)), content)
	}
	return root
}

func analyze(t *testing.T, service *core.Service, root string) string {
	t.Helper()
	view, err := service.Analyze(context.Background(), app.AnalyzeRequest{Path: root}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return view.ID
}

// filesUnder returns the content of every file below a folder, by path.
func filesUnder(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			// A lock file that is held cannot be read, and holds nothing.
			if info, statErr := entry.Info(); statErr == nil && info.Size() == 0 {
				data, err = nil, nil
			}
		}
		out[path] = data
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
