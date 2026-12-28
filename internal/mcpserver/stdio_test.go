package mcpserver_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// buildBinary compiles the product as it ships.
func buildBinary(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "apiwitness.exe")
	build := exec.Command("go", "build", "-o", binary, "github.com/brayanguerrero/apiwitness/cmd/apiwitness")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	return binary
}

func TestAC_CL_5_StdioSessionSpeaksOnlyTheProtocol(t *testing.T) {
	f := newFixture(t)
	// Compiling is not part of the time the session is given.
	binary := buildBinary(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "mcp", "--project", f.project)
	var logs strings.Builder
	cmd.Stderr = &logs
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	lines := bufio.NewScanner(out)
	lines.Buffer(nil, 1<<22)

	// exchange sends one message and, for a request, reads its response.
	exchange := func(message string, id int) string {
		t.Helper()
		if _, err := io.WriteString(in, message+"\n"); err != nil {
			t.Fatal(err)
		}
		if id == 0 {
			return ""
		}
		if !lines.Scan() {
			t.Fatalf("no response: %v %s", lines.Err(), logs.String())
		}
		var response struct {
			Version string          `json:"jsonrpc"`
			ID      int             `json:"id"`
			Result  json.RawMessage `json:"result"`
		}
		if err := json.Unmarshal(lines.Bytes(), &response); err != nil {
			t.Fatalf("stdout holds %q: %v", lines.Text(), err)
		}
		if response.Version != "2.0" || response.ID != id || response.Result == nil {
			t.Fatalf("response: %s", lines.Text())
		}
		return string(response.Result)
	}
	exchange(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18",`+
		`"capabilities":{},"clientInfo":{"name":"raw","version":"1"}}}`, 1)
	exchange(`{"jsonrpc":"2.0","method":"notifications/initialized"}`, 0)
	if tools := exchange(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`, 2); !strings.Contains(tools, `"get_project"`) {
		t.Errorf("tools: %s", tools)
	}
	exchange(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_source",`+
		`"arguments":{"path":"pom.xml"}}}`, 3)

	if err := in.Close(); err != nil {
		t.Fatal(err)
	}
	if lines.Scan() {
		t.Errorf("unexpected output: %q", lines.Text())
	}
	if err := cmd.Wait(); err != nil {
		t.Errorf("shutdown: %v %s", err, logs.String())
	}
	if !strings.Contains(logs.String(), "tool=get_source") || strings.Contains(logs.String(), "<project") {
		t.Errorf("log: %s", logs.String())
	}
}

func TestCL_15_TheBinaryRefusesAPipedApproval(t *testing.T) {
	f := newFixture(t)
	cmd := exec.Command(buildBinary(t), "approvals", "approve", "request-x", "--project", f.project)
	cmd.Stdin = strings.NewReader("ABCDEF\n")
	out, err := cmd.CombinedOutput()
	var failed *exec.ExitError
	if !errors.As(err, &failed) || failed.ExitCode() != 3 || !strings.Contains(string(out), "interactive terminal") {
		t.Errorf("%v %s", err, out)
	}
}
