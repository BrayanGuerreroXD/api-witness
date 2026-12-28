package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// The project files of the agents, in the project folder.
const (
	claudeFile   = ".mcp.json"
	opencodeFile = "opencode.json"
)

const serverName = "apiwitness"

// AgentConfig returns the configuration that connects an agent to the MCP
// server of a project, and with Write adds it to the project file of the
// agent. User-level configuration is never touched.
func (s *Service) AgentConfig(ctx context.Context, req app.AgentConfigRequest) (app.AgentConfigView, error) {
	var none app.AgentConfigView
	if err := ctx.Err(); err != nil {
		return none, wrap(err)
	}
	p, err := s.project(req.ProjectID)
	if err != nil {
		return none, err
	}
	command, err := s.serverPath()
	if err != nil {
		return none, err
	}
	args := []string{"mcp", "--project", p.id}
	view, err := agentConfig(p, req, command, args)
	if err != nil || view.Path == "" {
		return view, err
	}
	view.Stored = storedCommand(view.Path)
	// A bare name is looked up on PATH by the agent; only a full path can be gone.
	if filepath.IsAbs(view.Stored) {
		_, statErr := os.Stat(view.Stored)
		view.StoredMissing = errors.Is(statErr, fs.ErrNotExist)
	}
	return view, nil
}

// storedCommand returns the program a project file starts for this server, or
// "" when there is none or the file cannot be read.
func storedCommand(path string) string {
	document, err := readProjectFile(path)
	if err != nil {
		return ""
	}
	for _, section := range []string{"mcpServers", "mcp"} {
		servers, _ := document[section].(map[string]any)
		entry, _ := servers[serverName].(map[string]any)
		switch command := entry["command"].(type) {
		case string:
			return command
		case []any:
			if len(command) > 0 {
				first, _ := command[0].(string)
				return first
			}
		}
	}
	return ""
}

func agentConfig(p registered, req app.AgentConfigRequest, command string, args []string,
) (app.AgentConfigView, error) {
	var none app.AgentConfigView
	switch req.Agent {
	case "claude":
		entry := map[string]any{"type": "stdio", "command": command, "args": args}
		return projectConfig(p.cfg.Root, claudeFile, "mcpServers", entry, nil, req.Write)
	case "opencode":
		entry := map[string]any{"type": "local", "command": append([]string{command}, args...), "enabled": true}
		if _, err := os.Lstat(filepath.Join(p.cfg.Root, opencodeFile+"c")); err == nil && req.Write {
			return none, invalid("the project has an opencode.jsonc, which is not rewritten",
				"add the printed entry to it by hand")
		}
		extra := map[string]any{"$schema": "https://opencode.ai/config.json"}
		return projectConfig(p.cfg.Root, opencodeFile, "mcp", entry, extra, req.Write)
	case "codex":
		if req.Write {
			return none, invalid("the Codex configuration is only printed", "copy it into the Codex configuration")
		}
		return app.AgentConfigView{Content: codexConfig(command, args)}, nil
	}
	return none, invalid("unknown agent "+strconv.Quote(req.Agent), "choose claude, opencode or codex")
}

// codexConfig writes the TOML of the Codex format. Codex was not installed
// when this was written, so nothing has read it back.
func codexConfig(command string, args []string) string {
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = strconv.Quote(a)
	}
	return "# Unverified: not tried against an installed Codex.\n" +
		"[mcp_servers." + serverName + "]\ncommand = " + strconv.Quote(command) +
		"\nargs = [" + strings.Join(quoted, ", ") + "]\n"
}

// projectConfig sets one server in a JSON file of the project and keeps every
// other key.
func projectConfig(root, name, section string, entry, extra map[string]any, write bool) (app.AgentConfigView, error) {
	var none app.AgentConfigView
	path := filepath.Join(root, name)
	view := app.AgentConfigView{Path: path}
	document := map[string]any{section: map[string]any{serverName: entry}}
	for k, v := range extra {
		document[k] = v
	}
	content, err := encodeConfig(document)
	if err != nil {
		return none, wrap(err)
	}
	view.Content = content
	if !write {
		return view, nil
	}
	current, err := readProjectFile(path)
	if err != nil {
		return none, err
	}
	if current != nil {
		servers, ok := current[section].(map[string]any)
		if !ok && current[section] != nil {
			return none, invalid(name+" holds a "+section+" that is not an object", "correct the file by hand")
		}
		if servers == nil {
			servers = map[string]any{}
		}
		servers[serverName], current[section] = entry, servers
		document = current
	}
	data, err := encodeConfig(document)
	if err != nil {
		return none, wrap(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil { //nolint:gosec // a project file the user shares and versions
		return none, wrap(err)
	}
	view.Written = true
	return view, nil
}

// readProjectFile reads a JSON object, or nil when there is no file. A link
// is refused, because writing through it could leave the project.
func readProjectFile(path string) (map[string]any, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, wrap(err)
	}
	const hint = "correct the file, or add the printed entry by hand"
	if !info.Mode().IsRegular() {
		return nil, invalid(filepath.Base(path)+" is not a regular file", hint)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, wrap(err)
	}
	var out map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&out); err != nil || out == nil {
		return nil, invalid(fmt.Sprintf("%s is not a JSON object", filepath.Base(path)), hint)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, invalid(filepath.Base(path)+" holds more than one document", hint)
	}
	return out, nil
}

func encodeConfig(document map[string]any) (string, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(document); err != nil {
		return "", fmt.Errorf("encode the configuration: %w", err)
	}
	return out.String(), nil
}
