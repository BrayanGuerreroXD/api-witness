package core

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/contract"
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/project"
)

// notesKey is the meta key of the notes of the last analysis.
const notesKey = "analysis_notes"

// declareFromContracts serves contract-first projects: when code that was not
// read is generated from a contract of the project, the operations of that
// contract are added, declared by it, and the gaps it explains become a note.
// A contract that cannot be read leaves its gaps and says why.
func (s *Service) declareFromContracts(ctx context.Context, root *project.Root, x *knowledge.Extraction) (
	[]string, map[string]string, error) {
	inputs := map[string]string{}
	var files []string
	for _, gap := range x.Gaps {
		if file, ok := contract.FromGenerator(gap); ok && !slices.Contains(files, file) {
			files = append(files, file)
		}
	}
	slices.Sort(files)
	var notes []string
	for _, file := range files {
		inputs[file] = inputHash(root, file)
		c, err := contract.LoadProject(ctx, root, file)
		if err != nil {
			if ctx.Err() != nil {
				return nil, nil, ctx.Err()
			}
			notes = append(notes, "The contract "+file+" generates code but could not be read: "+s.opts.Mask(err.Error()))
			continue
		}
		for _, read := range c.Files {
			inputs[read] = inputHash(root, read)
		}
		declared := contract.Declared(c, x.Facts)
		operations := 0
		for _, f := range declared {
			if f.Kind == knowledge.KindOperation {
				operations++
			}
			x.Facts = append(x.Facts, s.maskFact(f))
		}
		// A gap about a whole declaration is what the contract answers; one
		// about an operation the code does show still stands.
		x.Gaps = slices.DeleteFunc(x.Gaps, func(g knowledge.Gap) bool {
			from, ok := contract.FromGenerator(g)
			return ok && from == file && g.Operation == "" && len(g.Blocks) == 0
		})
		notes = append(notes, fmt.Sprintf("%d operations are declared by the contract %s, which generates code "+
			"that is not in the repository.", operations, file))
	}
	return notes, inputs, nil
}

// notes returns the notes of the last analysis.
func (db *projectDB) notes(ctx context.Context) ([]string, error) {
	stored, err := meta(ctx, db.DB, notesKey)
	if err != nil || stored == "" {
		return nil, err
	}
	var out []string
	if err := json.Unmarshal([]byte(stored), &out); err != nil {
		return nil, fmt.Errorf("read the notes of the analysis: %w", err)
	}
	return out, nil
}

func encodeNotes(notes []string) (string, error) {
	if len(notes) == 0 {
		return "", nil
	}
	data, err := json.Marshal(notes)
	if err != nil {
		return "", fmt.Errorf("save the notes of the analysis: %w", err)
	}
	return string(data), nil
}
