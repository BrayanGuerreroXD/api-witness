package security_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/app/core"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
)

// There is no uninstaller: a person removes ApiWitness by hand, so the README
// names every folder it writes in. A new place shows here.
func TestReadmeListsEveryFolderTheProductWritesIn(t *testing.T) {
	home := t.TempDir()
	// The folders of a person, moved under a folder of the test.
	places := map[string]string{
		"APPDATA":         filepath.Join(home, "AppData", "Roaming"),
		"LOCALAPPDATA":    filepath.Join(home, "AppData", "Local"),
		"USERPROFILE":     home,
		"HOME":            home,
		"XDG_CONFIG_HOME": "",
		"XDG_DATA_HOME":   "",
		config.HomeEnv:    "",
	}
	for name, value := range places {
		t.Setenv(name, value)
	}
	paths, err := config.DefaultPaths()
	if err != nil {
		t.Fatal(err)
	}
	// How the README writes each folder.
	listed := map[string]string{
		filepath.Dir(paths.ConfigFile): `%APPDATA%\ApiWitness`,
		paths.DataDir:                  `%LOCALAPPDATA%\ApiWitness`,
		paths.UserRoot:                 `%USERPROFILE%\ApiWitness`,
	}
	if runtime.GOOS != "windows" {
		listed = map[string]string{
			filepath.Dir(paths.ConfigFile): "~/.config/apiwitness",
			paths.DataDir:                  "~/.local/share/apiwitness",
			paths.UserRoot:                 "~/ApiWitness",
		}
	}
	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	// The window program also keeps browser data, and secrets and the files of
	// agents are not folders.
	wanted := []string{`%LOCALAPPDATA%\ApiWitness\window`, "APIWITNESS_HOME", "Credential Manager", ".mcp.json", "opencode.json"}
	for _, text := range listed {
		wanted = append(wanted, text)
	}
	for _, text := range wanted {
		if !strings.Contains(string(readme), text) {
			t.Errorf("README.md does not name %s", text)
		}
	}

	ctx := context.Background()
	service, err := core.New(core.Options{Paths: paths, Keyring: &config.MemoryKeyring{}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = service.Close() })
	root := project(t, "removal", nil)
	id := analyze(t, service, root)
	for _, step := range []func() error{
		func() error {
			_, err := service.SaveEnvironment(ctx, app.SaveEnvironmentRequest{ProjectID: id,
				Environment: app.EnvironmentView{Name: "local", BaseURL: "http://127.0.0.1:1"}})
			return err
		},
		func() error { _, err := service.Doctor(ctx, app.ProjectRequest{ProjectID: id}); return err },
		func() error {
			_, err := service.NewScenario(ctx, app.NewScenarioRequest{
				ProjectID: id, Name: "kept", Operations: []string{"POST /api/users"},
			})
			return err
		},
	} {
		if err := step(); err != nil {
			t.Fatal(err)
		}
	}
	written := 0
	for file := range filesUnder(t, home) {
		written++
		under := false
		for folder := range listed {
			rel, err := filepath.Rel(folder, file)
			under = under || (err == nil && filepath.IsLocal(rel))
		}
		if !under {
			t.Errorf("%s is outside the listed folders", file)
		}
	}
	if written < 3 {
		t.Fatalf("only %d files were written", written)
	}
}
