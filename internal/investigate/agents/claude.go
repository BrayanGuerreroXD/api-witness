package agents

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// claudeTested is the version the restrictions were tried with.
const claudeTested = "2.1.353"

// claudeBudget bounds the cost of one investigation, in US dollars.
const claudeBudget = "1"

const claudeTool = "mcp__" + ServerName + "__"

// Claude drives Claude Code.
type Claude struct {
	// LookPath finds the program; nil means exec.LookPath.
	LookPath func(string) (string, error)
	// AuthStatus answers "claude auth status"; nil asks the program.
	AuthStatus func(ctx context.Context, path string, env []string) ([]byte, error)
}

// Name returns "claude".
func (Claude) Name() string { return "claude" }

// Notice says what running Claude Code means.
func (Claude) Notice(bill Bill) string {
	paid := "A run is billed by API use and costs money; ApiWitness caps one investigation at " +
		claudeBudget + " USD."
	if bill.Subscription {
		paid = "A run uses your Claude subscription; the cost Claude Code reports is an estimate."
	}
	return "ApiWitness starts your installed Claude Code with your account. Excerpts of the code of " +
		"this project, with common secret formats masked (best effort), and the facts about it are sent " +
		"to Anthropic, or to the provider your Claude Code is set up to use, under your agreement with " +
		"them. " + paid
}

// Detect finds Claude Code.
func (c Claude) Detect(ctx context.Context) Status {
	return detect(ctx, "claude", claudeTested, c.LookPath)
}

// claudeSession are variables that tie a process to a running Claude Code
// session. The ones that configure the account are kept.
var claudeSession = []string{
	"CLAUDECODE", "CLAUDE_CODE_ENTRYPOINT", "CLAUDE_CODE_SESSION_ID", "CLAUDE_CODE_CHILD_SESSION",
	"CLAUDE_CODE_SSE_PORT", "CLAUDE_CODE_SIMPLE", "CLAUDE_CODE_MESSAGING_SOCKET",
	"CLAUDE_CODE_MESSAGING_TOKEN", "CLAUDE_AGENT_SDK_MCP_NO_PREFIX",
}

// Command restricts Claude Code with its own flags: no built-in tool, no
// settings file, no other MCP server, and every tool not listed is denied.
func (c Claude) Command(_ context.Context, status Status, job Job) (Command, error) {
	config, err := json.Marshal(map[string]any{"mcpServers": map[string]any{
		ServerName: map[string]any{"type": "stdio", "command": job.Server[0], "args": job.Server[1:]},
	}})
	if err != nil {
		return Command{}, fmt.Errorf("encode the MCP configuration: %w", err)
	}
	file := filepath.Join(job.ControlDir, "mcp.json")
	if err := os.WriteFile(file, config, 0o600); err != nil {
		return Command{}, fmt.Errorf("write the MCP configuration: %w", err)
	}
	var allowed []string
	for _, tool := range Tools() {
		allowed = append(allowed, claudeTool+tool)
	}
	args := []string{
		"--print", "--output-format", "stream-json", "--verbose",
		"--restricted", "--setting-sources", "", "--tools", "",
		"--strict-mcp-config", "--mcp-config", file,
		"--allowedTools", strings.Join(allowed, ","),
		"--permission-mode", "dontAsk", "--permission-prompts", "none",
		"--disable-slash-commands", "--no-chrome", "--no-session-persistence",
		"--max-budget-usd", claudeBudget, "--system-prompt", job.System,
	}
	if job.Model != "" {
		args = append(args, "--model", job.Model)
	}
	return Command{
		Path: status.Path, Args: args, Dir: job.WorkDir, Stdin: job.Prompt,
		Env: claudeEnvironment(job.AllowAPI),
	}, nil
}

type claudeLine struct {
	Type       string `json:"type"`
	Subtype    string `json:"subtype"`
	Model      string `json:"model"`
	Tools      []string
	MCPServers []struct {
		Name   string `json:"name"`
		Status string `json:"status"`
	} `json:"mcp_servers"`
	Message struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
	IsError bool     `json:"is_error"`
	Result  string   `json:"result"`
	Cost    *float64 `json:"total_cost_usd"`
	Turns   int      `json:"num_turns"`
}

// Observe checks what Claude Code says it offers the model, and every call.
func (Claude) Observe(line []byte) Event {
	var in claudeLine
	if json.Unmarshal(line, &in) != nil {
		return Event{}
	}
	known := func(tool string) bool {
		name, ok := strings.CutPrefix(tool, claudeTool)
		return ok && slices.Contains(Tools(), name)
	}
	switch {
	case in.Type == "system" && in.Subtype == "init":
		out := Event{Model: in.Model}
		for _, tool := range in.Tools {
			if !known(tool) {
				out.Violation = "Claude Code offered the tool " + bounded(tool)
			}
		}
		for _, server := range in.MCPServers {
			if server.Name != ServerName {
				out.Violation = "Claude Code loaded the MCP server " + bounded(server.Name)
			} else if server.Status == "failed" {
				out.Violation = "Claude Code could not start the ApiWitness MCP server"
			}
		}
		return out
	case in.Type == "assistant":
		var blocks []struct{ Type, Name string }
		if json.Unmarshal(in.Message.Content, &blocks) != nil {
			return Event{}
		}
		for _, b := range blocks {
			if b.Type != "tool_use" {
				continue
			}
			if !known(b.Name) {
				return Event{Violation: "the model called the tool " + bounded(b.Name)}
			}
			return Event{Tool: strings.TrimPrefix(b.Name, claudeTool)}
		}
	}
	return Event{}
}

// ParseResult reads the final line of the stream, and the last text of the
// model.
func (Claude) ParseResult(output []byte) Report {
	var out Report
	for line := range bytes.Lines(output) {
		var in claudeLine
		if json.Unmarshal(line, &in) != nil {
			continue
		}
		if in.Type == "assistant" {
			if text := spoken(in.Message.Content); text != "" {
				out.Words = text
			}
		}
		if in.Type != "result" {
			continue
		}
		if in.Cost != nil {
			out.Usage = fmt.Sprintf("%.4f USD in %d turns, as Claude Code reports", *in.Cost, in.Turns)
		}
		if in.IsError {
			out.Problem = bounded(in.Subtype + " " + in.Result)
		} else if strings.TrimSpace(in.Result) != "" {
			out.Words = in.Result
		}
	}
	return out
}

// spoken joins the text blocks of a message of the model.
func spoken(content json.RawMessage) string {
	var blocks []struct{ Type, Text string }
	if json.Unmarshal(content, &blocks) != nil {
		return ""
	}
	var out []string
	for _, b := range blocks {
		if b.Type == "text" && strings.TrimSpace(b.Text) != "" {
			out = append(out, b.Text)
		}
	}
	return strings.Join(out, "\n")
}
