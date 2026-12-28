package mcpserver_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/app/core"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/mcpserver"
	"github.com/BrayanGuerreroXD/api-witness/internal/packs"
	"github.com/BrayanGuerreroXD/api-witness/internal/packs/spring"
)

// canary is the content of a file outside the project. No result may hold it.
const canary = "canary-outside-the-project"

type fixture struct {
	service *core.Service
	project string
	root    string
	outside string
}

// newService returns a core service with the Spring pack over APIWITNESS_HOME.
func newService() (*core.Service, error) {
	paths, err := config.DefaultPaths()
	if err != nil {
		return nil, err
	}
	registry := &packs.Registry{}
	if err := registry.Register(spring.Pack{}); err != nil {
		return nil, err
	}
	return core.New(core.Options{Paths: paths, Registry: registry})
}

// newFixture analyses a copy of the Spring fixture with one scenario.
func newFixture(t *testing.T) fixture {
	t.Helper()
	t.Setenv(config.HomeEnv, t.TempDir())
	base := t.TempDir()
	f := fixture{root: filepath.Join(base, "users"), outside: filepath.Join(base, "outside")}
	if err := os.CopyFS(f.root, os.DirFS(filepath.Join("..", "..", "testdata", "spring", "users-mvc"))); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(f.outside, "secret.java"), canary)
	write(t, filepath.Join(f.outside, "secret.scenario.yaml"), canary)
	service, err := newService()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = service.Close() })
	f.service = service
	view, err := service.Analyze(context.Background(), app.AnalyzeRequest{Path: f.root}, nil)
	if err != nil {
		t.Fatal(err)
	}
	f.project = view.ID
	folder, err := service.GetScenarioFolder(context.Background(), app.ProjectRequest{ProjectID: f.project})
	if err != nil {
		t.Fatal(err)
	}
	scenario, err := os.ReadFile(filepath.Join("..", "..", "testdata", "scenarios", "users-mvc", "blank-name.scenario.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(folder.Dir, "blank-name.scenario.yaml"), string(scenario))
	return f
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// connect starts an in-process client of a server bound to a project.
func connect(t *testing.T, service app.Service, project string) *mcp.ClientSession {
	t.Helper()
	return connectWith(t, service, mcpserver.Options{ProjectID: project})
}

func connectWith(t *testing.T, service app.Service, options mcpserver.Options) *mcp.ClientSession {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	serverIn, clientOut := pipe(t)
	clientIn, serverOut := pipe(t)
	done := make(chan error, 1)
	go func() {
		done <- mcpserver.New(service, options).Run(ctx, serverIn, serverOut)
	}()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-agent", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.IOTransport{Reader: clientIn, Writer: clientOut}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = session.Close()
		_ = serverOut.Close()
		if err := <-done; err != nil && ctx.Err() == nil {
			t.Log("server:", err)
		}
	})
	return session
}

func pipe(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = r.Close(), w.Close() })
	return r, w
}

// call calls a tool and returns the result and its JSON text.
func call(t *testing.T, session *mcp.ClientSession, tool string, args map[string]any) (*mcp.CallToolResult, string) {
	t.Helper()
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		t.Fatalf("%s %v: %v", tool, args, err)
	}
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	return res, string(data)
}

// structured decodes the structured content of a result.
func structured[T any](t *testing.T, res *mcp.CallToolResult) T {
	t.Helper()
	var out T
	data, err := json.Marshal(res.StructuredContent)
	if err == nil {
		err = json.Unmarshal(data, &out)
	}
	if err != nil {
		t.Fatal(err)
	}
	return out
}
