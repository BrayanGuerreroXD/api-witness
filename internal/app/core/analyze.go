package core

import (
	"context"
	"errors"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/project"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/store"
	"github.com/BrayanGuerreroXD/api-witness/internal/version"
)

// analysisKey is the meta key that says what the stored results were made of.
const analysisKey = "analysis"

// Analyze analyses a folder and registers it as a project. An unchanged project
// is not parsed again. A cancelled or failed analysis keeps the previous
// results.
func (s *Service) Analyze(ctx context.Context, req app.AnalyzeRequest, progress app.ProgressFunc) (app.ProjectView, error) {
	var none app.ProjectView
	if err := ctx.Err(); err != nil {
		return none, wrap(err)
	}
	if req.Path == "" {
		return none, invalid("no folder given", "give the folder of the project")
	}
	root, err := project.NewRoot(req.Path)
	if err != nil {
		return none, failure(app.CodeInvalidInput, err.Error(), "give an existing folder")
	}
	id, created, err := s.register(root)
	if err != nil {
		return none, err
	}
	err = s.analyze(ctx, id, root, progress)
	if err != nil {
		if created {
			err = errors.Join(err, s.forget(id))
		}
		return none, wrap(err)
	}
	return s.GetProject(ctx, app.ProjectRequest{ProjectID: id})
}

func (s *Service) analyze(ctx context.Context, id string, root *project.Root, progress app.ProgressFunc) error {
	report := func(p app.Progress) {
		if progress != nil {
			progress(p)
		}
	}
	p, db, err := s.open(ctx, id)
	if err != nil {
		return err
	}
	s.indexMu.Lock()
	defer s.indexMu.Unlock()

	options := s.readerOptions(p)
	report(app.Progress{Stage: "checking", Message: "looking for changes"})
	digest, err := reader.Digest(ctx, root, options)
	if err != nil {
		return err
	}
	stored, err := meta(ctx, db.DB, analysisKey)
	if err != nil {
		return err
	}
	unchanged, err := inputsUnchanged(ctx, db.DB, root)
	if err != nil {
		return err
	}
	if stored == s.analysisState(digest) && unchanged {
		report(app.Progress{Stage: "unchanged", Message: "nothing changed since the last analysis"})
		return nil
	}

	index, err := reader.Build(ctx, root, options, s.cache(id), func(r reader.Progress) {
		report(app.Progress{Stage: "reading", Message: r.Path, Done: r.Done, Total: r.Total})
	})
	if err != nil {
		return err
	}
	report(app.Progress{Stage: "analyzing"})
	extraction, err := s.opts.Registry.Analyze(ctx, index)
	if err != nil {
		return err
	}
	notes, inputs, err := s.declareFromContracts(ctx, root, &extraction)
	if err != nil {
		return err
	}
	analysis := store.Analysis{Extraction: extraction}
	for _, path := range index.Files() {
		file, _ := index.File(path)
		content, _ := index.TextFile(path)
		analysis.Files = append(analysis.Files, store.File{
			Path: path, Hash: file.Hash, Language: string(file.Language), Size: int64(len(content)),
		})
	}
	report(app.Progress{Stage: "saving"})
	if err := db.SaveExtraction(ctx, analysis, lookup{index}); err != nil {
		return err
	}
	stored, err = encodeNotes(notes)
	if err != nil {
		return err
	}
	if err := setMeta(ctx, db.DB, notesKey, stored, "knowledge"); err != nil {
		return err
	}
	if err := saveInputs(ctx, db.DB, inputs); err != nil {
		return err
	}
	return setMeta(ctx, db.DB, analysisKey, s.analysisState(index.Digest()), "")
}

// analysisState identifies the sources, the build and the packs behind a set of
// results, so that an upgrade analyses again.
func (s *Service) analysisState(digest string) string {
	state := []string{version.Version, version.Commit}
	for _, p := range s.opts.Registry.All() {
		state = append(state, p.Name())
	}
	return strings.Join(append(state, digest), " ")
}

// readerOptions says what the analysis of a project reads: only the languages
// the packs understand are parsed.
func (s *Service) readerOptions(p registered) reader.Options {
	return reader.Options{Exclude: p.cfg.Exclude, Languages: s.opts.Registry.Languages()}
}
