package core

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/app"
	"github.com/brayanguerrero/apiwitness/internal/config"
	"github.com/brayanguerrero/apiwitness/internal/investigate/agents"
	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// violation is why an agent was stopped before it ended.
type violation string

func (v violation) Error() string { return string(v) }

func unavailable(name, message string) error {
	return failure(app.CodeAgentUnavailable, name+" cannot be launched: "+message,
		"apiwitness agents shows what can be launched; apiwitness mcp install connects an agent you start")
}

// launch runs one agent on one gap and returns what it submitted.
func (s *Service) launch(ctx context.Context, p registered, gap knowledge.Gap, adapter agents.Adapter, model string,
	view app.InvestigationView, report func(stage, message string),
) (app.InvestigationView, error) {
	var none app.InvestigationView
	status := adapter.Detect(ctx)
	if !status.Installed || status.MCPOnly {
		return none, unavailable(adapter.Name(), status.Message)
	}
	server, err := s.serverPath()
	if err != nil {
		return none, err
	}
	cfg, err := s.config()
	if err != nil {
		return none, err
	}
	work, control, remove, err := s.folders(p)
	if err != nil {
		return none, err
	}
	defer remove()
	release, err := agents.Lock(filepath.Join(s.opts.Paths.DataDir, investigationLock))
	if errors.Is(err, agents.ErrBusy) {
		return none, failure(app.CodeBusy, err.Error(), "wait for it to end")
	}
	if err != nil {
		return none, wrap(err)
	}
	defer release()

	session, err := json.Marshal(app.InvestigationSession{GapID: gap.ID, Agent: adapter.Name()})
	if err == nil {
		err = os.WriteFile(filepath.Join(control, app.SessionFile), session, 0o600)
	}
	if err != nil {
		return none, wrap(err)
	}
	view.ID = "investigation-" + strings.ToLower(rand.Text())
	timed, cancel := context.WithTimeout(ctx, cfg.Agents.Timeout)
	defer cancel()
	report("preparing", "restricting "+adapter.Name()+" "+status.Version)
	command, err := adapter.Command(timed, status, agents.Job{
		Server:  []string{server, "mcp", "--project", p.id, "--investigation", control},
		WorkDir: work, ControlDir: control, System: agentSystem, Prompt: gapPrompt(gap), Model: model,
		AllowAPI: cfg.Agents.Billing == config.BillingAny,
	})
	if err != nil {
		return none, failure(app.CodeAgentUnavailable, err.Error(), "connect it yourself with apiwitness mcp install")
	}
	report("running", adapter.Name()+" reads the code; this can take "+cfg.Agents.Timeout.String())
	output, runErr := agents.Run(timed, command, func(line []byte) error {
		event := adapter.Observe(line)
		if event.Violation != "" {
			return violation(event.Violation)
		}
		if event.Model != "" {
			if err := os.WriteFile(filepath.Join(control, app.ModelFile), []byte(event.Model), 0o600); err != nil {
				return err
			}
		}
		if event.Tool != "" {
			report("tool", event.Tool)
		}
		return nil
	})
	said := adapter.ParseResult(output.Stdout)
	view.Usage = said.Usage

	var broken violation
	if errors.As(runErr, &broken) {
		return none, failure(app.CodeBlockedByPolicy, adapter.Name()+" was stopped: "+broken.Error(),
			"connect it yourself with apiwitness mcp install")
	}
	verdict, submitted, err := readVerdicts(filepath.Join(control, app.ResultsFile))
	if err != nil {
		return none, err
	}
	view.Result = verdict
	switch {
	case verdict.Accepted:
		return view, nil // stored, whatever happened afterwards
	case errors.Is(runErr, context.DeadlineExceeded):
		return none, failure(app.CodeCancelled, adapter.Name()+" did not finish within "+cfg.Agents.Timeout.String(),
			"raise it with apiwitness config set agent-timeout, or try again")
	case errors.Is(runErr, context.Canceled):
		return none, failure(app.CodeCancelled, "the investigation was cancelled", "run it again")
	case submitted:
		return view, nil
	}
	reason := said.Problem
	if reason == "" && runErr != nil {
		reason = runErr.Error() + " " + strings.TrimSpace(output.Stderr)
	}
	if reason != "" {
		return none, failure(app.CodeAgentUnavailable, adapter.Name()+" failed: "+reason,
			"check that "+adapter.Name()+" works and is signed in")
	}
	view.Result.Failures = []app.CheckFailure{{Check: "none", Message: "the agent submitted no trace"}}
	return view, nil
}

// readVerdicts returns the accepted verdict the server recorded, or the last
// one, and whether there was any.
func readVerdicts(path string) (app.TraceResult, bool, error) {
	var out app.TraceResult
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return out, false, nil
	}
	if err != nil {
		return out, false, wrap(err)
	}
	found := false
	for line := range bytes.Lines(data) {
		var next app.TraceResult
		if err := json.Unmarshal(line, &next); err != nil {
			return out, found, wrap(err)
		}
		if found = true; !out.Accepted {
			out = next
		}
	}
	return out, found, nil
}
