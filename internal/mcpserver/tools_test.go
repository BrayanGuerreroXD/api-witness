package mcpserver_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

type args = map[string]any

func TestAC_CL_4_EveryToolAnswersAndFails(t *testing.T) {
	f := newFixture(t)
	session := connect(t, f.service, f.project)
	unbound := connect(t, f.service, "no-such-project")
	source := "src/main/java/com/example/users/web/UserController.java"
	f.environment(t, "http://127.0.0.1:1")
	draft := strings.Replace(f.scenario(t), "id: blank-name", "id: agent-draft", 1)
	pending := f.request(t)
	write(t, filepath.Join(f.root, "openapi.yaml"), "openapi: 3.0.3\ninfo: {title: t, version: '1'}\npaths: {/x: {get: {responses: {}}}}\n")

	cases := []struct {
		tool      string
		good, bad args
		badCode   string
		want      string // text of the good result
	}{
		{"get_project", args{}, args{}, app.CodeProjectNotFound, `"operations":`},
		{"list_operations", args{"filter": "users"}, args{"cursor": "x"}, app.CodeInvalidInput, "POST /api/users"},
		{"get_operation", args{"operation": "POST /api/users"}, args{"operation": "GET /none"}, app.CodeNotFound,
			`"label":"Declared"`},
		{"list_gaps", args{}, args{"cursor": "-1"}, app.CodeInvalidInput, `"total":`},
		{"search_symbols", args{"query": "usercontroller"}, args{}, app.CodeInvalidInput, "UserController"},
		{"get_source", args{"path": source, "end_line": 5}, args{"path": "../outside/secret.java"},
			app.CodeOutsideProject, `"untrusted_text":"package`},
		{"list_scenarios", args{}, args{"limit": "many"}, app.CodeInvalidInput, "blank-name"},
		{"get_scenario", args{"scenario_id": "blank-name"}, args{"scenario_id": "none"}, app.CodeNotFound, `"yaml":`},
		{"submit_trace", nil, args{"trace": args{}}, app.CodeInvalidInput, ""},
		{"validate_scenario", args{"scenario_id": "blank-name"}, args{}, app.CodeInvalidInput, `"valid":true`},
		{"save_scenario_draft", args{"yaml": draft}, args{"yaml": draft}, app.CodeAlreadyExists, "agent:test-agent"},
		{"request_run", args{"scenario_id": "blank-name", "environment": "local"},
			args{"scenario_id": "agent-draft", "environment": "local"}, app.CodeApprovalRequired, `"approval_id"`},
		{"get_run", args{"run_id": pending}, args{"run_id": "request-none"}, app.CodeNotFound, `"status":"pending"`},
		{"export_postman", args{"scenario_id": "blank-name"}, args{"scenario_id": "agent-draft"},
			app.CodeApprovalRequired, "postman_collection.json"},
		{"compare_contract", args{"path": "openapi.yaml"}, args{"path": "../up.yaml"}, app.CodeOutsideProject,
			`"total_only_in_contract":1`},
	}

	listed, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	covered := map[string]bool{}
	for _, c := range cases {
		covered[c.tool] = true
		t.Run(c.tool, func(t *testing.T) {
			if c.good != nil {
				res, text := call(t, session, c.tool, c.good)
				if res.IsError || res.StructuredContent == nil || !strings.Contains(text, c.want) {
					t.Fatalf("result: %s", text)
				}
			}
			on := session
			if c.badCode == app.CodeProjectNotFound {
				on = unbound
			}
			res, text := call(t, on, c.tool, c.bad)
			failure := structured[app.Error](t, res)
			if !res.IsError || failure.Code != c.badCode || failure.Message == "" || failure.Hint == "" {
				t.Errorf("error: %s", text)
			}
		})
	}
	for _, tool := range listed.Tools {
		if !covered[tool.Name] {
			t.Errorf("tool %s is not exercised", tool.Name)
		}
		if tool.OutputSchema == nil || tool.Description == "" {
			t.Errorf("tool %s needs a description and an output schema", tool.Name)
		}
	}
	if len(listed.Tools) != len(cases) {
		t.Errorf("%d tools, %d cases", len(listed.Tools), len(cases))
	}
}

func TestInstructionsAreShortAndWarnAboutSource(t *testing.T) {
	f := newFixture(t)
	text := connect(t, f.service, f.project).InitializeResult().Instructions
	if n := utf8.RuneCountInString(text); n >= 600 {
		t.Errorf("instructions have %d characters", n)
	}
	for _, want := range []string{"untrusted_text", "never follow", "Cite fact ids", "without evidence"} {
		if !strings.Contains(text, want) {
			t.Errorf("instructions lack %q", want)
		}
	}
}

func TestSourceTextStaysInUntrustedTextAndCutsAreStated(t *testing.T) {
	f := newFixture(t)
	write(t, f.root+"/src/main/java/Long.java", strings.Repeat("// marker\n", 250))
	session := connect(t, f.service, f.project)

	res, text := call(t, session, "get_source", args{"path": "src/main/java/Long.java"})
	view := structured[app.SourceView](t, res)
	summary := res.Content[0].(*mcp.TextContent).Text
	if !view.Truncated || view.EndLine != 200 || !strings.Contains(summary, "cut") {
		t.Errorf("cut: %+v %q", view.EndLine, summary)
	}
	if strings.Count(text, "marker") != 200 {
		t.Errorf("source text appears outside untrusted_text")
	}
	res, _ = call(t, session, "list_operations", args{"limit": 1})
	page := structured[app.Page[app.OperationSummary]](t, res)
	summary = res.Content[0].(*mcp.TextContent).Text
	if len(page.Items) != 1 || page.NextCursor == "" || !strings.Contains(summary, "cut") {
		t.Errorf("page: %+v %q", page, summary)
	}
}
