package cli

import (
	"bufio"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

func TestMCPCommandServesTheResolvedProject(t *testing.T) {
	serverIn, in := io.Pipe()
	out, serverOut := io.Pipe()
	var logs strings.Builder
	service := newFake()
	done := make(chan int, 1)
	go func() {
		code := Run(context.Background(), Options{
			Open: func(OpenOptions) (app.Service, func() error, error) {
				return service, func() error { return nil }, nil
			},
			In: serverIn, Out: serverOut, Err: &logs, Dir: t.TempDir(),
		}, []string{"mcp", "--project", "./users"})
		_ = serverOut.Close()
		done <- code
	}()

	if _, err := io.WriteString(in, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":`+
		`{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`+"\n"); err != nil {
		t.Fatal(err)
	}
	answer, err := bufio.NewReader(out).ReadString('\n')
	if err != nil || !strings.Contains(answer, `"serverInfo"`) {
		t.Fatalf("answer %q: %v", answer, err)
	}
	if err := in.Close(); err != nil {
		t.Fatal(err)
	}
	if code := <-done; code != ExitOK {
		t.Errorf("exit %d: %s", code, logs.String())
	}
	if len(service.resolved) != 1 {
		t.Errorf("resolved: %v", service.resolved)
	}
}
