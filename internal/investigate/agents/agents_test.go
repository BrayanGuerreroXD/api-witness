package agents

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func job(t *testing.T) Job {
	t.Helper()
	return Job{
		Server:  []string{`C:\Program Files\aw\apiwitness.exe`, "mcp", "--project", "p"},
		WorkDir: t.TempDir(), ControlDir: t.TempDir(), System: "system", Prompt: "about \"x\" & del *",
	}
}

func TestAC_IN_6_ClaudeIsStartedWithoutToolsSettingsOrOtherServers(t *testing.T) {
	t.Setenv("CLAUDECODE", "1")
	j := job(t)
	command, err := Claude{}.Command(t.Context(), Status{Path: "claude.exe"}, j)
	if err != nil {
		t.Fatal(err)
	}
	has := func(name, value string) bool {
		i := slices.Index(command.Args, name)
		return i >= 0 && i+1 < len(command.Args) && command.Args[i+1] == value
	}
	for name, value := range map[string]string{
		"--setting-sources": "", "--tools": "", "--permission-mode": "dontAsk", "--permission-prompts": "none",
		"--mcp-config": filepath.Join(j.ControlDir, "mcp.json"),
	} {
		if !has(name, value) {
			t.Errorf("%s is not %q in %q", name, value, command.Args)
		}
	}
	for _, flag := range []string{"--restricted", "--strict-mcp-config", "--disable-slash-commands"} {
		if !slices.Contains(command.Args, flag) {
			t.Errorf("missing %s", flag)
		}
	}
	allowed := command.Args[slices.Index(command.Args, "--allowedTools")+1]
	if got := strings.Split(allowed, ","); len(got) != len(Tools()) || strings.Contains(allowed, "request_run") {
		t.Errorf("allowed: %s", allowed)
	}
	// IN-13, IN-14: the empty folder, and the prompt outside the arguments.
	if command.Dir != j.WorkDir || command.Stdin != j.Prompt || slices.Contains(command.Args, j.Prompt) {
		t.Errorf("command: %+v", command)
	}
	if slices.Contains(command.Env, "CLAUDECODE=1") || !slices.Contains(command.Env, "CLAUDE_CODE_DISABLE_CLAUDE_MDS=1") {
		t.Error("environment")
	}
}

func TestAnAgentThatOffersMoreIsStopped(t *testing.T) {
	init := func(tools, servers string) string {
		return `{"type":"system","subtype":"init","model":"m","tools":[` + tools + `],"mcp_servers":[` + servers + `]}`
	}
	const ours = `{"name":"apiwitness","status":"connected"}`
	tests := []struct {
		name, line string
		stopped    bool
	}{
		{"ours", init(`"mcp__apiwitness__get_source"`, ours), false},
		{"a shell", init(`"Bash"`, ours), true},
		{"another tool of ours", init(`"mcp__apiwitness__request_run"`, ours), true},
		{"another server", init(``, ours+`,{"name":"mail","status":"connected"}`), true},
		{"our server failed", init(``, `{"name":"apiwitness","status":"failed"}`), true},
		{"a call of a shell", `{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash"}]}}`, true},
		{"a call of ours", `{"type":"assistant","message":{"content":[{"type":"tool_use","name":"mcp__apiwitness__list_gaps"}]}}`, false},
		{"text", `not json`, false},
	}
	for _, tt := range tests {
		if got := (Claude{}).Observe([]byte(tt.line)); (got.Violation != "") != tt.stopped {
			t.Errorf("%s: %+v", tt.name, got)
		}
	}
	if (OpenCode{}).Observe([]byte(`{"type":"tool_use","part":{"tool":"bash"}}`)).Violation == "" {
		t.Error("opencode shell call")
	}
	if got := (OpenCode{}).Observe([]byte(`{"type":"tool_use","part":{"tool":"apiwitness_get_source"}}`)); got.Tool != "get_source" {
		t.Errorf("opencode: %+v", got)
	}
}

