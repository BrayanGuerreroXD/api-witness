package main

import (
	"archive/zip"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// fakeSteps stands for git, pnpm and go: it records the commands and
// writes the files that the real ones would.
type fakeSteps struct {
	root   string
	status string
	fail   string // a command line containing this fails
	lines  []string
}

func (f *fakeSteps) run(_ context.Context, c command) ([]byte, error) {
	line := c.name + " " + strings.Join(c.args, " ")
	f.lines = append(f.lines, line)
	if f.fail != "" && strings.Contains(line, f.fail) {
		return nil, errors.New("step failed")
	}
	after := func(flag string) string {
		i := slices.Index(c.args, flag)
		if i < 0 {
			return ""
		}
		return c.args[i+1]
	}
	switch {
	case strings.HasPrefix(line, "git rev-parse"):
		return []byte(f.root + "\n"), nil
	case strings.HasPrefix(line, "git status"):
		return []byte(f.status), nil
	case strings.HasPrefix(line, "git log"):
		return []byte("0123456789abcdef0123 1700000000\n"), nil
	case strings.Contains(line, "go-winres"):
		return nil, os.WriteFile(after("--out")+"_windows_amd64.syso", nil, 0o600)
	case strings.HasPrefix(line, "go build"):
		return nil, os.WriteFile(after("-o"), []byte(line), 0o600)
	case strings.Contains(line, "licenses"):
		return nil, os.WriteFile(after("-notices"), []byte("notices"), 0o600)
	}
	return nil, nil
}

func newFake(t *testing.T) *fakeSteps {
	t.Helper()
	root := t.TempDir()
	for _, dir := range []string{"cmd/apiwitness", "desktop/frontend"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(dir)), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "desktop", "build"), 0o750); err != nil {
		t.Fatal(err)
	}
	changelog := ""
	for _, version := range []string{"1.2.3-rc.1", "1.2.3", "0.0.0-dev"} {
		changelog += "## [" + version + "] - x\n\n### Added\n\n- Thing of " + version +
			".\n\n### Known limits\n\n- A limit.\n\n"
	}
	for name, content := range map[string]string{
		"LICENSE": "licence", "desktop/build/icon.ico": "icon", "CHANGELOG.md": changelog,
	} {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return &fakeSteps{root: filepath.ToSlash(root)}
}

func (f *fakeSteps) file(name string) string { return filepath.Join(f.root, "dist", name) }

func TestReleaseBuildsTheDownloadsAndSums(t *testing.T) {
	f := newFake(t)
	if err := run(context.Background(), []string{"-version", "1.2.3-rc.1"}, io.Discard, f.run); err != nil {
		t.Fatal(err)
	}
	const app, cli = "ApiWitness_1.2.3-rc.1_windows_x64.exe", "apiwitness-cli_1.2.3-rc.1_windows_x64.zip"
	const linux = "apiwitness-cli_1.2.3-rc.1_linux_x64.tar.gz"
	if _, err := os.Stat(f.file(app)); err != nil {
		t.Error("the app is not a file of its own:", err)
	}

	archive, err := zip.OpenReader(f.file(cli))
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, entry := range archive.File {
		files = append(files, entry.Name)
		if entry.Modified.Unix() != 1700000000 {
			t.Errorf("%s has time %v, want the commit time", entry.Name, entry.Modified)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"LICENSE", "README.txt", noticesName, "apiwitness.exe"}; !slices.Equal(files, want) {
		t.Errorf("%s holds %v, want %v", cli, files, want)
	}

	sums, err := os.ReadFile(f.file("SHA256SUMS"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{app, cli, linux, noticesName + ".txt"} {
		if !strings.Contains(string(sums), "  "+name+"\n") {
			t.Errorf("SHA256SUMS lacks %q:\n%s", name, sums)
		}
	}

	all := strings.Join(f.lines, "\n")
	for _, part := range []string{
		"pnpm install --frozen-lockfile", "pnpm run build",
		"-trimpath -buildvcs=false -tags production",
		"version.Version=1.2.3-rc.1", "version.Commit=0123456789ab -H windowsgui",
	} {
		if !strings.Contains(all, part) {
			t.Errorf("no command contains %q:\n%s", part, all)
		}
	}
	for _, pkg := range []string{"cmd/apiwitness", "desktop"} {
		if _, err := os.Stat(filepath.Join(f.root, pkg, sysoName)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s keeps its resource file: %v", pkg, err)
		}
	}
}

func TestReleaseRefusesADirtyTree(t *testing.T) {
	f := newFake(t)
	f.status = " M go.mod\n"
	err := run(context.Background(), nil, io.Discard, f.run)
	if err == nil || !strings.Contains(err.Error(), "--allow-dirty") {
		t.Fatalf("error = %v, want the dirty tree refused", err)
	}
	if slices.ContainsFunc(f.lines, func(l string) bool { return !strings.HasPrefix(l, "git ") }) {
		t.Errorf("something was built: %v", f.lines)
	}

	if err := run(context.Background(), []string{"--allow-dirty"}, io.Discard, f.run); err != nil {
		t.Fatal(err)
	}
	if all := strings.Join(f.lines, "\n"); !strings.Contains(all, "Commit=0123456789ab-dirty") {
		t.Errorf("a dirty build is not marked:\n%s", all)
	}
}

func TestReleaseStopsAtAFailedStepAndCleansUp(t *testing.T) {
	f := newFake(t)
	f.fail = "go build"
	err := run(context.Background(), nil, io.Discard, f.run)
	if err == nil || !strings.Contains(err.Error(), "go build") {
		t.Fatalf("error = %v, want the failed step named", err)
	}
	if _, err := os.Stat(filepath.Join(f.root, "cmd", "apiwitness", sysoName)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the resource file stays: %v", err)
	}
	if _, err := os.Stat(f.file("SHA256SUMS")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("SHA256SUMS was written: %v", err)
	}
}

func TestParseOptionsRefusesBadInput(t *testing.T) {
	for _, args := range [][]string{
		{"-version", "v1.2.3"}, {"-version", "1.2"}, {"-version", "1.2.3 -X a=b"}, {"extra"},
	} {
		if _, err := parseOptions(args, io.Discard); err == nil {
			t.Errorf("%q accepted", args)
		}
	}
}

func TestZipIsReproducible(t *testing.T) {
	dir := t.TempDir()
	staged := filepath.Join(dir, "stage")
	if err := os.Mkdir(staged, 0o750); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"b.exe", "a.txt"} {
		if err := os.WriteFile(filepath.Join(staged, name), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var archives []string
	for _, name := range []string{"one.zip", "two.zip"} {
		if err := writeZip(filepath.Join(dir, name), staged, time.Unix(1700000000, 0)); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		archives = append(archives, string(data))
	}
	if archives[0] != archives[1] {
		t.Error("the same files gave two different archives")
	}
}
