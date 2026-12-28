package reader

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestDiscover(t *testing.T) {
	files := map[string]string{
		"src/App.java": "class App {}", "src/CredentialsService.java": "class CredentialsService {}",
		"pom.xml": "<project/>", "config/application.yml": "a: 1",
		"big.yml": strings.Repeat("a", MaxFileSize+1), "limit.yml": strings.Repeat("a", MaxFileSize),
		"blob.yml": "a\x00\x01", "node_modules/x/index.js": "x", ".git/config": "x", "target/A.class": "x",
		"web/dist/app.js": "x", "web/package.json": "{}", ".env": "A=1", ".env.local": "A=1", "prod.env": "A=1", "certs/server.pem": "k",
		"id_rsa": "k", "credentials.json": "{}", "conf/secrets.yml": "a: 1", "app-service-account.json": "{}",
		"gen/a.java": "class A {}", "docs/api/x.snap": "x",
	}
	root := openRoot(t, writeProject(t, files))
	got, skipped, err := Discover(context.Background(), root, Options{Exclude: []string{"gen/**", "*.snap"}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"config/application.yml", "limit.yml", "pom.xml", "src/App.java", "src/CredentialsService.java",
		"web/package.json",
	}
	if !slices.Equal(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
	reasons := map[string]SkipReason{}
	for _, s := range skipped {
		reasons[s.Path] = s.Reason
	}
	for path, reason := range map[string]SkipReason{
		"big.yml": SkipTooLarge, "blob.yml": SkipBinary, "node_modules": SkipExcluded, ".git": SkipExcluded,
		"target": SkipExcluded, "web/dist": SkipExcluded, "gen": SkipExcluded, "docs/api/x.snap": SkipExcluded,
		".env": SkipSecret, ".env.local": SkipSecret, "prod.env": SkipSecret, "certs/server.pem": SkipSecret,
		"id_rsa": SkipSecret, "credentials.json": SkipSecret, "conf/secrets.yml": SkipSecret,
		"app-service-account.json": SkipSecret,
	} {
		if reasons[path] != reason {
			t.Errorf("%s: reason %q, want %q", path, reasons[path], reason)
		}
	}
}

func TestDiscoverNeverFollowsAJunction(t *testing.T) {
	outside := writeProject(t, map[string]string{"Secret.java": "class Secret {}"})
	dir := writeProject(t, map[string]string{"a/A.java": "class A {}"})
	for name, target := range map[string]string{"out": outside, "again": filepath.Join(dir, "a")} {
		link := filepath.Join(dir, name)
		if runtime.GOOS != "windows" {
			if err := os.Symlink(target, link); err != nil {
				t.Fatal(err)
			}
		} else if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
			t.Fatalf("mklink: %v: %s", err, out)
		}
	}
	files, skipped, err := Discover(context.Background(), openRoot(t, dir), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(files, []string{"a/A.java"}) {
		t.Errorf("files = %v", files)
	}
	want := []Skipped{{Path: "again", Reason: SkipLink}, {Path: "out", Reason: SkipOutsideRoot}}
	if !slices.Equal(skipped, want) {
		t.Errorf("skipped = %v, want %v", skipped, want)
	}
}
