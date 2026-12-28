package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/investigate/agents"
)

// The two arms.
const (
	armAlone = "alone"
	armWith  = "apiwitness"
)

// estimatedRun bounds the estimated usage of one run, estimatedTotal that of
// the whole comparison. On a subscription these are estimates, not charges.
const (
	estimatedRun   = 0.25
	estimatedTotal = 5.0
)

var builtin = []string{"Read", "Grep", "Glob"}

// readTools are the tools of the ApiWitness server that only read; writeTools
// are hidden from the agent.
var (
	readTools = []string{
		"get_project", "list_operations", "get_operation", "list_gaps", "search_symbols", "get_source",
		"list_scenarios", "get_scenario", "validate_scenario",
	}
	writeTools = []string{"save_scenario_draft", "submit_trace", "request_run", "get_run", "export_postman"}
)

const serverPrefix = "mcp__apiwitness__"

func prefixed(tools []string) string {
	var out []string
	for _, t := range tools {
		out = append(out, serverPrefix+t)
	}
	return strings.Join(out, ",")
}

const system = "You write API tests from the source code of a project. You can only read."

// task is the text an agent is given: the same in both arms.
func task(t truth) string {
	return fmt.Sprintf(`Write the API tests of one endpoint of the project in the current folder.

Endpoint: %s %s. It %s.

Find out from the source code what the endpoint accepts and what it answers. List only what the code of this project does, not what such endpoints usually do. Do not try to run or change anything.

Answer with one JSON object and nothing else, of this shape:

{"request_fields": [{"in": "body", "name": "wrapper.field", "type": "string", "rules": ["required"]}],
 "tests": [{"name": "short name", "condition": "success", "status": 200, "response_fields": ["wrapper.field"]}]}

request_fields: every field of the request body that the code reads. "name" is the dotted path in the JSON exactly as it is sent, including any wrapper object. "type" is one of string, integer, number, boolean, array, object. "rules" holds only what the code enforces, from: required (a request without the field is rejected), not_blank (an empty string is rejected), email, url, unique (a value already taken is rejected), min_length=N, max_length=N, min=N, max=N, enum, pattern.

tests: one test for each different behaviour of the endpoint. "status" is the HTTP status code the test expects. "condition" is one of success, invalid_input (the request itself is rejected), conflict (it clashes with existing data), unauthenticated, forbidden, not_found, server_error, other. "response_fields" are the dotted paths of the response body that the test asserts.
`, t.Method, t.Path, t.About)
}

func digest(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// session is the variables that tie a process to a running Claude Code session.
var session = []string{
	"CLAUDECODE", "CLAUDE_CODE_ENTRYPOINT", "CLAUDE_CODE_SESSION_ID", "CLAUDE_CODE_CHILD_SESSION",
	"CLAUDE_CODE_SSE_PORT", "CLAUDE_CODE_SIMPLE", "CLAUDE_CODE_MESSAGING_SOCKET",
	"CLAUDE_CODE_MESSAGING_TOKEN", "CLAUDE_AGENT_SDK_MCP_NO_PREFIX",
}

// childEnv is the environment of the agent: this one without the session it
// may be started from. Variables that decide billing are left in place so that
// the gate sees them.
func childEnv(set ...string) []string {
	out := slices.DeleteFunc(os.Environ(), func(v string) bool {
		name, _, _ := strings.Cut(v, "=")
		return slices.ContainsFunc(session, func(s string) bool { return strings.EqualFold(s, name) })
	})
	return append(out, set...)
}

// server is how the ApiWitness server of one repository is started.
type server struct {
	program, project, home string
}

// command prepares one run. Both arms differ only in the MCP server and the
// permission to call its read tools.
func command(o options, work, repo string, t truth, arm string, s server) (agents.Command, error) {
	servers := map[string]any{}
	if arm == armWith {
		servers["apiwitness"] = map[string]any{
			"type": "stdio", "command": s.program, "args": []string{"mcp", "--project", s.project},
			"env": map[string]string{"APIWITNESS_HOME": s.home},
		}
	}
	config, err := json.Marshal(map[string]any{"mcpServers": servers})
	if err != nil {
		return agents.Command{}, fmt.Errorf("encode the MCP configuration: %w", err)
	}
	file := filepath.Join(work, "mcp-"+t.Repository+"-"+arm+".json")
	if err := os.WriteFile(file, config, 0o600); err != nil {
		return agents.Command{}, fmt.Errorf("write the MCP configuration: %w", err)
	}
	args := []string{
		"--print", "--output-format", "stream-json", "--verbose",
		"--restricted", "--setting-sources", "", "--strict-mcp-config", "--mcp-config", file,
		"--tools", strings.Join(builtin, ","),
		"--permission-mode", "dontAsk", "--permission-prompts", "none",
		"--disable-slash-commands", "--no-chrome", "--no-session-persistence",
		"--max-budget-usd", fmt.Sprintf("%.2f", estimatedRun),
		"--model", o.model, "--effort", "medium", "--system-prompt", system,
	}
	if arm == armWith {
		args = append(args, "--allowedTools", prefixed(readTools), "--disallowedTools", prefixed(writeTools))
	}
	env := childEnv("CLAUDE_CODE_DISABLE_CLAUDE_MDS=1", "CLAUDE_CODE_DISABLE_AUTO_MEMORY=1")
	program := o.claude
	if o.agent == "fake" {
		if program, err = os.Executable(); err != nil {
			return agents.Command{}, fmt.Errorf("find the fake agent: %w", err)
		}
		env = append(env, fakeVariable+"=1")
	}
	return agents.Command{Path: program, Args: args, Dir: repo, Env: env, Stdin: task(t)}, nil
}
