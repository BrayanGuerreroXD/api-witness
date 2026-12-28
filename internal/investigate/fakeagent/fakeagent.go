// Package fakeagent stands in for a coding agent in tests. It is configured by
// environment variables, so that the arguments an adapter passes to a real
// agent are accepted and ignored.
package fakeagent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The variables that say what the program does, applied in this order.
const (
	EnvStderr = "FAKEAGENT_STDERR" // text to write to standard error
	EnvChild  = "FAKEAGENT_CHILD"  // how long a child process lives; its id is printed
	EnvSleep  = "FAKEAGENT_SLEEP"  // how long to wait before answering
	EnvReplay = "FAKEAGENT_REPLAY" // file with the recorded answer
	EnvCrash  = "FAKEAGENT_CRASH"  // exit status after the answer
	EnvSubmit = "FAKEAGENT_SUBMIT" // trace file to submit through the configured MCP server
	EnvRecord = "FAKEAGENT_RECORD" // file that receives the folder, arguments and input of the launch
	EnvAuth   = "FAKEAGENT_AUTH"   // the answer to "auth status"; unset is a subscription
)

// subscription is what "auth status" says by default.
const subscription = `{"loggedIn":true,"authMethod":"claude.ai","apiProvider":"firstParty","subscriptionType":"team"}`

// Version is what the program answers to --version.
const Version = "2.1.353"

// submitDelay lets the launcher read the output written before a submission.
const submitDelay = 500 * time.Millisecond

// childPrefix starts the line that gives the id of the child process.
const childPrefix = "child "

// Run does what the variables say and returns the exit status.
func Run(ctx context.Context, getenv func(string) string, stdout, stderr io.Writer) int {
	status, err := run(ctx, getenv, stdout, stderr)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "fakeagent:", err)
		return 2
	}
	return status
}

func run(ctx context.Context, getenv func(string) string, stdout, stderr io.Writer) (int, error) {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		_, err := fmt.Fprintln(stdout, Version+" (fake agent)")
		return 0, err
	}
	if len(os.Args) > 2 && os.Args[1] == "auth" && os.Args[2] == "status" {
		answer := getenv(EnvAuth)
		if answer == "" {
			answer = subscription
		}
		_, err := fmt.Fprintln(stdout, answer)
		return 0, err
	}
	if path := getenv(EnvRecord); path != "" {
		if err := record(path); err != nil {
			return 0, err
		}
	}
	if text := getenv(EnvStderr); text != "" {
		if _, err := fmt.Fprintln(stderr, text); err != nil {
			return 0, err
		}
	}
	if life := getenv(EnvChild); life != "" {
		if err := spawn(ctx, life, stdout); err != nil {
			return 0, fmt.Errorf("start a child: %w", err)
		}
	}
	if wait := getenv(EnvSleep); wait != "" {
		d, err := time.ParseDuration(wait)
		if err != nil {
			return 0, err
		}
		select {
		case <-time.After(d):
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
	if path := getenv(EnvReplay); path != "" {
		answer, err := os.ReadFile(path)
		if err != nil {
			return 0, fmt.Errorf("read the recorded answer: %w", err)
		}
		if _, err := stdout.Write(answer); err != nil {
			return 0, err
		}
	}
	if path := getenv(EnvSubmit); path != "" {
		time.Sleep(submitDelay)
		if err := submit(ctx, os.Args[1:], path, stderr); err != nil {
			return 0, fmt.Errorf("submit: %w", err)
		}
	}
	if code := getenv(EnvCrash); code != "" {
		return strconv.Atoi(code)
	}
	return 0, nil
}

// spawn starts a copy of this program that only waits. It shares no pipe with
// the parent and is left running, as a stray process of an agent would be.
func spawn(ctx context.Context, life string, stdout io.Writer) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	child := exec.CommandContext(context.WithoutCancel(ctx), self)
	child.Env = append(os.Environ(), EnvChild+"=", EnvStderr+"=", EnvReplay+"=", EnvCrash+"=", EnvSleep+"="+life)
	if err := child.Start(); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(stdout, "%s%d\n", childPrefix, child.Process.Pid); err != nil {
		return err
	}
	return child.Process.Release()
}

// envProgram marks the processes that a test binary starts: a copy of that
// binary started with it is the fake agent.
const envProgram = "FAKEAGENT_PROGRAM"

// Main lets the test binary of a package stand for the program, so that nothing
// has to be compiled for it. Call it from TestMain and exit with what it
// returns: in the tests it runs them, and in a process they start it is the
// fake agent.
func Main(m *testing.M) int {
	// A test that starts its own binary again passes flags of the test runner;
	// the product starts an agent without any.
	tests := slices.ContainsFunc(os.Args[1:], func(a string) bool { return strings.HasPrefix(a, "-test.") })
	if os.Getenv(envProgram) != "" && !tests {
		return Run(context.Background(), os.Getenv, os.Stdout, os.Stderr)
	}
	if err := os.Setenv(envProgram, "1"); err != nil {
		fmt.Fprintln(os.Stderr, "fakeagent:", err)
		return 2
	}
	return m.Run()
}

// Build compiles the program into a folder of the test and returns its path.
func Build(t testing.TB) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fakeagent")
	if runtime.GOOS == "windows" {
		path += ".exe"
	}
	build := exec.CommandContext(t.Context(), "go", "build", "-o", path,
		"github.com/brayanguerrero/apiwitness/internal/investigate/fakeagent/cmd")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build the fake agent: %v\n%s", err, out)
	}
	// The first start of a new program can be held back for long by the system,
	// which would count against the limits a test sets.
	if out, err := exec.CommandContext(t.Context(), path, "--version").CombinedOutput(); err != nil {
		t.Fatalf("start the fake agent: %v\n%s", err, out)
	}
	return path
}

// Launch is what EnvRecord writes about how the program was started.
type Launch struct {
	Dir     string   `json:"dir"`
	Entries int      `json:"entries"` // files in Dir
	Args    []string `json:"args"`
	Input   string   `json:"input"`
}

func record(path string) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		return err
	}
	data, err := json.Marshal(Launch{Dir: dir, Entries: len(entries), Args: os.Args[1:], Input: string(input)})
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}
