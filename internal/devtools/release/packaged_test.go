//go:build packaged && windows

// The tests here run the programs of a release that is already in dist/:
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

// startupTime is how long the window has to stay up to count as started.
const startupTime = 10 * time.Second

// Each program lies alone in a folder and starts with a PATH that holds no
// development tool.
func TestAC_AR_6_ReleasedBinariesStartWithoutDevelopmentTools(t *testing.T) {
	// Not t.TempDir: WebView2 may hold its files briefly after the app ends,
	// which must not fail the test.
	root, err := os.MkdirTemp("", "apiwitness-packaged-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { removeWhenFree(t, root) })
	app, cli := filepath.Join(root, "app"), filepath.Join(root, "cli")
	// The app is downloaded as it is run; it is started under its own name and
	// then under another, as the next version will be.
	downloaded := released(t, "ApiWitness_*_windows_x64.exe")
	window := filepath.Join(app, filepath.Base(downloaded))
	renamed := filepath.Join(app, "Another name.exe")
	for _, to := range []string{window, renamed} {
		copyProgram(t, downloaded, to)
	}
	unzip(t, released(t, "apiwitness-cli_*_windows_x64.zip"), cli)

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
	// Folders of a person, moved under the folder of the test.
	for _, name := range []string{"APPDATA", "LOCALAPPDATA", "USERPROFILE", "TEMP", "TMP"} {
		dir := filepath.Join(root, name)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		env = append(env, name+"="+dir)
	}
	start := func(ctx context.Context, program string, args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, program, args...)
		cmd.Dir, cmd.Env, cmd.WaitDelay = root, env, 5*time.Second
		return cmd
	}
	ctx, stop := context.WithTimeout(context.Background(), 2*time.Minute)
	defer stop()
	command := filepath.Join(cli, "apiwitness.exe")

	out, err := start(ctx, command, "--version").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "commit ") {
		t.Fatalf("apiwitness --version: %v\n%s", err, out)
	}
	t.Logf("%s", out)

	// ApiWitness.exe serves MCP on its pipes over what the command line analysed.
	project := filepath.Join(root, "users")
	if err := os.CopyFS(project, os.DirFS("../../../testdata/spring/users-mvc")); err != nil {
		t.Fatal(err)
	}
	if out, err := start(ctx, command, "analyze", project).CombinedOutput(); err != nil {
		t.Fatalf("analyze: %v\n%s", err, out)
	}
	mcp := start(ctx, window, "mcp", "--project", project)
	input, err := mcp.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	var answers strings.Builder
	mcp.Stdout = &answers
	if err := mcp.Start(); err != nil {
		t.Fatal(err)
	}
	for _, message := range []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18",` +
			`"capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
	} {
		if _, err := io.WriteString(input, message+"\n"); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(3 * time.Second) // the answers are written before the input ends
	if err := input.Close(); err != nil {
		t.Fatal(err)
	}
	if err := mcp.Wait(); err != nil || !strings.Contains(answers.String(), "list_operations") {
		t.Fatalf("ApiWitness.exe mcp: %v\n%s", err, answers.String())
	}

	for _, program := range []string{window, renamed} {
		runWindow(ctx, t, start, program)
	}
	// The window keeps what it knows in one folder, whatever its name.
	if _, err := os.Stat(filepath.Join(root, "home", "window")); err != nil {
		t.Errorf("the window did not start its browser in the folder of ApiWitness: %v", err)
	}
	entries, err := os.ReadDir(filepath.Join(root, "APPDATA"))
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".exe") {
			t.Errorf("browser data is named after the program: %s", entry.Name())
		}
	}
	if err != nil {
		t.Fatal(err)
	}
}

// runWindow starts the window and checks that it stays up.
func runWindow(ctx context.Context, t *testing.T,
	start func(context.Context, string, ...string) *exec.Cmd, program string,
) {
	t.Helper()
	running, end := context.WithCancel(ctx)
	defer end()
	desktop := start(running, program)
	if err := desktop.Start(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan error, 1)
	go func() { ended <- desktop.Wait() }()
	select {
	case err := <-ended:
		t.Fatalf("the window ended by itself: %v", err)
	case <-time.After(startupTime):
	}
	end()
	t.Logf("stopped the window: %v", <-ended)
}

func copyProgram(t *testing.T, from, to string) {
	t.Helper()
	data, err := os.ReadFile(from)
	if err == nil {
		err = os.MkdirAll(filepath.Dir(to), 0o750)
	}
	if err == nil {
		err = os.WriteFile(to, data, 0o700)
	}
	if err != nil {
		t.Fatal(err)
	}
}

// released returns the one file of dist/ that matches.
func released(t *testing.T, pattern string) string {
	t.Helper()
	found, err := filepath.Glob(filepath.Join("..", "..", "..", "dist", pattern))
	if err != nil || len(found) != 1 {
		t.Fatalf("want one %s in dist/, found %v (%v)", pattern, found, err)
	}
	return found[0]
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
