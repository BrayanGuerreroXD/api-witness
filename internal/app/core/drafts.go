package core

import (
	"context"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/app"
	"github.com/brayanguerrero/apiwitness/internal/scenario"
)

// draftText returns the file text of a draft, marked with its author. Comments
// of given text are kept.
func draftText(content app.ScenarioContent, author string) ([]byte, error) {
	if content.Scenario != nil {
		marked := *content.Scenario
		marked.CreatedBy = author
		return scenario.Encode(marked)
	}
	doc, err := scenario.Decode("scenario", []byte(content.YAML))
	if err != nil {
		return nil, err
	}
	if doc.Scenario.CreatedBy == author {
		return []byte(content.YAML), nil
	}
	marked := doc.Scenario
	marked.CreatedBy = author
	return scenario.Update([]byte(content.YAML), marked)
}

// SaveScenarioDraft stores a scenario submitted by an agent in the drafts
// folder (SC-16). It never replaces a file.
func (s *Service) SaveScenarioDraft(ctx context.Context, req app.SaveDraftRequest) (app.ScenarioView, error) {
	var none app.ScenarioView
	if err := checkContent(req.ScenarioContent); err != nil {
		return none, err
	}
	name := strings.TrimPrefix(req.CreatedBy, agentPrefix)
	if name == "" {
		return none, invalid("the author of the draft is missing", "name the agent in created_by")
	}
	w, err := s.workspace(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	data, err := draftText(req.ScenarioContent, agentPrefix+name)
	if err != nil {
		return none, wrap(err)
	}
	saved, err := w.store.SaveText(ctx, data, scenario.SaveOptions{Draft: true})
	if err != nil {
		return none, wrap(err)
	}
	if err := s.notify(ctx, req.ProjectID, topicScenarios); err != nil {
		return none, err
	}
	return w.view(ctx, saved)
}

// ApproveDraft moves a draft among the scenarios and stores the hash of its
// content (SC-17).
func (s *Service) ApproveDraft(ctx context.Context, req app.ScenarioRequest) (app.ScenarioView, error) {
	var none app.ScenarioView
	w, err := s.workspace(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	draft, err := w.store.Read(ctx, req.ScenarioID, true)
	if err != nil {
		// An edited agent scenario is approved again where it is (SC-18).
		return s.approveAgain(ctx, w, req, err)
	}
	approved, err := w.store.Approve(ctx, req.ScenarioID, draft.Hash)
	if err != nil {
		return none, wrap(err)
	}
	return s.recordApproval(ctx, w, req.ProjectID, approved)
}

func (s *Service) approveAgain(ctx context.Context, w workspace, req app.ScenarioRequest, cause error) (app.ScenarioView, error) {
	f, err := w.store.Read(ctx, req.ScenarioID, false)
	if err != nil || f.Problem != nil {
		return app.ScenarioView{}, wrap(cause)
	}
	summary, err := w.summary(ctx, f)
	if err != nil || summary.Approved {
		return app.ScenarioView{}, wrap(cause)
	}
	return s.recordApproval(ctx, w, req.ProjectID, f)
}

func (s *Service) recordApproval(ctx context.Context, w workspace, projectID string, f scenario.File) (app.ScenarioView, error) {
	if err := w.db.storeApproval(ctx, f.ID, f.Hash, s.opts.Now()); err != nil {
		return app.ScenarioView{}, wrap(err)
	}
	if err := s.notify(ctx, projectID, topicScenarios); err != nil {
		return app.ScenarioView{}, err
	}
	return w.view(ctx, f)
}
