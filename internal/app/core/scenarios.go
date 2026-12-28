package core

import (
	"context"
	"errors"
	"os"
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

// ListScenarios lists the approved files and then the drafts.
func (s *Service) ListScenarios(ctx context.Context, req app.ListScenariosRequest) (app.Page[app.ScenarioSummary], error) {
	var none app.Page[app.ScenarioSummary]
	w, err := s.workspace(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	entries, err := w.store.Entries(ctx)
	if err != nil {
		return none, wrap(err)
	}
	if req.DraftsOnly {
		entries = slices.DeleteFunc(entries, func(e scenario.Entry) bool { return !e.Draft })
	}
	rows, err := s.rows(ctx, w.store, entries)
	if err != nil {
		return none, wrap(err)
	}
	hashes, err := w.db.approvedHashes(ctx)
	if err != nil {
		return none, wrap(err)
	}
	var all []app.ScenarioSummary
	for _, r := range rows {
		if r != nil {
			row := r.row
			row.Approved = approved(row, r.hash, hashes[row.ID])
			all = append(all, row)
		}
	}
	return paginate(all, req.PageRequest)
}

// GetScenario returns a file with its validation.
func (s *Service) GetScenario(ctx context.Context, req app.ScenarioRequest) (app.ScenarioView, error) {
	w, err := s.workspace(ctx, req.ProjectID)
	if err != nil {
		return app.ScenarioView{}, err
	}
	f, err := w.store.Read(ctx, req.ScenarioID, req.Draft)
	if err != nil {
		return app.ScenarioView{}, wrap(err)
	}
	return w.view(ctx, f)
}

// find reads a scenario by id, preferring the approved folder.
func (w workspace) find(ctx context.Context, id string) (scenario.File, error) {
	f, err := w.store.Read(ctx, id, false)
	if errors.Is(err, scenario.ErrNotFound) {
		f, err = w.store.Read(ctx, id, true)
	}
	return f, wrap(err)
}

func checkContent(c app.ScenarioContent) error {
	if (c.Scenario == nil) == (c.YAML == "") {
		return invalid("give the scenario either as a structure or as file text", "set exactly one of the two")
	}
	return nil
}

// ValidateScenario validates content, or a stored scenario.
func (s *Service) ValidateScenario(ctx context.Context, req app.ValidateScenarioRequest) (app.ValidationReport, error) {
	var none app.ValidationReport
	w, err := s.workspace(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	switch {
	case req.Scenario == nil && req.YAML == "":
		if req.ScenarioID == "" {
			return none, invalid("nothing to validate", "give a scenario or its id")
		}
		f, err := w.find(ctx, req.ScenarioID)
		if err != nil {
			return none, err
		}
		view, err := w.view(ctx, f)
		return view.Report, err
	case req.Scenario != nil && req.YAML != "":
		return none, checkContent(req.ScenarioContent)
	case req.YAML != "":
		doc, err := scenario.Decode("scenario", []byte(req.YAML))
		if err != nil {
			return unreadable(err), nil
		}
		return reportView(doc.Validate(w.facts)), nil
	}
	// A structure is checked as the file it would become.
	data, err := scenario.Encode(*req.Scenario)
	if err != nil {
		return none, wrap(err)
	}
	doc, err := scenario.Decode("scenario", data)
	if err != nil {
		return unreadable(err), nil
	}
	report := reportView(doc.Validate(w.facts))
	for i := range report.Issues {
		report.Issues[i].Line = 0 // there is no file the lines refer to
	}
	if f, err := w.find(ctx, req.Scenario.ID); err == nil {
		updated, err := scenario.Update(f.Data, *req.Scenario)
		report.CommentsLost = err != nil || !scenario.CommentsPreserved(f.Data, updated)
	}
	return report, nil
}

// SaveScenario writes a file, refusing one that changed since it was read.
func (s *Service) SaveScenario(ctx context.Context, req app.SaveScenarioRequest) (app.ScenarioView, error) {
	var none app.ScenarioView
	if err := checkContent(req.ScenarioContent); err != nil {
		return none, err
	}
	w, err := s.workspace(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	options := scenario.SaveOptions{ExpectedHash: req.ExpectedHash, AllowCommentLoss: req.AllowCommentLoss}
	id := ""
	if req.Scenario != nil {
		id = req.Scenario.ID
	} else {
		doc, err := scenario.Decode("scenario", []byte(req.YAML))
		if err != nil {
			return none, wrap(err)
		}
		id = doc.Scenario.ID
	}
	options.Draft = w.isDraft(ctx, id, req.ExpectedHash)
	var saved scenario.File
	if req.Scenario != nil {
		saved, err = w.store.Save(ctx, *req.Scenario, options)
	} else {
		saved, err = w.store.SaveText(ctx, []byte(req.YAML), options)
	}
	if err != nil {
		return none, wrap(err)
	}
	if err := s.notify(ctx, req.ProjectID, topicScenarios); err != nil {
		return none, err
	}
	return w.view(ctx, saved)
}

// isDraft reports whether the file opened with that hash is a draft, so that it
// is saved where it is.
func (w workspace) isDraft(ctx context.Context, id, hash string) bool {
	if hash == "" {
		return false
	}
	draft, err := w.store.Read(ctx, id, true)
	if err != nil {
		return false
	}
	approved, err := w.store.Read(ctx, id, false)
	return err != nil || (approved.Hash != hash && draft.Hash == hash)
}

// RejectDraft removes a draft.
func (s *Service) RejectDraft(ctx context.Context, req app.ScenarioRequest) error {
	w, err := s.workspace(ctx, req.ProjectID)
	if err != nil {
		return err
	}
	f, err := w.store.Read(ctx, req.ScenarioID, true)
	if err != nil {
		return wrap(err)
	}
	if err := os.Remove(f.Path); err != nil {
		return wrap(err)
	}
	return s.notify(ctx, req.ProjectID, topicScenarios)
}
