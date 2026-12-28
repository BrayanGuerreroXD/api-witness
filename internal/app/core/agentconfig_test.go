package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

func TestAgentConfigKeepsWhatTheProjectFileHolds(t *testing.T) {
	f := newShop(t, Options{ServerPath: `C:\aw\apiwitness.exe`})
	ctx := context.Background()
	configure := func(agent string, write bool) (app.AgentConfigView, error) {
		return f.AgentConfig(ctx, app.AgentConfigRequest{ProjectID: f.id, Agent: agent, Write: write})
	}
	file := filepath.Join(f.root, ".mcp.json")

	view, err := configure("claude", false)
	if err != nil || view.Written || !strings.Contains(view.Content, `"--project"`) {
		t.Fatalf("print: %+v %v", view, err)
	}
	if _, err := os.Stat(file); err == nil {
		t.Fatal("printing wrote the file")
	}

	write(t, file, `{"mcpServers":{"other":{"command":"x","timeout":12345678901234567}},"mine":true}`)
	if _, err := configure("claude", true); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"other"`, `12345678901234567`, `"mine": true`, `"apiwitness"`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("%s is missing from %s", want, data)
		}
	}
	for _, broken := range []string{"{ // comment\n}", `[]`, `{"mcpServers":[]}`, `{}{}`} {
		write(t, file, broken)
		_, err := configure("claude", true)
		wantCode(t, err, app.CodeInvalidInput)
		if data, _ := os.ReadFile(file); string(data) != broken {
			t.Errorf("%q was rewritten", broken)
		}
	}

	view, err = configure("opencode", true)
	if err != nil || !view.Written || filepath.Base(view.Path) != "opencode.json" {
		t.Errorf("opencode: %+v %v", view, err)
	}
	view, err = configure("codex", false)
	if err != nil || view.Path != "" || !strings.Contains(view.Content, "Unverified") ||
		!strings.Contains(view.Content, "[mcp_servers.apiwitness]") {
		t.Errorf("codex: %+v %v", view, err)
	}
	_, err = configure("codex", true)
	wantCode(t, err, app.CodeInvalidInput)
	_, err = configure("vim", false)
	wantCode(t, err, app.CodeInvalidInput)
}
