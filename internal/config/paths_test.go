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
	t.Setenv(HomeEnv, "")
	t.Setenv("APPDATA", filepath.Join(root, "roaming"))
	t.Setenv("LOCALAPPDATA", filepath.Join(root, "local"))
	t.Setenv("USERPROFILE", filepath.Join(root, "user"))
	t.Setenv("HOME", filepath.Join(root, "user"))

	got, err := DefaultPaths()
	if err != nil {
		t.Fatal(err)
	}
	want := Paths{
		ConfigFile: filepath.Join(root, "roaming", "ApiWitness", "config.yaml"),
		DataDir:    filepath.Join(root, "local", "ApiWitness"),
		UserRoot:   filepath.Join(root, "user", "ApiWitness"),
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
