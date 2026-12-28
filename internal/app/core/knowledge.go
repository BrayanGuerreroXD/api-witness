package core

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/app"
	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/brayanguerrero/apiwitness/internal/store"
)

// operationOf returns the operation a fact belongs to, or "".
func operationOf(f knowledge.Fact) string {
	if f.Operation == "" && f.Kind == knowledge.KindOperation {
		return knowledge.OperationID(f.Value.Method, f.Value.Path)
	}
	return f.Operation
}

// affected returns the operations a gap leaves open: the one it names, or
// every one it blocks.
func affected(g knowledge.Gap) []string {
	if g.Operation == "" || slices.Contains(g.Blocks, g.Operation) {
		return g.Blocks
	}
	return append([]string{g.Operation}, g.Blocks...)
}

// affects reports whether a gap leaves something of an operation open.
func affects(g knowledge.Gap, operation string) bool {
	return slices.ContainsFunc(affected(g), func(id string) bool { return strings.EqualFold(id, operation) })
}

// handlerOf names the declaration that states an operation.
func handlerOf(f knowledge.Fact) string {
	for _, e := range f.Evidence {
		if e.Source != nil && !strings.Contains(e.Source.Path, e.Source.Symbol) {
			return e.Source.Symbol
		}
	}
	return ""
}

// summaries builds one row for every operation, ordered by path and method.
func summaries(facts []knowledge.Fact, gaps []knowledge.Gap) []app.OperationSummary {
	rows := map[string]*app.OperationSummary{}
	for _, f := range facts {
		if f.Kind != knowledge.KindOperation {
			continue
		}
		id := operationOf(f)
		method, path, _ := strings.Cut(id, " ")
		rows[id] = &app.OperationSummary{ID: id, Method: method, Path: path, Handler: handlerOf(f)}
	}
	for _, f := range facts {
		if row := rows[operationOf(f)]; row != nil {
			row.Facts++
			if f.Stale {
				row.StaleFacts++
			}
		}
	}
	for _, gap := range gaps {
		for _, id := range affected(gap) {
			if row := rows[id]; row != nil {
				row.Gaps++
			}
		}
	}
	var out []app.OperationSummary
	for _, row := range rows {
		out = append(out, *row)
	}
	slices.SortFunc(out, func(a, b app.OperationSummary) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Method, b.Method))
	})
	return out
}

// everything reads all facts and gaps of a project.
func (db *projectDB) everything(ctx context.Context) ([]knowledge.Fact, []knowledge.Gap, error) {
	facts, _, err := db.Facts(ctx, store.FactFilter{})
	if err != nil {
		return nil, nil, wrap(err)
	}
	gaps, _, err := db.Gaps(ctx, store.GapFilter{})
	if err != nil {
		return nil, nil, wrap(err)
	}
	return facts, gaps, nil
}

// ListOperations lists the operations whose method and path hold the filter.
func (s *Service) ListOperations(ctx context.Context, req app.ListOperationsRequest) (app.Page[app.OperationSummary], error) {
	var none app.Page[app.OperationSummary]
	_, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	facts, gaps, err := db.everything(ctx)
	if err != nil {
		return none, err
	}
	filter := strings.ToLower(req.Filter)
	all := slices.DeleteFunc(summaries(facts, gaps), func(o app.OperationSummary) bool {
		return !strings.Contains(strings.ToLower(o.ID), filter)
	})
	return paginate(all, req.PageRequest)
}

// gapViews adds the accepted traces of each gap.
func (db *projectDB) gapViews(ctx context.Context, gaps []knowledge.Gap) ([]app.GapView, error) {
	var out []app.GapView
	for _, gap := range gaps {
		traces, _, err := db.Traces(ctx, gap.ID, store.Page{})
		if err != nil {
			return nil, wrap(err)
		}
		view := app.GapView{Gap: gap}
		for _, t := range traces {
			view.TraceIDs = append(view.TraceIDs, t.ID)
		}
		out = append(out, view)
	}
	return out, nil
}

// ListGaps lists what the analysis could not resolve.
func (s *Service) ListGaps(ctx context.Context, req app.ListGapsRequest) (app.Page[app.GapView], error) {
	var none app.Page[app.GapView]
	_, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	// A gap that blocks several operations names none, so the operation is
	// matched here and not by the store.
	gaps, _, err := db.Gaps(ctx, store.GapFilter{Reason: req.Reason})
	if err != nil {
		return none, wrap(err)
	}
	if req.Operation != "" {
		gaps = slices.DeleteFunc(gaps, func(g knowledge.Gap) bool { return !affects(g, req.Operation) })
	}
	found, err := paginate(gaps, req.PageRequest)
	if err != nil {
		return none, err
	}
	views, err := db.gapViews(ctx, found.Items)
	if err != nil {
		return none, err
	}
	return app.Page[app.GapView]{Items: views, NextCursor: found.NextCursor, Total: found.Total}, nil
}
