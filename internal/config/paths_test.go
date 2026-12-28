package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultPathsWithHomeOverride(t *testing.T) {
	home := t.TempDir()
	t.Setenv(HomeEnv, home)

	got, err := DefaultPaths()
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{got.ConfigFile, got.DataDir, got.UserRoot} {
		if !strings.HasPrefix(path, home+string(filepath.Separator)) {
			t.Errorf("%q is not under %q", path, home)
		}
	}
}

func TestDefaultPathsFromEnvironment(t *testing.T) {
	root := t.TempDir()
	env := map[string]string{
		"APPDATA":      filepath.Join(root, "roaming"),
		"LOCALAPPDATA": filepath.Join(root, "local"),
	}
	userHome := func() (string, error) { return filepath.Join(root, "user"), nil }

	got, err := defaultPaths("windows", func(name string) string { return env[name] }, userHome)
	if err != nil {
		t.Fatal(err)
	}
	want := Paths{
		ConfigFile: filepath.Join(root, "roaming", "ApiWitness", "config.yaml"),
		DataDir:    filepath.Join(root, "local", "ApiWitness"),
		UserRoot:   filepath.Join(root, "user", "ApiWitness"),
		WindowDir:  filepath.Join(root, "local", "ApiWitness", "window"),
	}
	if got != want {
		t.Errorf("DefaultPaths() = %+v, want %+v", got, want)
	}
	db, err := got.ProjectDatabase("orders")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(want.DataDir, "projects", "orders", "apiwitness.db"); db != want {
		t.Errorf("ProjectDatabase = %q, want %q", db, want)
	}
	if want := filepath.Join(want.UserRoot, "Orders", "scenarios"); got.DefaultScenariosDir("Orders") != want {
		t.Errorf("DefaultScenariosDir = %q, want %q", got.DefaultScenariosDir("Orders"), want)
	}
	if want := filepath.Join(want.UserRoot, "Orders", "exports"); got.DefaultExportsDir("Orders") != want {
		t.Errorf("DefaultExportsDir = %q, want %q", got.DefaultExportsDir("Orders"), want)
	}
}

func TestDefaultPathsOutsideWindows(t *testing.T) {
	home := t.TempDir()
	xdg := t.TempDir()
	support := filepath.Join(home, "Library", "Application Support", "ApiWitness")
	dotConfig := filepath.Join(home, ".config", "apiwitness", "config.yaml")
	share := filepath.Join(home, ".local", "share", "apiwitness")

	tests := []struct {
		name, goos    string
		env           map[string]string
		config, store string
	}{
		{"linux defaults", "linux", nil, dotConfig, share},
		{"linux XDG", "linux", map[string]string{"XDG_CONFIG_HOME": xdg, "XDG_DATA_HOME": xdg},
			filepath.Join(xdg, "apiwitness", "config.yaml"), filepath.Join(xdg, "apiwitness")},
		{"relative XDG is ignored", "linux", map[string]string{"XDG_CONFIG_HOME": "c", "XDG_DATA_HOME": "d"},
			dotConfig, share},
		{"macOS", "darwin", map[string]string{"XDG_CONFIG_HOME": xdg},
			filepath.Join(support, "config.yaml"), support},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := defaultPaths(tt.goos, func(name string) string { return tt.env[name] },
				func() (string, error) { return home, nil })
			want := Paths{ConfigFile: tt.config, DataDir: tt.store, UserRoot: filepath.Join(home, "ApiWitness"),
				WindowDir: filepath.Join(tt.store, "window")}
			if err != nil || got != want {
				t.Errorf("got %+v, %v; want %+v", got, err, want)
			}
		})
	}
}

func TestSanitizeName(t *testing.T) {
	tests := []struct{ in, want string }{
		{"orders-api", "orders-api"},
		{`a<b>c:d"e/f\g|h?i*j`, "a-b-c-d-e-f-g-h-i-j"},
		{"tab\there", "tab-here"},
		{"trailing... ", "trailing"},
		{"..", "project"},
		{"", "project"},
		{"con", "_con"},
		{"NUL.txt", "_NUL.txt"},
		{"com1", "_com1"},
		{"LPT¹", "_LPT¹"},
		{"console", "console"},
		{"com10", "com10"},
		{strings.Repeat("é", 150), strings.Repeat("é", 100)},
	}
	for _, tt := range tests {
		if got := SanitizeName(tt.in); got != tt.want {
			t.Errorf("SanitizeName(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestProjectDatabaseRefusesUnsafeID(t *testing.T) {
	for _, id := range []string{"", "..", `a\b`, "a/b", "con"} {
		if _, err := (Paths{DataDir: "d"}).ProjectDatabase(id); err == nil {
			t.Errorf("ProjectDatabase(%q) accepted an unsafe id", id)
		}
	}
}
