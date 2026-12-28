package mcpserver_test

import (
	"context"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

var update = flag.Bool("update", false, "rewrite the tool snapshot")

// TestCL_11_ToolNamesAndInputSchemas fails when a name or an input schema
// changes. Rewrite the snapshot with -update only for a compatible change.
func TestCL_11_ToolNamesAndInputSchemas(t *testing.T) {
	session := connect(t, app.Unimplemented{}, "any")
	listed, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := map[string]any{}
	for _, tool := range listed.Tools {
		snapshot[tool.Name] = tool.InputSchema
	}
	got, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	golden := filepath.Join("testdata", "tools.json")
	if *update {
		write(t, golden, string(got))
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if strings.ReplaceAll(string(want), "\r\n", "\n") != string(got) {
		t.Errorf("tool names or input schemas changed:\n%s", got)
	}
}
