package core

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/investigate"
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/store"
)

// traceSession names the attempts of this process: a service lives as long as
// the session of the agent that uses it.
const traceSession = "process"

// unreported stands for an agent or a model that was not named.
const unreported = "unreported"

// traceDocument is what is stored of an accepted trace: who sent it, and it.
type traceDocument struct {
	Agent string          `json:"agent"`
	Model string          `json:"model"`
	Trace json.RawMessage `json:"trace"`
}

// gapByID returns a gap of the project.
func (db *projectDB) gapByID(ctx context.Context, id string) (knowledge.Gap, error) {
	gaps, _, err := db.Gaps(ctx, store.GapFilter{})
	if err != nil {
		return knowledge.Gap{}, wrap(err)
	}
	i := slices.IndexFunc(gaps, func(g knowledge.Gap) bool { return g.ID == id })
	if i < 0 {
		return knowledge.Gap{}, notFound("the project has no gap "+id, "list the gaps to see their ids")
	}
	return gaps[i], nil
}

// SubmitTrace checks a trace against its gap and the sources, and stores what
// passes (IN-1 to IN-10). A rejected trace may be corrected twice.
func (s *Service) SubmitTrace(ctx context.Context, req app.SubmitTraceRequest) (app.TraceResult, error) {
	var none app.TraceResult
	var named struct {
		GapID string `json:"gap_id"`
	}
	if len(req.Trace) > investigate.MaxTraceBytes {
		return none, invalid("the trace is too large", "cite only the lines of each step")
	}
	if err := json.Unmarshal(req.Trace, &named); err != nil || named.GapID == "" {
		return none, invalid("the trace names no gap", "set gap_id to the id of a gap of list_gaps")
	}
	p, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	if err := s.refresh(ctx, p, db); err != nil {
		return none, err
	}
	gap, err := db.gapByID(ctx, named.GapID)
	if err != nil {
		return none, err
	}
	result, left, err := s.check(ctx, p, gap, req.Trace)
	if err != nil {
		return none, err
	}
	if !result.Accepted {
		out := app.TraceResult{AttemptsLeft: left}
		for _, f := range result.Failures {
			out.Failures = append(out.Failures, app.CheckFailure{Check: f.Check, Step: f.Step, Message: f.Message})
		}
		return out, nil
	}
	return s.storeTrace(ctx, db, gap, result, req, left)
}

// check runs the checker over the sources as they are now.
func (s *Service) check(ctx context.Context, p registered, gap knowledge.Gap, trace []byte) (investigate.Result, int, error) {
	s.indexMu.Lock()
	defer s.indexMu.Unlock()
	index, err := s.index(ctx, p, s.readerOptions(p))
	if err != nil {
		return investigate.Result{}, 0, err
	}
	result, left, err := s.attempts.Submit(p.id+"/"+traceSession, trace, gap, index)
	if errors.Is(err, investigate.ErrNoAttempts) {
		return result, 0, failure(app.CodeBlockedByPolicy, err.Error(), "leave the gap open and tell the user")
	}
	return result, left, wrap(err)
}

func (s *Service) storeTrace(ctx context.Context, db *projectDB, gap knowledge.Gap, result investigate.Result,
	req app.SubmitTraceRequest, left int,
) (app.TraceResult, error) {
	var none app.TraceResult
	agent, model := reported(req.Agent), reported(req.Model)
	id := "trace-" + strings.ToLower(rand.Text())
	fact, err := investigate.Attribute(result, id, agent, model)
	if err != nil {
		return none, wrap(err)
	}
	// What is kept is masked: the checker has seen the real lines, and a quote
	// of a line with a secret must not be stored or shown (AC-SE-3).
	for _, e := range fact.Evidence {
		if e.Trace != nil {
			for i, assumption := range e.Trace.Assumptions {
				e.Trace.Assumptions[i] = s.opts.Mask(assumption)
			}
		}
	}
	kept, err := maskDocument(req.Trace, s.opts.Mask)
	if err != nil {
		return none, wrap(err)
	}
	document, err := json.Marshal(traceDocument{Agent: agent, Model: model, Trace: kept})
	if err != nil {
		return none, wrap(err)
	}
	stored := store.Trace{ID: id, GapID: gap.ID, CreatedAt: s.opts.Now(), Document: document}
	if err := db.SaveTrace(ctx, stored, fact); err != nil {
		return none, wrap(err)
	}
	ids, _, err := db.traceFacts(ctx, id)
	if err != nil {
		return none, err
	}
	return app.TraceResult{Accepted: true, TraceID: id, FactIDs: ids, AttemptsLeft: left}, nil
}

func reported(text string) string {
	if text = strings.TrimSpace(text); text == "" {
		return unreported
	}
	return text
}

// traceFacts returns the ids of the facts a trace supports, and whether any of
// them still matches the source.
func (db *projectDB) traceFacts(ctx context.Context, traceID string) (ids []string, current bool, err error) {
	facts, _, err := db.Facts(ctx, store.FactFilter{})
	if err != nil {
		return nil, false, wrap(err)
	}
	for _, f := range facts {
		if slices.ContainsFunc(f.Evidence, func(e knowledge.Evidence) bool {
			return e.Trace != nil && e.Trace.ID == traceID
		}) {
			ids = append(ids, f.ID)
			current = current || !f.Stale
		}
	}
	return ids, current, nil
}

// GetTrace returns an accepted trace as it was submitted.
func (s *Service) GetTrace(ctx context.Context, req app.TraceRequest) (app.TraceView, error) {
	var none app.TraceView
	_, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	stored, err := db.Trace(ctx, req.TraceID)
	if err != nil {
		return none, wrap(err)
	}
	var document traceDocument
	if err := json.Unmarshal(stored.Document, &document); err != nil {
		return none, wrap(err)
	}
	return app.TraceView{
		ID: stored.ID, Agent: document.Agent, Model: document.Model,
		CreatedAt: stored.CreatedAt, Trace: document.Trace,
	}, nil
}
