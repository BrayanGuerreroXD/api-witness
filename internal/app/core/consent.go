package core

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/investigate/agents"
)

// consentKey is the meta key of the consent for one agent.
func consentKey(agent string) string { return "consent:" + agent }

// consentNotice is added to what every agent says of itself.
const consentNotice = " The agent gets only the ApiWitness read tools and submit_trace: no shell, no " +
	"file access and no other server. Do you accept this for this project?"

// adapter returns the adapter of an agent.
func (s *Service) adapter(name string) (agents.Adapter, error) {
	adapters := s.opts.Agents
	i := slices.IndexFunc(adapters, func(a agents.Adapter) bool { return a.Name() == name })
	if i >= 0 {
		return adapters[i], nil
	}
	names := make([]string, len(adapters))
	for j, a := range adapters {
		names[j] = a.Name()
	}
	return nil, invalid("unknown agent "+strconv.Quote(name), "choose "+strings.Join(names, ", "))
}

// ListAgents says which agents can be launched.
func (s *Service) ListAgents(ctx context.Context) ([]app.AgentStatus, error) {
	var out []app.AgentStatus
	for _, a := range s.opts.Agents {
		if err := ctx.Err(); err != nil {
			return nil, wrap(err)
		}
		status := a.Detect(ctx)
		view := app.AgentStatus{
			Name: a.Name(), Installed: status.Installed, Version: status.Version,
			Tested: status.Tested, MCPOnly: status.MCPOnly, Message: status.Message,
		}
		if status.Installed && !status.MCPOnly {
			paid, err := s.billing(ctx, a, status)
			if err != nil {
				return nil, err
			}
			if view.Blocked = paid.blocked(); view.Blocked == "" {
				view.Billing = paid.label()
			}
		}
		out = append(out, view)
	}
	return out, nil
}

// GetConsent says what the user accepts before an agent runs on a project,
// and why nothing may run when the billing setting forbids it.
func (s *Service) GetConsent(ctx context.Context, req app.ConsentRequest) (app.ConsentView, error) {
	view, _, err := s.consentFor(ctx, req)
	return view, err
}

// consentFor also returns the terms that an acceptance records.
func (s *Service) consentFor(ctx context.Context, req app.ConsentRequest) (app.ConsentView, string, error) {
	var none app.ConsentView
	a, err := s.adapter(req.Agent)
	if err != nil {
		return none, "", err
	}
	_, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return none, "", err
	}
	var paid billing
	view := app.ConsentView{Agent: a.Name()}
	// An agent that cannot be launched has no billing to tell.
	if status := a.Detect(ctx); status.Installed && !status.MCPOnly {
		if paid, err = s.billing(ctx, a, status); err != nil {
			return none, "", err
		}
		if view.Blocked = paid.blocked(); view.Blocked == "" {
			view.Billing = paid.label()
		}
	}
	view.Notice = a.Notice(paid.bill) + consentNotice
	accepted, err := meta(ctx, db.DB, consentKey(a.Name()))
	if err != nil {
		return none, "", wrap(err)
	}
	view.Accepted = view.Billing != "" && strings.HasPrefix(accepted, paid.terms())
	return view, paid.terms(), nil
}

// AcceptConsent records that the user accepted the notice (IN-16), for the
// billing it showed. Only a surface where a person answers calls it.
func (s *Service) AcceptConsent(ctx context.Context, req app.ConsentRequest) (app.ConsentView, error) {
	view, terms, err := s.consentFor(ctx, req)
	if err != nil {
		return view, err
	}
	if view.Blocked != "" {
		return view, refusedByBilling(view.Agent, view.Blocked)
	}
	if view.Billing == "" {
		return view, failure(app.CodeAgentUnavailable, view.Agent+" cannot be launched",
			"apiwitness agents shows what can be launched")
	}
	_, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return view, err
	}
	at := terms + s.opts.Now().UTC().Format(time.RFC3339)
	if err := setMeta(ctx, db.DB, consentKey(view.Agent), at, topicSettings); err != nil {
		return view, wrap(err)
	}
	view.Accepted = true
	return view, nil
}
