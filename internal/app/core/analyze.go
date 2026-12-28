package core

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/app"
	"github.com/brayanguerrero/apiwitness/internal/project"
	"github.com/brayanguerrero/apiwitness/internal/reader"
	"github.com/brayanguerrero/apiwitness/internal/store"
	"github.com/brayanguerrero/apiwitness/internal/version"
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

	options := reader.Options{Exclude: p.cfg.Exclude}
	report(app.Progress{Stage: "checking", Message: "looking for changes"})
	digest, err := sourceDigest(ctx, root, options)
	if err != nil {
		return err
	}
	stored, err := meta(ctx, db.DB, analysisKey)
	if err != nil {
		return err
	}
	if stored == s.analysisState(digest) {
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

// sourceDigest computes reader.Index.Digest without parsing anything.
func sourceDigest(ctx context.Context, root *project.Root, options reader.Options) (string, error) {
	paths, _, err := reader.Discover(ctx, root, options)
	if err != nil {
		return "", err
	}
	all := sha256.New()
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		hash, err := fileHash(root, path)
		if err != nil {
			continue // reader.Build skips what cannot be read
		}
		fmt.Fprintf(all, "%s\x00%s\n", path, hash)
	}
	return "sha256:" + hex.EncodeToString(all.Sum(nil)), nil
}

func fileHash(root *project.Root, path string) (hash string, err error) {
	file, err := root.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	sum := sha256.New()
	if _, err := io.Copy(sum, io.LimitReader(file, reader.MaxFileSize+1)); err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	if info, err := file.Stat(); err != nil || info.Size() > reader.MaxFileSize {
		return "", fmt.Errorf("read %s: too large", path)
	}
	return "sha256:" + hex.EncodeToString(sum.Sum(nil)), nil
}
