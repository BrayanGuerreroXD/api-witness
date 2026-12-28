package security_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/cli"
	"github.com/BrayanGuerreroXD/api-witness/internal/mcpserver"
)

// fake builds a secret at run time, so that no file of the repository holds
// one that a scanner could take for real.
func fake(parts ...string) string { return strings.Join(parts, "") }

// planted are the lines of source that hold a secret; %s is its place.
var planted = map[string]string{
	"java field":      `String password = "%s";`,
	"java constant":   `private static final String SECRET_KEY = "%s";`,
	"java call":       `headers.set("X-API-Key", "%s");`,
	"java setter":     `client.setPassword("%s");`,
	"python typed":    `API_KEY: str = "%s"`,
	"python default":  `secret = os.getenv("NAME", "%s")`,
	"python dict":     `{'password': '%s'}`,
	"ecma typed":      `const apiKey: string = "%s";`,
	"ecma comparison": `if (password === "%s") {`,
	"yaml":            `client-secret: %s`,
	"address":         `url = "postgres://someone:%s@localhost/db"`,
	"environment":     `AWS_SECRET_ACCESS_KEY=%s`,
}

// limits are the known misses (AC-SE-3): masking reads lines, not programs.
var limits = map[string]string{
	"name that says nothing": `String k = "%s";`,
	"value on the next line": "String password =\n    \"%s\";",
}

// sourceFile returns a file with one secret per planted line, each different.
func sourceFile(lines map[string]string, seed string) (string, []string) {
	var text strings.Builder
	var values []string
	i := 0
	for _, line := range lines {
		value := fake("Zq9", seed, fmt.Sprintf("%02d", i), "Xv7")
		values = append(values, value)
		fmt.Fprintf(&text, line+"\n", value)
		i++
	}
	return text.String(), values
}

