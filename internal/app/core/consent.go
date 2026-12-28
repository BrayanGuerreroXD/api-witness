package core

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/brayanguerrero/apiwitness/internal/app"
	"github.com/brayanguerrero/apiwitness/internal/investigate/agents"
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
		out = append(out, app.AgentStatus{
			Name: a.Name(), Installed: status.Installed, Version: status.Version,
			Tested: status.Tested, MCPOnly: status.MCPOnly, Message: status.Message,
		})
	}
	return out, nil
}

// GetConsent says what the user accepts before an agent runs on a project.
func (s *Service) GetConsent(ctx context.Context, req app.ConsentRequest) (app.ConsentView, error) {
	var none app.ConsentView
	a, err := s.adapter(req.Agent)
	if err != nil {
		return none, err
	}
	_, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	at, err := meta(ctx, db.DB, consentKey(a.Name()))
	if err != nil {
		return none, wrap(err)
	}
	return app.ConsentView{Agent: a.Name(), Accepted: at != "", Notice: a.Notice(agents.Bill{}) + consentNotice}, nil
}

// AcceptConsent records that the user accepted the notice (IN-16). Only a
// surface where a person answers calls it.
func (s *Service) AcceptConsent(ctx context.Context, req app.ConsentRequest) (app.ConsentView, error) {
	view, err := s.GetConsent(ctx, req)
	if err != nil {
		return view, err
	}
	_, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return view, err
	}
	at := s.opts.Now().UTC().Format(time.RFC3339)
	if err := setMeta(ctx, db.DB, consentKey(view.Agent), at, topicSettings); err != nil {
		return view, wrap(err)
	}
	view.Accepted = true
	return view, nil
}
