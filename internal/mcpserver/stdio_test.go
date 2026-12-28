package mcpserver_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/brayanguerrero/apiwitness/internal/mcpserver"
)

// serveEnv makes the compiled test binary serve a project over stdio.
const serveEnv = "APIWITNESS_TEST_MCP_PROJECT"

func TestMain(m *testing.M) {
	project := os.Getenv(serveEnv)
	if project == "" {
		os.Exit(m.Run())
	}
	service, err := newService()
	if err == nil {
		server := mcpserver.New(service, mcpserver.Options{ProjectID: project, Log: os.Stderr})
		err = server.Run(context.Background(), os.Stdin, os.Stdout)
		if closeErr := service.Close(); err == nil {
			err = closeErr
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}

func TestAC_CL_5_StdioSessionSpeaksOnlyTheProtocol(t *testing.T) {
	f := newFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0])
	cmd.Env = append(os.Environ(), serveEnv+"="+f.project)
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
