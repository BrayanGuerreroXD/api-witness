package core

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/export/postman"
)

// The endings of the files of a Postman export.
const (
	collectionSuffix  = ".postman_collection.json"
	environmentSuffix = ".postman_environment.json"
)

// ExportPostman writes the collection and the environment file of a scenario
// into the export folder, or to the file named by Out and beside it.
func (s *Service) ExportPostman(ctx context.Context, req app.ExportRequest) (app.ExportResult, error) {
	var none app.ExportResult
	p, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	if err := s.refresh(ctx, p, db); err != nil {
		return none, err
	}
	w, err := s.workspace(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	file, _, err := w.valid(ctx, req.ScenarioID)
	if err != nil {
		return none, err
	}
	if req.RequireApproved {
		summary, err := w.summary(ctx, file)
		if err != nil {
			return none, err
		}
		if !summary.Approved {
			return none, failure(app.CodeApprovalRequired, "the scenario is not approved",
				"a person approves it in the desktop app or the command line")
		}
	}
	input := postman.Input{Scenario: file.Document.Scenario, Facts: w.facts, EnvironmentName: req.Environment}
	if req.Environment != "" {
		env, ok := p.cfg.Environments[req.Environment]
		if !ok {
			return none, notFound("no environment is called "+req.Environment, "apiwitness env list shows the environments")
		}
		input.Environment = env
	}
	built, err := postman.Build(input)
	if err != nil {
		return none, invalid(err.Error(), "correct the scenario or the environment")
	}

	dir, _ := s.exportsDir(p)
	files := built.Files
	if req.Out != "" {
		if dir, files, err = placeExport(req.Out, files); err != nil {
			return none, err
		}
	}
	out := app.ExportResult{}
	// A file that already says the same, such as the environment shared by
	// several exports, is not replaced.
	pending := slices.DeleteFunc(slices.Clone(files), func(f postman.File) bool {
		current, err := os.ReadFile(filepath.Join(dir, f.Name))
		same := err == nil && bytes.Equal(current, f.Data)
		if same {
			out.Files = append(out.Files, filepath.Join(dir, f.Name))
		}
		return same
	})
	written, err := postman.Write(ctx, dir, pending, req.Overwrite)
	if err != nil {
		return none, wrap(err)
	}
	out.Files = append(written, out.Files...)
	slices.SortStableFunc(out.Files, func(a, b string) int {
		return slices.IndexFunc(files, named(a)) - slices.IndexFunc(files, named(b))
	})
	for _, note := range built.Unsupported {
		out.Unsupported = append(out.Unsupported,
			app.ExportNote{StepID: note.StepID, Feature: note.Feature, Message: note.Message})
	}
	return out, nil
}

func named(path string) func(postman.File) bool {
	return func(f postman.File) bool { return f.Name == filepath.Base(path) }
}

// placeExport names the files after out: the collection is out itself, and the
// environment file goes beside it. An existing folder takes the usual names.
func placeExport(out string, files []postman.File) (string, []postman.File, error) {
	out, err := filepath.Abs(out)
	if err != nil {
		return "", nil, wrap(err)
	}
	if info, err := os.Stat(out); err == nil && info.IsDir() {
		return out, files, nil
	}
	name := filepath.Base(out)
	stem := strings.TrimSuffix(strings.TrimSuffix(name, collectionSuffix), ".json")
	placed := slices.Clone(files)
	placed[0].Name, placed[1].Name = name, stem+environmentSuffix
	if strings.EqualFold(placed[0].Name, placed[1].Name) {
		return "", nil, invalid("the output file is named like the environment file",
			"end the name with "+collectionSuffix)
	}
	return filepath.Dir(out), placed, nil
}
