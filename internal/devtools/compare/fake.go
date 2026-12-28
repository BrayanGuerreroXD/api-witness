package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// fakeVariable makes this program behave as the fake agent.
const fakeVariable = "COMPARE_FAKE_AGENT"

// fakeAnswer is obviously not about any of the endpoints.
const fakeAnswer = `{"request_fields":[{"in":"body","name":"user.email","type":"string","rules":["required","email"]}],` +
	`"tests":[{"name":"fake","condition":"success","status":201,"response_fields":["user.token"]},` +
	`{"name":"fake","condition":"other","status":418,"response_fields":[]}]}`

// runFake prints what a run of Claude Code prints. With an MCP server in its
// configuration it starts it and calls one tool, to prove the wiring.
func runFake(ctx context.Context, args []string, out io.Writer) error {
	at := slices.Index(args, "--mcp-config")
	if at < 0 || at+1 >= len(args) {
		return errors.New("fake agent: no --mcp-config")
	}
	data, err := os.ReadFile(args[at+1])
	if err != nil {
		return fmt.Errorf("fake agent: %w", err)
	}
	var config struct {
		Servers map[string]struct {
			Command string            `json:"command"`
			Args    []string          `json:"args"`
			Env     map[string]string `json:"env"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("fake agent: %w", err)
	}
	encoder := json.NewEncoder(out)
	servers := []map[string]string{}
	tools := slices.Clone(builtin)
	var session *mcp.ClientSession
	if s, ok := config.Servers["apiwitness"]; ok {
		cmd := exec.CommandContext(ctx, s.Command, s.Args...)
		cmd.Env = os.Environ()
		for name, value := range s.Env {
			cmd.Env = append(cmd.Env, name+"="+value)
		}
		client := mcp.NewClient(&mcp.Implementation{Name: "fake", Version: "1"}, nil)
		if session, err = client.Connect(ctx, &mcp.CommandTransport{Command: cmd}, nil); err != nil {
			return fmt.Errorf("fake agent: connect: %w", err)
		}
		defer func() { _ = session.Close() }()
		servers = append(servers, map[string]string{"name": "apiwitness", "status": "connected"})
		for _, name := range readTools {
			tools = append(tools, serverPrefix+name)
		}
	}
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("fake agent: %w", err)
	}
	emit := []any{map[string]any{"type": "system", "subtype": "init", "model": "fake", "apiKeySource": "none",
		"tools": tools, "mcp_servers": servers, "cwd": cwd, "claude_code_version": "fake"}}
	name, input := "Read", map[string]any{"file_path": filepath.Join(cwd, "index.js")}
	if session != nil {
		if _, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_operations"}); err != nil {
			return fmt.Errorf("fake agent: list_operations: %w", err)
		}
		name, input = serverPrefix+"list_operations", map[string]any{}
	}
	emit = append(emit,
		map[string]any{"type": "assistant", "message": map[string]any{"content": []any{
			map[string]any{"type": "tool_use", "id": "1", "name": name, "input": input}}}},
		map[string]any{"type": "user", "tool_use_result": "SOURCE-NOT-TO-KEEP", "message": map[string]any{"content": []any{
			map[string]any{"type": "tool_result", "tool_use_id": "1", "content": "SOURCE-NOT-TO-KEEP"}}}},
		map[string]any{"type": "result", "subtype": "success", "result": fakeAnswer, "total_cost_usd": 0.01, "num_turns": 2})
	for _, line := range emit {
		if err := encoder.Encode(line); err != nil {
			return fmt.Errorf("fake agent: %w", err)
		}
	}
	return nil
}

// standIns makes folders in place of the clones, so that the fake runs need
// none: one small project at the pinned commit of each repository.
func standIns(work string, truths []truth) (string, error) {
	repos := filepath.Join(work, "stand-ins")
	for _, t := range truths {
		files := map[string]string{
			".git/HEAD":    t.Commit + "\n",
			"package.json": `{"dependencies":{"express":"5.0.0"}}`,
			"index.js":     "const express = require('express');\nconst app = express();\napp.get('/ping', (req, res) => res.send('ok'));\n",
		}
		for name, content := range files {
			path := filepath.Join(repos, t.Repository, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
				return "", fmt.Errorf("create a stand-in: %w", err)
			}
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				return "", fmt.Errorf("create a stand-in: %w", err)
			}
		}
	}
	return repos, nil
}
