package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

// linkDir links a directory the way pnpm does: a junction on Windows, which
// needs no privilege, and a symbolic link elsewhere.
func linkDir(t *testing.T, target, link string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(link), 0o750); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		if out, err := exec.CommandContext(t.Context(), "cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
			t.Fatalf("mklink: %v: %s", err, out)
		}
		return
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

func TestFrontendDependencies(t *testing.T) {
	dir := t.TempDir()
	store := "node_modules/.pnpm/a@1/node_modules/"
	writeTree(t, dir, map[string]string{
		"package.json":                  `{"dependencies":{"a":"1"},"devDependencies":{"dev":"1"}}`,
		store + "a/package.json":        `{"version":"1.0.0","license":"MIT","dependencies":{"b":"1"},"optionalDependencies":{"other-os":"1"}}`,
		store + "a/LICENSE":             mitText,
		store + "b/package.json":        `{"version":"2.0.0","license":"GPL-3.0-only"}`,
		"node_modules/dev/package.json": `{"version":"1.0.0","license":"GPL-3.0-only"}`,
	})
	linkDir(t, filepath.Join(dir, filepath.FromSlash(store+"a")), filepath.Join(dir, "node_modules", "a"))

	deps, err := frontendDependencies(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, d := range deps {
		if acceptable(d.licences) {
			got = append(got, d.name+" ok")
		} else {
			got = append(got, d.name+" denied")
		}
	}
	if want := []string{"a ok", "b denied"}; !slices.Equal(got, want) {
		t.Errorf("dependencies = %q, want %q", got, want)
	}
}

func TestFrontendWithoutModules(t *testing.T) {
	deps, err := frontendDependencies(t.TempDir())
	if err != nil || deps != nil {
		t.Errorf("got %v, error %v", deps, err)
	}
}

func TestDeclared(t *testing.T) {
	tests := []struct {
		name    string
		license string
		allowed bool
	}{
		{name: "single", license: `"BSD-3-Clause"`, allowed: true},
		{name: "object", license: `{"type":"ISC"}`, allowed: true},
		{name: "choice with an allowed option", license: `"(GPL-3.0-only OR MIT)"`, allowed: true},
		{name: "choice without one", license: `"GPL-2.0-only OR MPL-2.0"`},
		{name: "all terms allowed", license: `"MIT AND Apache-2.0"`, allowed: true},
		{name: "one term denied", license: `"MIT AND CC-BY-4.0"`},
		{name: "mixed operators", license: `"MIT AND ISC OR Apache-2.0"`},
		{name: "nested", license: `"(MIT OR ISC) AND Apache-2.0"`},
		{name: "see file", license: `"SEE LICENSE IN LICENSE"`},
		{name: "missing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ids := declared(packageJSON{License: json.RawMessage(tt.license)})
			if acceptable(ids) != tt.allowed {
				t.Errorf("declared = %q, allowed %v want %v", ids, acceptable(ids), tt.allowed)
			}
		})
	}
}
