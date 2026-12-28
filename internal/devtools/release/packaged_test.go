//go:build packaged && windows

// The tests here run the binaries of a release that is already in dist/:
//
//	go run ./internal/devtools/release
//	go test -tags packaged ./internal/devtools/release
//
// They open the desktop window for a few seconds.
package main

import (
	"archive/zip"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// startupTime is how long the desktop app has to stay up to count as started.
const startupTime = 10 * time.Second

func TestAC_AR_6_ReleasedBinariesStartWithoutDevelopmentTools(t *testing.T) {
	zips, err := filepath.Glob("../../../dist/*-windows-amd64.zip")
	if err != nil || len(zips) != 1 {
		t.Fatalf("want one release zip in dist/, found %v (%v)", zips, err)
	}
	// Not t.TempDir: WebView2 may hold its files briefly after the app ends,
	// which must not fail the test.
	root, err := os.MkdirTemp("", "apiwitness-packaged-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { removeWhenFree(t, root) })
	app := filepath.Join(root, "app")
	unzip(t, zips[0], app)
	empty := filepath.Join(root, "empty")
	if err := os.Mkdir(empty, 0o750); err != nil {
		t.Fatal(err)
	}

	system := os.Getenv("SystemRoot")
	env := []string{
		"SystemRoot=" + system,
		"windir=" + system,
		"PATH=" + filepath.Join(system, "System32"),
		"ProgramData=" + os.Getenv("ProgramData"),
		"ProgramFiles=" + os.Getenv("ProgramFiles"),
		"ProgramFiles(x86)=" + os.Getenv("ProgramFiles(x86)"),
		"APIWITNESS_HOME=" + filepath.Join(root, "home"),
	}
	// The desktop app keeps its browser data under APPDATA.
	for _, name := range []string{"APPDATA", "LOCALAPPDATA", "USERPROFILE", "TEMP", "TMP"} {
		dir := filepath.Join(root, name)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		env = append(env, name+"="+dir)
	}
	start := func(ctx context.Context, file string, args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, filepath.Join(app, file), args...)
		cmd.Dir, cmd.Env, cmd.WaitDelay = empty, env, 5*time.Second
		return cmd
	}

	out, err := start(context.Background(), "apiwitness.exe", "--version").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "commit ") {
		t.Fatalf("apiwitness --version: %v\n%s", err, out)
	}
	t.Logf("%s", out)

	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	desktop := start(ctx, "apiwitness-desktop.exe")
	if err := desktop.Start(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan error, 1)
	go func() { ended <- desktop.Wait() }()
	select {
	case err := <-ended:
		t.Fatalf("the desktop app ended by itself: %v", err)
	case <-time.After(startupTime):
		stop()
		t.Logf("stopped the desktop app: %v", <-ended)
	}
}

func unzip(t *testing.T, path, dir string) {
	t.Helper()
	archive, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = archive.Close() }()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	for _, entry := range archive.File {
		// The release has no folders; Base keeps every file inside dir.
		in, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(in)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(entry.Name)), data, 0o700); err != nil {
			t.Fatal(err)
		}
	}
}

func removeWhenFree(t *testing.T, dir string) {
	t.Helper()
	var err error
	for range 20 {
		if err = os.RemoveAll(dir); err == nil {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
	t.Logf("left behind: %v", err)
}
