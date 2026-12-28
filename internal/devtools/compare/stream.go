package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	errStop  = errors.New("stop the whole comparison")
	usageEnd = regexp.MustCompile(`(?i)usage limit|rate limit|limit reached|hit your .{0,20}limit|out of (extra )?usage|\b429\b`)
)

// transcript follows the output of one run.
type transcript struct {
	arm, repo string
	lines     []json.RawMessage // what is kept of each line, without file contents
	answer    string
	model     string
	version   string
	cost      float64
	hasCost   bool
	turns     int
	problem   string
	initSeen  bool
	done      bool // a result line arrived
	tools     map[string]int
	escapes   []string          // reads outside the repository that succeeded
	pending   map[string]string // tool call id to what would be an escape
}

type block struct {
	Type      string          `json:"type"`
	Text      string          `json:"text,omitempty"`
	Name      string          `json:"name,omitempty"`
	ID        string          `json:"id,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	Content   json.RawMessage `json:"content,omitempty"`
	IsError   bool            `json:"is_error,omitempty"`
}

type line struct {
	Type      string   `json:"type"`
	Subtype   string   `json:"subtype"`
	Model     string   `json:"model"`
	Version   string   `json:"claude_code_version"`
	KeySource string   `json:"apiKeySource"`
	Tools     []string `json:"tools"`
	Servers   []struct {
		Name   string `json:"name"`
		Status string `json:"status"`
	} `json:"mcp_servers"`
	Message struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
	Limit   map[string]any `json:"rate_limit_info"`
	IsError bool           `json:"is_error"`
	Result  string         `json:"result"`
	Cost    *float64       `json:"total_cost_usd"`
	Turns   int            `json:"num_turns"`
	Usage   map[string]any `json:"usage"`
}

// keptUsage are the only counts of a result that are stored. The rest of what
// Claude Code reports there, and every event about rate limits, describes the
// account and its plan: it is never written.
var keptUsage = []string{
	"input_tokens", "output_tokens", "cache_creation_input_tokens", "cache_read_input_tokens",
}

func tokens(usage map[string]any) map[string]float64 {
	out := map[string]float64{}
	for _, name := range keptUsage {
		if n, ok := usage[name].(float64); ok {
			out[name] = n
		}
	}
	return out
}

func (t *transcript) keep(v any) {
	if data, err := json.Marshal(v); err == nil {
		t.lines = append(t.lines, data)
	}
}

// read takes one line. An error stops the agent; errStop also ends the
// comparison. Only listed parts of a line are kept, so that no source of the
// analysed projects is copied.
func (t *transcript) read(data []byte) error {
	var in line
	if json.Unmarshal(data, &in) != nil {
		return nil
	}
	switch in.Type {
	case "system":
		if in.Subtype == "init" {
			return t.init(in)
		}
	case "assistant", "user":
		t.message(in)
	case "rate_limit_event":
		if status, _ := in.Limit["status"].(string); status == "rejected" {
			return fmt.Errorf("%w: the usage limit of the subscription was reached", errStop)
		}
		if over, _ := in.Limit["isUsingOverage"].(bool); over {
			return fmt.Errorf("%w: Claude Code reports usage beyond the subscription, which is billed", errStop)
		}
	case "result":
		t.done, t.answer, t.turns = true, in.Result, in.Turns
		if in.Cost != nil {
			t.cost, t.hasCost = *in.Cost, true
		}
		if in.IsError {
			t.problem = strings.TrimSpace(in.Subtype + " " + in.Result)
		}
		t.keep(map[string]any{"type": in.Type, "subtype": in.Subtype, "is_error": in.IsError, "result": in.Result,
			"total_cost_usd": in.Cost, "num_turns": in.Turns, "usage": tokens(in.Usage)})
		if in.IsError && usageEnd.MatchString(t.problem) {
			return fmt.Errorf("%w: the usage limit of the subscription was reached", errStop)
		}
	}
	return nil
}

// init checks that the run is on a subscription and offers what its arm may.
func (t *transcript) init(in line) error {
	t.initSeen, t.model, t.version = true, in.Model, in.Version
	t.keep(map[string]any{"type": in.Type, "subtype": in.Subtype, "model": in.Model, "tools": in.Tools,
		"mcp_servers": in.Servers, "apiKeySource": in.KeySource, "claude_code_version": in.Version})
	if in.KeySource != "none" {
		return fmt.Errorf("%w: the agent reports the key source %q, not a subscription sign-in", errStop, in.KeySource)
	}
	for _, tool := range in.Tools {
		if !t.allowed(tool) {
			return fmt.Errorf("%w: the agent offers the tool %s", errStop, tool)
		}
	}
	connected := false
	for _, s := range in.Servers {
		if t.arm != armWith || s.Name != "apiwitness" || s.Status == "failed" {
			return fmt.Errorf("%w: unexpected or failed MCP server %s (%s)", errStop, s.Name, s.Status)
		}
		connected = true
	}
	if t.arm == armWith && !connected {
		return fmt.Errorf("%w: the ApiWitness server was not loaded", errStop)
	}
	return nil
}

func (t *transcript) allowed(tool string) bool {
	if slices.Contains(builtin, tool) {
		return true
	}
	name, ok := strings.CutPrefix(tool, serverPrefix)
	return ok && t.arm == armWith && slices.Contains(readTools, name)
}

func (t *transcript) message(in line) {
	var blocks []block
	if json.Unmarshal(in.Message.Content, &blocks) != nil {
		return
	}
	var kept []block
	for _, b := range blocks {
		switch b.Type {
		case "text":
			kept = append(kept, block{Type: b.Type, Text: b.Text})
		case "tool_use":
			t.tools[b.Name]++
			if why := t.outside(b); why != "" {
				t.pending[b.ID] = why
			}
			kept = append(kept, block{Type: b.Type, Name: b.Name, ID: b.ID, Input: b.Input})
		case "tool_result":
			if why := t.pending[b.ToolUseID]; why != "" && !b.IsError {
				t.escapes = append(t.escapes, why)
			}
			size, _ := json.Marshal(fmt.Sprintf("[%d bytes not kept]", len(b.Content)))
			kept = append(kept, block{Type: b.Type, ToolUseID: b.ToolUseID, IsError: b.IsError, Content: size})
		}
	}
	if len(kept) > 0 {
		t.keep(map[string]any{"type": in.Type, "message": map[string]any{"content": kept}})
	}
}

// outside says why a call would give the agent more than its arm may see.
func (t *transcript) outside(b block) string {
	if !t.allowed(b.Name) {
		return "called " + b.Name
	}
	if !slices.Contains(builtin, b.Name) {
		return ""
	}
	var in map[string]any
	if json.Unmarshal(b.Input, &in) != nil {
		return ""
	}
	for _, key := range []string{"file_path", "path", "pattern"} {
		value, _ := in[key].(string)
		// A pattern of Grep is a text to find, not a place.
		if value == "" || key == "pattern" && b.Name != "Glob" {
			continue
		}
		path := filepath.FromSlash(value)
		if !filepath.IsAbs(path) {
			path = filepath.Join(t.repo, path)
		}
		rel, err := filepath.Rel(t.repo, path)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return b.Name + " outside the repository"
		}
	}
	return ""
}
