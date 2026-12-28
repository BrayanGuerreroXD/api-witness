package mcpserver_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/mcpserver"
)

type traceService struct {
	app.Unimplemented
	got []app.SubmitTraceRequest
}

func (s *traceService) SubmitTrace(_ context.Context, req app.SubmitTraceRequest) (app.TraceResult, error) {
	s.got = append(s.got, req)
	return app.TraceResult{Failures: []app.CheckFailure{{Check: "IN-3", Step: 1, Message: "bad quote"}}, AttemptsLeft: 2}, nil
}

func TestAC_IN_7_AnInvestigationServesOnlyReadToolsAndItsGap(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, app.ModelFile), "model-x\n")
	service := &traceService{}
	session := connectWith(t, service, mcpserver.Options{ProjectID: "p", Investigation: &mcpserver.Investigation{
		InvestigationSession: app.InvestigationSession{GapID: "gap-1", Agent: "claude"}, Dir: dir,
	}})

	listed, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range listed.Tools {
		names = append(names, tool.Name)
	}
	slices.Sort(names)
	want := []string{
		"get_operation", "get_project", "get_source", "list_gaps", "list_operations", "search_symbols", "submit_trace",
	}
	if !slices.Equal(names, want) {
		t.Errorf("tools: %v", names)
	}
	if _, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "request_run"}); err == nil {
		t.Error("request_run can be called")
	}

	res, text := call(t, session, "submit_trace", args{"trace": args{"gap_id": "gap-2"}})
	if !res.IsError || len(service.got) != 0 {
		t.Errorf("another gap: %s", text)
	}
	res, text = call(t, session, "submit_trace", args{"trace": args{"gap_id": "gap-1"}, "model": "claimed"})
	if res.IsError || len(service.got) != 1 || !strings.Contains(text, "IN-3 step 1") {
		t.Fatalf("result: %s", text)
	}
	if got := service.got[0]; got.Agent != "claude" || got.Model != "model-x" || got.ProjectID != "p" {
		t.Errorf("request: %+v", got)
	}
	recorded, err := os.ReadFile(filepath.Join(dir, app.ResultsFile))
	if err != nil || !strings.Contains(string(recorded), `"attempts_left":2`) {
		t.Errorf("recorded %q: %v", recorded, err)
	}
}

func TestTheTraceSchemaIsTheInputOfSubmitTrace(t *testing.T) {
	session := connect(t, app.Unimplemented{}, "any")
	listed, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range listed.Tools {
		if tool.Name == "submit_trace" {
			text := marshalled(t, tool.InputSchema)
			for _, want := range []string{`"gap_id"`, `"$defs"`, `"handled_by"`, `"quote"`} {
				if !strings.Contains(text, want) {
					t.Errorf("schema lacks %s", want)
				}
			}
		}
	}
}

func marshalled(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
