package main

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/app/core"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
)

// The window program as agents start it: two at once on one project, speaking
// MCP on pipes and nothing else, each ending when its input ends.
func TestDK_16_TheWindowProgramServesMCPTwiceAtOnce(t *testing.T) {
	t.Setenv(config.HomeEnv, t.TempDir())
	project := filepath.Join(t.TempDir(), "users")
	if err := os.CopyFS(project, os.DirFS(filepath.Join("..", "testdata", "spring", "users-mvc"))); err != nil {
		t.Fatal(err)
	}
	service, err := core.NewDefault("")
	if err != nil {
		t.Fatal(err)
	}
	view, err := service.Analyze(context.Background(), app.AnalyzeRequest{Path: project}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Close(); err != nil {
		t.Fatal(err)
	}
	program := filepath.Join(t.TempDir(), "ApiWitness")
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", program, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	type server struct {
		cmd *exec.Cmd
		in  io.WriteCloser
		out *bufio.Reader
	}
	start := func() server {
		cmd := exec.CommandContext(ctx, program, mcpArgument, "--project", view.ID)
		in, inErr := cmd.StdinPipe()
		out, outErr := cmd.StdoutPipe()
		if inErr != nil || outErr != nil {
			t.Fatal(inErr, outErr)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		return server{cmd, in, bufio.NewReader(out)}
	}
	ask := func(s server, message, want string) {
		t.Helper()
		if _, err := io.WriteString(s.in, message+"\n"); err != nil {
			t.Fatal(err)
		}
		if want == "" {
			return
		}
		answer, err := s.out.ReadString('\n')
		if err != nil || !strings.HasPrefix(answer, `{"jsonrpc"`) || !strings.Contains(answer, want) {
			t.Fatalf("answer: %q %v", answer, err)
		}
	}
	servers := []server{start(), start()}
	for _, s := range servers {
		ask(s, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18",`+
			`"capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`, "serverInfo")
		ask(s, `{"jsonrpc":"2.0","method":"notifications/initialized"}`, "")
	}
	for _, s := range servers {
		ask(s, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"list_operations","arguments":{}}}`,
			"/api/users")
	}
	// One ends; the other keeps answering.
	if err := servers[0].in.Close(); err != nil {
		t.Fatal(err)
	}
	if err := servers[0].cmd.Wait(); err != nil {
		t.Fatalf("first server: %v", err)
	}
	ask(servers[1], `{"jsonrpc":"2.0","id":3,"method":"tools/list"}`, "get_operation")
	if err := servers[1].in.Close(); err != nil {
		t.Fatal(err)
	}
	if err := servers[1].cmd.Wait(); err != nil {
		t.Fatalf("second server: %v", err)
	}
}
