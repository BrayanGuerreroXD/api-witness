package fakeagent

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestProgram(t *testing.T) {
	program := Build(t)
	recorded := filepath.Join(t.TempDir(), "answer.json")
	if err := os.WriteFile(recorded, []byte(`{"gap_id":"g"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	start := func(ctx context.Context, env ...string) (string, string, error) {
		var out, errOut bytes.Buffer
		cmd := exec.CommandContext(ctx, program, "--print", "ignored")
		cmd.Env = append(os.Environ(), env...)
		cmd.Stdout, cmd.Stderr = &out, &errOut
		err := cmd.Run()
		return out.String(), errOut.String(), err
	}

	out, errOut, err := start(t.Context(), EnvReplay+"="+recorded, EnvStderr+"=warning")
	if err != nil || out != `{"gap_id":"g"}` || !strings.Contains(errOut, "warning") {
		t.Errorf("replay: %q %q %v", out, errOut, err)
	}

	var exit *exec.ExitError
	if _, _, err := start(t.Context(), EnvCrash+"=7"); !errors.As(err, &exit) || exit.ExitCode() != 7 {
		t.Errorf("crash: %v", err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	if _, _, err := start(ctx, EnvSleep+"=1m"); err == nil {
		t.Error("a slow agent finished")
	}

	out, _, err = start(t.Context(), EnvChild+"=30s")
	pid, convErr := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(out, childPrefix)))
	if err != nil || convErr != nil {
		t.Fatalf("child: %q %v %v", out, err, convErr)
	}
	child, err := os.FindProcess(pid)
	if err != nil {
		t.Fatalf("the child is not running: %v", err)
	}
	if err := child.Kill(); err != nil {
		t.Fatalf("stop the child: %v", err)
	}
	_, _ = child.Wait() // the program folder can be removed once it has ended
}
