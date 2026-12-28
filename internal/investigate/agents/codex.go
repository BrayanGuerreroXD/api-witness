package agents

import (
	"context"
	"errors"
)

// Codex is offered through MCP only: no version of it has been checked.
type Codex struct{}

const codexReason = "not checked against the restrictions, so it is not launched; in the app use " +
	"Settings, Connect an agent to this project, or run apiwitness mcp install codex"

// Name returns "codex".
func (Codex) Name() string { return "codex" }

// Notice says why there is nothing to accept.
func (Codex) Notice(Bill) string { return "ApiWitness does not launch Codex: " + codexReason + "." }

// Detect says whether Codex is installed.
func (Codex) Detect(context.Context) Status {
	_, err := find("codex")
	return Status{Installed: err == nil, MCPOnly: true, Message: codexReason}
}

// Command always fails.
func (Codex) Command(context.Context, Status, Job) (Command, error) {
	return Command{}, errors.New(codexReason)
}

// Observe reads nothing.
func (Codex) Observe([]byte) Event { return Event{} }

// ParseResult reads nothing.
func (Codex) ParseResult([]byte) Report { return Report{} }
