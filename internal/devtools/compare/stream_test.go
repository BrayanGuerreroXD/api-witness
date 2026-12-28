package main

import (
	"errors"
	"path/filepath"
	"testing"
)

func transcriptOf(arm, repo string) *transcript {
	return &transcript{arm: arm, repo: repo, tools: map[string]int{}, pending: map[string]string{}}
}

func TestTheRunIsStoppedWhenItCouldBeBilledOrIsNotItsArm(t *testing.T) {
	init := func(source, tools, servers string) string {
		return `{"type":"system","subtype":"init","apiKeySource":"` + source + `","tools":[` + tools +
			`],"mcp_servers":[` + servers + `]}`
	}
	const ours = `{"name":"apiwitness","status":"connected"}`
	tests := []struct {
		name, arm, line string
		stop            bool
	}{
		{"subscription", armAlone, init("none", `"Read","Grep","Glob"`, ""), false},
		{"with", armWith, init("none", `"Read","mcp__apiwitness__get_operation"`, ours), false},
		{"api key", armAlone, init("ANTHROPIC_API_KEY", `"Read"`, ""), true},
		{"a shell", armAlone, init("none", `"Bash"`, ""), true},
		{"server in alone", armAlone, init("none", `"Read"`, ours), true},
		{"a write tool", armWith, init("none", `"mcp__apiwitness__request_run"`, ours), true},
		{"server missing", armWith, init("none", `"Read"`, ""), true},
		{"limit result", armAlone, `{"type":"result","is_error":true,"result":"You have hit your usage limit"}`, true},
		{"limit event", armAlone, `{"type":"rate_limit_event","rate_limit_info":{"status":"rejected"}}`, true},
		{"overage", armAlone, `{"type":"rate_limit_event","rate_limit_info":{"status":"allowed","isUsingOverage":true}}`, true},
		{"allowed", armAlone, `{"type":"rate_limit_event","rate_limit_info":{"status":"allowed"}}`, false},
		{"budget", armAlone, `{"type":"result","subtype":"error_max_budget_usd","is_error":true}`, false},
	}
	for _, tt := range tests {
		err := transcriptOf(tt.arm, "repo").read([]byte(tt.line))
		if errors.Is(err, errStop) != tt.stop {
			t.Errorf("%s: %v", tt.name, err)
		}
	}
}

func TestAReadOutsideTheRepositoryIsSeenWhenItSucceeded(t *testing.T) {
	repo := t.TempDir()
	call := func(name, key, value string) string {
		return `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"1","name":"` + name +
			`","input":{"` + key + `":"` + filepath.ToSlash(value) + `"}}]}}`
	}
	result := func(failed string) string {
		return `{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"1","is_error":` + failed + `,"content":"x"}]}}`
	}
	tests := []struct {
		name, call, failed string
		escaped            bool
	}{
		{"inside", call("Read", "file_path", filepath.Join(repo, "a.js")), "false", false},
		{"relative", call("Grep", "path", "src"), "false", false},
		{"a pattern to find", call("Grep", "pattern", "/api/users"), "false", false},
		{"above", call("Read", "file_path", "../truth.json"), "false", true},
		{"elsewhere", call("Glob", "pattern", filepath.Join(t.TempDir(), "*")), "false", true},
		{"denied", call("Read", "file_path", "../truth.json"), "true", false},
	}
	for _, tt := range tests {
		tr := transcriptOf(armAlone, repo)
		for _, line := range []string{tt.call, result(tt.failed)} {
			if err := tr.read([]byte(line)); err != nil {
				t.Fatal(err)
			}
		}
		if (len(tr.escapes) > 0) != tt.escaped {
			t.Errorf("%s: %v", tt.name, tr.escapes)
		}
	}
}

func TestRedactionRemovesPathsAndAddresses(t *testing.T) {
	r := &redactor{}
	r.add(`C:\Users\Someone\repos`, "<repos>")
	r.add("Someone", "<user>")
	got := string(r.apply([]byte(`"C:\\Users\\Someone\\repos\\a c:/users/someone/repos /c/Users/Someone/repos x@y.org ~\SOMEON~1"`)))
	want := `"<repos>\\a <repos> <repos> <email> ~\<user>"`
	if got != want {
		t.Errorf("got %s", got)
	}
}
