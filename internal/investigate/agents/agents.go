// Package agents launches coding agents for investigations. An adapter builds a
// command that gives the agent the ApiWitness MCP server and nothing else; an
// agent that cannot be held to that is not launched (IN-12).
package agents

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// ServerName is the name of the only MCP server an agent is given.
const ServerName = "apiwitness"

// Tools are the tools of that server during an investigation: the reads of the
// project and submit_trace.
func Tools() []string {
	return []string{
		"get_project", "list_operations", "get_operation", "list_gaps",
		"search_symbols", "get_source", "submit_trace",
	}
}

// Status says whether an agent can be launched.
type Status struct {
	Installed bool
	Path      string
	Version   string
	Tested    bool // this version was tried by the authors
	MCPOnly   bool // ApiWitness will not launch it
	Message   string
}

// Job is one investigation as an adapter sees it.
type Job struct {
	Server     []string // the MCP server: program and arguments
	WorkDir    string   // empty; the agent starts here (IN-13)
	ControlDir string   // for the configuration files of the adapter
	System     string   // instructions of the agent
	Prompt     string
	Model      string // empty uses the default of the agent
	AllowAPI   bool   // the user accepts billing by API use
}

// Command is how to start an agent: an argument list, never a shell string.
type Command struct {
	Path  string
	Args  []string
	Dir   string
	Env   []string
	Stdin string
}

// Event is what one line of the output of an agent says.
type Event struct {
	Model     string
	Tool      string // a tool the agent called
	Violation string // why the agent must be stopped
}

// Report is what an agent said about its own session.
type Report struct {
	Usage   string // only as the agent reports it (IN-20)
	Problem string // why it failed, if it says
	// Words is the last text of the agent, as it wrote it: untrusted.
	Words string
}

// Adapter drives one agent (IN-11).
type Adapter interface {
	Name() string
	// Notice says which program runs, what leaves the machine and who pays
	// (IN-16).
	Notice(bill Bill) string
	Detect(ctx context.Context) Status
	// Billing says who pays for a run. allowAPI says whether the run gets the
	// keys of the environment.
	Billing(ctx context.Context, status Status, allowAPI bool) Bill
	// Command prepares a launch. It fails when the restrictions of IN-12
	// cannot be met.
	Command(ctx context.Context, status Status, job Job) (Command, error)
	Observe(line []byte) Event
	ParseResult(output []byte) Report
}

// Default returns the adapters of the product.
func Default() []Adapter { return []Adapter{Claude{}, OpenCode{}, Codex{}} }

// versionTimeout bounds the questions asked of an installed agent.
const versionTimeout = 30 * time.Second

// detect finds a program and its version. A script shim is refused: it would
// start the agent through a shell, which reads the arguments again (IN-14).
func detect(ctx context.Context, name, tested string, lookPath func(string) (string, error)) Status {
	if lookPath == nil {
		lookPath = exec.LookPath
	}
	path, err := lookPath(name)
	if err != nil {
		return Status{Message: "install " + name + " and sign in, then try again"}
	}
	out := Status{Installed: true, Path: path}
	switch ext := strings.ToLower(filepath.Ext(path)); ext {
	case ".cmd", ".bat", ".ps1":
		out.MCPOnly = true
		out.Message = "installed as a " + ext + " script, which would start it through a shell; " +
			"use apiwitness mcp install"
		return out
	}
	timed, cancel := context.WithTimeout(ctx, versionTimeout)
	defer cancel()
	text, err := exec.CommandContext(timed, path, "--version").Output()
	if err != nil {
		out.MCPOnly, out.Message = true, "its version cannot be read; use apiwitness mcp install"
		return out
	}
	if fields := strings.Fields(string(text)); len(fields) > 0 {
		out.Version = fields[0]
	}
	out.Tested = out.Version == tested
	return out
}

// environment is the environment of this process without some variables,
// with others set.
func environment(drop []string, set ...string) []string {
	for _, v := range set {
		name, _, _ := strings.Cut(v, "=")
		drop = append(drop, name)
	}
	out := slices.DeleteFunc(os.Environ(), func(v string) bool {
		name, _, _ := strings.Cut(v, "=")
		return slices.ContainsFunc(drop, func(d string) bool { return strings.EqualFold(d, name) })
	})
	return append(out, set...)
}

// bounded keeps a text of an agent short.
func bounded(text string) string {
	if r := []rune(strings.TrimSpace(text)); len(r) > 500 {
		return string(r[:500]) + "..."
	}
	return strings.TrimSpace(text)
}