func TestUsageIsOnlyWhatTheAgentReports(t *testing.T) {
	got := Claude{}.ParseResult([]byte(`{"type":"result","subtype":"success","total_cost_usd":0.5,"num_turns":3}` + "\n"))
	if !strings.HasPrefix(got.Usage, "0.5000 USD in 3 turns") || got.Problem != "" {
		t.Errorf("claude: %+v", got)
	}
	if got := (Claude{}).ParseResult(nil); got.Usage != "" {
		t.Errorf("silent claude: %+v", got)
	}
	got = OpenCode{}.ParseResult([]byte(`{"type":"step_finish","part":{"cost":0.25}}` + "\n" +
		`{"type":"step_finish","part":{"cost":0.25}}` + "\n"))
	if !strings.HasPrefix(got.Usage, "0.5000 USD") {
		t.Errorf("opencode: %+v", got)
	}
}

func TestOpenCodeIsLaunchedOnlyWhenItResolvesNothingElse(t *testing.T) {
	const config = `{"mcp":{"apiwitness":{}},"plugin":[]}`
	const agent = `{"name":"apiwitness","tools":{"bash":false,"read":false}}`
	tests := []struct {
		name, config, agent string
		ok                  bool
	}{
		{"restricted", "migrating...\n" + config, agent, true},
		{"a tool", config, `{"name":"apiwitness","tools":{"bash":true}}`, false},
		{"a server", `{"mcp":{"apiwitness":{},"mail":{}}}`, agent, false},
		{"a plugin", `{"mcp":{"apiwitness":{}},"plugin":["x"]}`, agent, false},
		{"no agent", config, `{}`, false},
		{"no answer", ``, agent, false},
	}
	for _, tt := range tests {
		err := verifyOpenCode(func(args ...string) ([]byte, error) {
			if args[0] == "config" {
				return []byte(tt.config), nil
			}
			return []byte(tt.agent), nil
		})
		if (err == nil) != tt.ok {
			t.Errorf("%s: %v", tt.name, err)
		}
	}
}

func TestAC_IN_9_AnAgentThatCannotBeLaunchedSaysHowToContinue(t *testing.T) {
	found := func(path string) func(string) (string, error) {
		return func(string) (string, error) { return path, nil }
	}
	missing := func(string) (string, error) { return "", errors.New("not found") }
	ctx := context.Background()
	if got := (Claude{LookPath: missing}).Detect(ctx); got.Installed || got.Message == "" {
		t.Errorf("missing: %+v", got)
	}
	shim := filepath.Join(t.TempDir(), "opencode.cmd")
	if err := os.WriteFile(shim, nil, 0o700); err != nil {
		t.Fatal(err)
	}
	if got := (OpenCode{LookPath: found(shim)}).Detect(ctx); !got.MCPOnly || got.Message == "" {
		t.Errorf("shim: %+v", got)
	}
	if got := (Codex{}).Detect(ctx); !got.MCPOnly {
		t.Errorf("codex: %+v", got)
	}
	if _, err := (Codex{}).Command(ctx, Status{}, job(t)); err == nil {
		t.Error("codex was given a command")
	}
}

func TestOneInvestigationAtATime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lock")
	release, err := Lock(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Lock(path); !errors.Is(err, ErrBusy) {
		t.Errorf("second: %v", err)
	}
	release()
	again, err := Lock(path)
	if err != nil {
		t.Fatal(err)
	}
	again()
}

func TestTheLastWordsOfAnAgentAreKept(t *testing.T) {
	const said = `{"type":"assistant","message":{"content":[{"type":"text","text":"looking"}]}}` + "\n"
	got := Claude{}.ParseResult([]byte(said))
	if got.Words != "looking" {
		t.Errorf("claude without a result: %+v", got)
	}
	got = Claude{}.ParseResult([]byte(said + `{"type":"result","subtype":"success","result":"done"}` + "\n"))
	if got.Words != "done" {
		t.Errorf("claude: %+v", got)
	}
	got = OpenCode{}.ParseResult([]byte(`{"type":"text","part":{"text":"done"}}` + "\n"))
	if got.Words != "done" {
		t.Errorf("opencode: %+v", got)
	}
}