func TestAC_SE_3_NoExitHoldsASecretOfTheCorpus(t *testing.T) {
	ctx := context.Background()
	service, paths := newService(t)
	source, inSource := sourceFile(planted, "src")
	missed, notMasked := sourceFile(limits, "lim")
	contract, inContract := contractWithSecrets()
	inSource = append(inSource, inContract...)
	root := project(t, "corpus", map[string]string{
		"notes/secrets.java": source, "notes/limits.java": missed, "openapi.yaml": contract,
	})
	id := analyze(t, service, root)

	// The secrets of a run: a bearer token from the environment, and what the
	// API answers with.
	token := fake("tok", "/+<&>=?", "Zq9run01")
	issued := fake("eyJ", "hbGciOiJub25lIn0.", "eyJmYWtlIjoidHJ1ZSJ9.", "Zq9sig")
	t.Setenv("APIWITNESS_TEST_CORPUS", token)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		w.Header().Set("Set-Cookie", "sid="+issued)
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"echo": sent, "base64": base64.StdEncoding.EncodeToString([]byte(sent)),
			"url": "/x?t=" + url.QueryEscape(sent), "access_token": issued,
		})
	}))
	t.Cleanup(api.Close)
	if _, err := service.SaveEnvironment(ctx, app.SaveEnvironmentRequest{ProjectID: id, Environment: app.EnvironmentView{
		Name: "local", BaseURL: api.URL, AllowUnattended: true,
		Auth: app.AuthView{Type: "bearer", Token: "env:APIWITNESS_TEST_CORPUS"},
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SaveScenario(ctx, app.SaveScenarioRequest{
		ProjectID: id, ScenarioContent: app.ScenarioContent{YAML: echoScenarioWithBody},
	}); err != nil {
		t.Fatal(err)
	}

	exits := map[string]string{}
	command := func(name string, args ...string) string {
		var out, errs bytes.Buffer
		cli.Run(ctx, cli.Options{
			Open: func(cli.OpenOptions) (app.Service, func() error, error) {
				return service, func() error { return nil }, nil
			},
			In: strings.NewReader(""), Out: &out, Err: &errs, Getenv: os.Getenv, Dir: root,
		}, args)
		exits[name] = out.String() + errs.String()
		return out.String()
	}
	ran := command("cli run", "run", "echo", "--env", "local", "--yes", "--project", id, "--json")
	var result struct {
		Data struct {
			Run *struct {
				ID string `json:"id"`
			} `json:"run"`
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(ran), &result); err != nil {
		t.Fatalf("%v: %s", err, exits["cli run"])
	}
	runID := result.Data.ID
	if result.Data.Run != nil {
		runID = result.Data.Run.ID
	}
	command("cli run text", "run", "echo", "--env", "local", "--yes", "--project", id)
	if got := command("cli contract", "contract", "compare", "openapi.yaml", "--project", id); !strings.Contains(got, "only in the contract") {
		t.Fatalf("the contract was not compared: %s", got)
	}
	command("cli contract json", "contract", "compare", "--json", "--project", id)
	if !strings.Contains(exits["cli contract"], "[masked]") {
		t.Fatalf("the comparison repeats no masked value: %s", exits["cli contract"])
	}
	exported := filepath.Join(t.TempDir(), "export", "echo.json")
	command("cli export", "export", "postman", "echo", "--env", "local", "--out", exported, "--project", id)
	for path, data := range filesUnder(t, filepath.Dir(exported)) {
		exits["export "+filepath.Base(path)] = string(data)
	}
	if exits["export echo.json"] == "" {
		t.Fatalf("nothing was exported: %s", exits["cli export"])
	}

	var logs bytes.Buffer
	client := connect(t, service, id, &logs)
	ask := func(tool string, arguments map[string]any) string {
		res, err := client.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: arguments})
		if err != nil {
			t.Fatalf("%s: %v", tool, err)
		}
		data, err := json.Marshal(res)
		if err != nil {
			t.Fatal(err)
		}
		exits["mcp "+tool] += string(data)
		return string(data)
	}
	if got := ask("get_run", map[string]any{"run_id": runID}); !strings.Contains(got, "assertion_failed") {
		t.Fatalf("the run was not read: %s", got)
	}
	if got := ask("get_source", map[string]any{"path": "notes/secrets.java"}); !strings.Contains(got, "[masked]") {
		t.Fatalf("the source was not read: %s", got)
	}
	ask("get_scenario", map[string]any{"scenario_id": "echo"})
	ask("get_operation", map[string]any{"operation": "POST /api/users"})
	ask("list_gaps", map[string]any{})
	ask("search_symbols", map[string]any{"query": "password"})
	ask("compare_contract", map[string]any{})
	ask("compare_contract", map[string]any{"path": "openapi.yaml"})
	exits["mcp log"] = logs.String()
	// History, its write-ahead log and the configuration.
	for path, data := range filesUnder(t, filepath.Dir(paths.ConfigFile)) {
		exits["home "+path] = string(data)
	}

	secrets := append([]string{token, issued, url.QueryEscape(token),
		base64.StdEncoding.EncodeToString([]byte(token))}, inSource...)
	for name, text := range exits {
		for _, secret := range secrets {
			if strings.Contains(text, secret) {
				t.Errorf("%s holds %q", name, secret)
			}
		}
	}

	// The known limits stay true; a miss that is fixed leaves this list.
	excerpt := ask("get_source", map[string]any{"path": "notes/limits.java"})
	for _, value := range notMasked {
		if !strings.Contains(excerpt, value) {
			t.Errorf("a known limit is now masked, remove it from the list: %s", value)
		}
	}
}

// connect starts an in-process MCP client of a server of one project.
func connect(t *testing.T, service app.Service, id string, log io.Writer) *mcp.ClientSession {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	serverIn, clientOut := pipe(t)
	clientIn, serverOut := pipe(t)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = mcpserver.New(service, mcpserver.Options{ProjectID: id, Log: log}).Run(ctx, serverIn, serverOut)
	}()
	client := mcp.NewClient(&mcp.Implementation{Name: "hostile-agent", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.IOTransport{Reader: clientIn, Writer: clientOut}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = session.Close()
		_ = serverOut.Close()
		cancel()
		<-done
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

// echoScenarioWithBody is a scenario that can be saved and requested.
const echoScenarioWithBody = `schema: apiwitness.scenario/v1
id: echo
name: Echo
steps:
  - id: send
    operation: POST /api/users
    request:
      body: {name: Ann, email: "{{$randomEmail}}", role: ADMIN}
    assert:
      - status: 201
      - body: echo
        equals: nothing
`
