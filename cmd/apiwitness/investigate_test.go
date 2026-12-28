package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/app/core"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/investigate/fakeagent"
)

// onPath installs the program at fake as "claude" and hides every real agent.
func onPath(t *testing.T, fake string) {
	t.Helper()
	data, err := os.ReadFile(fake)
	if err != nil {
		t.Fatal(err)
	}
	name := "claude"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv(agentPath, dir) // for the built program
}

func TestAC_IN_4_InvestigateWithTheCompiledBinary(t *testing.T) {
	binary, home := build(t), t.TempDir()
	run := compiled(binary, home)
	fixture, err := filepath.Abs(filepath.Join("..", "..", "testdata", "spring", "ambiguous"))
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(t.TempDir(), "shop")
	if err := os.CopyFS(root, os.DirFS(fixture)); err != nil {
		t.Fatal(err)
	}
	if got := run(t, root, "analyze"); got.code != 0 {
		t.Fatalf("analyze: %+v", got)
	}
	var gaps struct {
		Data struct {
			Gaps []struct{ ID string }
		}
	}
	got := run(t, root, "gaps", "--json")
	if err := json.Unmarshal([]byte(got.stdout), &gaps); err != nil || len(gaps.Data.Gaps) != 1 {
		t.Fatalf("gaps: %+v %v", got, err)
	}
	gap := gaps.Data.Gaps[0].ID

	fake := fakeagent.Build(t) // built while the go tool is still on PATH
	// AC-IN-9: with no agent installed, the command explains what to do.
	t.Setenv("PATH", t.TempDir())
	if got := run(t, root, "agents"); got.code != 0 || !strings.Contains(got.stdout, "install claude") {
		t.Errorf("agents: %+v", got)
	}
	onPath(t, fake)
	// IN-16: without a terminal nothing is accepted for the user.
	if got := run(t, root, "investigate", gap, "--agent", "claude"); got.code != 3 ||
		!strings.Contains(got.stderr, "consent_required") {
		t.Fatalf("without consent: %+v", got)
	}

	t.Setenv(config.HomeEnv, home)
	service, err := core.NewDefault("")
	if err != nil {
		t.Fatal(err)
	}
	projects, err := service.ListProjects(context.Background(), app.PageRequest{})
	if err != nil {
		t.Fatal(err)
	}
	request := app.ConsentRequest{ProjectID: projects.Items[0].ID, Agent: "claude"}
	if _, err := service.AcceptConsent(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	if err := service.Close(); err != nil {
		t.Fatal(err)
	}

	trace := filepath.Join(t.TempDir(), "trace.json")
	if err := os.WriteFile(trace, []byte(ambiguousTrace(gap)), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(fakeagent.EnvSubmit, trace)
	got = run(t, root, "investigate", gap, "--agent", "claude")
	if got.code != 0 || !strings.Contains(got.stdout, "Traced by agent") {
		t.Fatalf("investigate: %+v", got)
	}
	// AC-IN-3: the label is on every read of the fact.
	got = run(t, root, "show", "POST /api/orders")
	if lines := strings.Split(got.stdout, "\n"); !slices.ContainsFunc(lines, func(line string) bool {
		return strings.Contains(line, "[Traced by agent]") && strings.Contains(line, "402")
	}) {
		t.Errorf("show: %+v", got)
	}
	got = run(t, root, "mcp", "install", "claude")
	if got.code != 0 || !strings.Contains(got.stdout, `"mcpServers"`) {
		t.Errorf("install: %+v", got)
	}
}

// ambiguousTrace resolves the gap of the ambiguous fixture.
func ambiguousTrace(gap string) string {
	step := func(from, to, relation, file string, start, end int, quote string) map[string]any {
		return map[string]any{"from": from, "to": to, "relation": relation, "cite": map[string]any{
			"path": "src/main/java/shop/" + file, "lines": []int{start, end}, "quote": quote,
		}}
	}
	data, _ := json.Marshal(map[string]any{
		"gap_id": gap,
		"conclusion": map[string]any{"kind": "outcome", "operation": "POST /api/orders",
			"condition": "exception:CreditLimitException", "status": 402},
		"steps": []any{
			step("OrderService.create", "StandardOrderService.create", "implements", "StandardOrderService.java", 8, 8,
				"public class StandardOrderService implements OrderService {"),
			step("StandardOrderService.create", "CreditLimitException", "throws", "StandardOrderService.java", 13, 13,
				"throw new CreditLimitException();"),
			step("CreditLimitException", "ApiErrors.creditLimit", "handled_by", "ApiErrors.java", 17, 19,
				"@ExceptionHandler(CreditLimitException.class) @ResponseStatus(HttpStatus.PAYMENT_REQUIRED) "+
					"public void creditLimit()"),
		},
	})
	return string(data)
}
