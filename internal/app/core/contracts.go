package core

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"path/filepath"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/contract"
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/project"
)

// contractKey is the meta key of the imported contract; it holds its path.
const contractKey = "contract"

// ImportContract checks a contract and keeps it with the project. A file that
// cannot be read changes nothing. No fact is touched.
func (s *Service) ImportContract(ctx context.Context, req app.ContractRequest) (app.ContractInfo, error) {
	var none app.ContractInfo
	p, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	if req.Path == "" {
		return none, invalid("no contract given", "give an OpenAPI file")
	}
	c, path, err := s.loadContract(ctx, p, req.Path)
	if err != nil {
		return none, err
	}
	if err := setMeta(ctx, db.DB, contractKey, path, "knowledge"); err != nil {
		return none, wrap(err)
	}
	return s.contractInfo(path, c), nil
}

// RemoveContract forgets the imported contract. Nothing else was stored.
func (s *Service) RemoveContract(ctx context.Context, req app.ProjectRequest) error {
	_, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return err
	}
	return wrap(setMeta(ctx, db.DB, contractKey, "", "knowledge"))
}

// CompareContract compares the given file, or else the imported contract, with
// what the code says now.
func (s *Service) CompareContract(ctx context.Context, req app.ContractRequest) (app.ContractReport, error) {
	var none app.ContractReport
	p, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	imported, err := meta(ctx, db.DB, contractKey)
	if err != nil {
		return none, wrap(err)
	}
	given := req.Path
	if given == "" {
		given = imported
	}
	if given == "" {
		return none, notFound("no contract was imported", "give an OpenAPI file to compare")
	}
	c, path, err := s.loadContract(ctx, p, given)
	if err != nil {
		return none, err
	}
	if err := s.refresh(ctx, p, db); err != nil {
		return none, err
	}
	facts, gaps, err := db.everything(ctx)
	if err != nil {
		return none, err
	}
	for _, prefix := range []string{req.BasePath, req.StripBasePath} {
		if strings.ContainsAny(prefix, ":{}?# ") {
			return none, invalid("a base path is a plain path such as /api/v1, not "+s.opts.Mask(prefix),
				"some shells rewrite a leading slash; write the path without it")
		}
	}
	report := contract.Compare(facts, contract.Rebase(c.Facts, req.StripBasePath, req.BasePath), gaps)
	out := app.ContractReport{
		ContractInfo: s.contractInfo(path, c), Imported: path == imported, Matched: report.MatchedFacts(),
		Compared: app.OperationCounts(report.Operations), Hint: (*app.BasePathHint)(report.Hint),
		BasePath: req.BasePath, StripBasePath: req.StripBasePath,
		OnlyInCode: s.entries(report.OnlyInCode), OnlyInContract: s.entries(report.OnlyInContract),
		Different: []app.ContractDifference{}, Gaps: report.Gaps,
	}
	for _, d := range report.Different {
		out.Different = append(out.Different, app.ContractDifference{
			Code: app.NewFactView(d.Code), Contract: app.NewFactView(s.maskFact(d.Contract)),
			Fields: append([]string{}, d.Fields...), Gaps: d.Gaps,
		})
	}
	return out, nil
}

// loadContract reads a file, confined to the project when it lies inside it
// and to its own folder otherwise. It returns the path to keep: relative with
// slashes inside the project, absolute outside.
func (s *Service) loadContract(ctx context.Context, p registered, given string) (*contract.Contract, string, error) {
	root, err := project.NewRoot(p.cfg.Root)
	if err != nil {
		return nil, "", wrap(err)
	}
	rel, inside := filepath.ToSlash(given), true
	if filepath.IsAbs(given) {
		rel, inside = within(root.Dir(), given)
	}
	var c *contract.Contract
	if inside {
		c, err = contract.LoadProject(ctx, root, rel)
	} else {
		rel = filepath.Clean(given)
		c, err = contract.LoadFile(ctx, rel)
	}
	if err != nil {
		return nil, "", s.contractError(err)
	}
	return c, rel, nil
}

// within returns the path of an absolute file relative to the folder dir.
func within(dir, file string) (string, bool) {
	if resolved, err := filepath.EvalSymlinks(file); err == nil {
		file = resolved
	}
	rel, err := filepath.Rel(dir, file)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// contractError gives a failure its code. The message may quote the file, so
// it is masked.
func (s *Service) contractError(err error) error {
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded),
		errors.Is(err, project.ErrInvalidPath), errors.Is(err, project.ErrOutsideRoot):
		return wrap(err)
	case errors.Is(err, fs.ErrNotExist):
		return notFound("there is no such contract file: "+s.opts.Mask(err.Error()),
			"give another file, or remove the imported contract")
	}
	return invalid(s.opts.Mask(err.Error()), "give an OpenAPI 3.0 or 3.1 file in JSON or YAML")
}

func (s *Service) contractInfo(path string, c *contract.Contract) app.ContractInfo {
	out := app.ContractInfo{Path: path, Version: c.Version}
	for _, f := range c.Facts {
		if f.Kind == knowledge.KindOperation {
			out.Operations++
		}
	}
	for _, n := range c.Notes {
		out.Notes = append(out.Notes, app.ContractNote{File: n.File, Pointer: n.Pointer, Message: s.opts.Mask(n.Message)})
	}
	return out
}

func (s *Service) entries(found []contract.Entry) []app.ContractEntry {
	out := []app.ContractEntry{}
	for _, e := range found {
		out = append(out, app.ContractEntry{Fact: app.NewFactView(s.maskFact(e.Fact)), Gaps: e.Gaps})
	}
	return out
}

// maskFact hides secrets in the values a fact copied from a contract. Names and
// ids are left as they are.
func (s *Service) maskFact(f knowledge.Fact) knowledge.Fact {
	if len(f.Value.Enum) > 0 {
		enum := make([]string, len(f.Value.Enum))
		for i, v := range f.Value.Enum {
			enum[i] = s.opts.Mask(v)
		}
		f.Value.Enum = enum
	}
	if len(f.Value.Args) > 0 {
		f.Value.Args = maps.Clone(f.Value.Args)
		for k, v := range f.Value.Args {
			f.Value.Args[k] = s.opts.Mask(v)
		}
	}
	return f
}
