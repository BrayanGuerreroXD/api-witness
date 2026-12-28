package agents

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// opencodeChecked is the version whose resolved configuration was checked.
const opencodeChecked = "1.14.25"

const opencodeAgent = "apiwitness"

// OpenCode drives OpenCode.
type OpenCode struct {
	// LookPath finds the program; nil means exec.LookPath.
	LookPath func(string) (string, error)
}

// Name returns "opencode".
func (OpenCode) Name() string { return "opencode" }

// Notice says what running OpenCode means.
func (OpenCode) Notice(Bill) string {
	return "ApiWitness starts your installed OpenCode with your credentials and without your global " +
		"configuration. Excerpts of the code of this project, with common secret formats masked (best " +
		"effort), and the facts about it are sent to the model provider OpenCode selects, under your " +
		"agreement with them. A run is billed by API use and may cost money. OpenCode keeps the session in its own database."
}

// Detect finds OpenCode. No version was tried with a model, so none counts as
// tested.
func (o OpenCode) Detect(ctx context.Context) Status {
	out := detect(ctx, "opencode", "", o.LookPath)
	if out.Installed && !out.MCPOnly {
		out.Message = "restrictions are checked before each launch; checked without a model on " + opencodeChecked
	}
	return out
}

// opencodeOverrides are variables that would bring back other configuration.
var opencodeOverrides = []string{
	"OPENCODE_CONFIG", "OPENCODE_CONFIG_DIR", "OPENCODE_PERMISSION", "OPENCODE_TEST_MANAGED_CONFIG_DIR",
}

func opencodeConfig(job Job) (string, error) {
	permission := map[string]string{"*": "deny", ServerName + "_*": "allow"}
	data, err := json.Marshal(map[string]any{
		"share": "disabled", "autoupdate": false, "permission": permission,
		"mcp": map[string]any{ServerName: map[string]any{"type": "local", "command": job.Server, "enabled": true}},
		"agent": map[string]any{opencodeAgent: map[string]any{
			"mode": "primary", "prompt": job.System, "permission": permission,
		}},
	})
	return string(data), err
}

// Command starts OpenCode with an empty global configuration folder and no
// project configuration, and then asks OpenCode what it resolved: any enabled
// built-in tool, other server or plugin stops the launch.
func (o OpenCode) Command(ctx context.Context, status Status, job Job) (Command, error) {
	config, err := opencodeConfig(job)
	if err != nil {
		return Command{}, fmt.Errorf("encode the configuration: %w", err)
	}
	folders := []string{filepath.Join(job.ControlDir, "config"), filepath.Join(job.ControlDir, "home")}
	for _, folder := range folders {
		if err := os.MkdirAll(folder, 0o700); err != nil {
			return Command{}, fmt.Errorf("prepare the configuration folder: %w", err)
		}
	}
	env := environment(opencodeOverrides,
		"XDG_CONFIG_HOME="+folders[0], "OPENCODE_TEST_HOME="+folders[1], "OPENCODE_CONFIG_CONTENT="+config,
		"OPENCODE_DISABLE_PROJECT_CONFIG=1", "OPENCODE_DISABLE_CLAUDE_CODE=1",
		"OPENCODE_DISABLE_EXTERNAL_SKILLS=1", "OPENCODE_DISABLE_AUTOUPDATE=1", "OPENCODE_DISABLE_LSP_DOWNLOAD=1")
	ask := func(args ...string) ([]byte, error) {
		timed, cancel := context.WithTimeout(ctx, 3*versionTimeout)
		defer cancel()
		cmd := exec.CommandContext(timed, status.Path, append([]string{"--pure", "debug"}, args...)...)
		cmd.Dir, cmd.Env = job.WorkDir, env
		return cmd.Output()
	}
	if err := verifyOpenCode(ask); err != nil {
		return Command{}, fmt.Errorf("OpenCode cannot be restricted, so it is not launched: %w", err)
	}
	args := []string{"--pure", "run", "--format", "json", "--agent", opencodeAgent}
	if job.Model != "" {
		args = append(args, "--model", job.Model)
	}
	return Command{Path: status.Path, Args: append(args, job.Prompt), Dir: job.WorkDir, Env: env}, nil
}

// verifyOpenCode reads the resolved configuration and agent of OpenCode.
func verifyOpenCode(ask func(args ...string) ([]byte, error)) error {
	var config struct {
		MCP    map[string]json.RawMessage `json:"mcp"`
		Plugin []json.RawMessage          `json:"plugin"`
	}
	var agent struct {
		Name  string          `json:"name"`
		Tools map[string]bool `json:"tools"`
	}
	read := func(into any, args ...string) error {
		out, err := ask(args...)
		if err == nil {
			// Anything before the document, such as a migration notice, is skipped.
			if start := bytes.IndexByte(out, '{'); start >= 0 {
				return json.NewDecoder(bytes.NewReader(out[start:])).Decode(into)
			}
			err = errors.New("no document")
		}
		return fmt.Errorf("debug %s: %w", strings.Join(args, " "), err)
	}
	if err := errors.Join(read(&config, "config"), read(&agent, "agent", opencodeAgent)); err != nil {
		return err
	}
	if _, ok := config.MCP[ServerName]; !ok || len(config.MCP) != 1 {
		return errors.New("the MCP servers are not only ApiWitness")
	}
	if len(config.Plugin) != 0 {
		return errors.New("plugins are configured")
	}
	if agent.Name != opencodeAgent || len(agent.Tools) == 0 {
		return errors.New("the agent was not resolved")
	}
	for tool, enabled := range agent.Tools {
		if enabled {
			return errors.New("the tool " + bounded(tool) + " is enabled")
		}
	}
	return nil
}

type opencodeLine struct {
	Type string `json:"type"`
	Part struct {
		Tool string   `json:"tool"`
		Text string   `json:"text"`
		Cost *float64 `json:"cost"`
	} `json:"part"`
	Error json.RawMessage `json:"error"`
}

// Observe stops the agent when it calls a tool of anything but ApiWitness.
func (OpenCode) Observe(line []byte) Event {
	var in opencodeLine
	if json.Unmarshal(line, &in) != nil || in.Type != "tool_use" {
		return Event{}
	}
	name, ok := strings.CutPrefix(in.Part.Tool, ServerName+"_")
	if !ok {
		return Event{Violation: "the model called the tool " + bounded(in.Part.Tool)}
	}
	return Event{Tool: name}
}

// ParseResult adds up the costs the steps report.
func (OpenCode) ParseResult(output []byte) Report {
	var out Report
	total, reported := 0.0, false
	for line := range bytes.Lines(output) {
		var in opencodeLine
		if json.Unmarshal(line, &in) != nil {
			continue
		}
		switch {
		case in.Type == "text" && strings.TrimSpace(in.Part.Text) != "":
			out.Words = in.Part.Text
		case in.Type == "step_finish" && in.Part.Cost != nil:
			total, reported = total+*in.Part.Cost, true
		case in.Type == "error":
			out.Problem = bounded(string(in.Error))
		}
	}
	if reported {
		out.Usage = fmt.Sprintf("%.4f USD, as OpenCode reports", total)
	}
	return out
}
