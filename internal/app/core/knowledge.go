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
		for _, operation := range blocked(gap) {
			if row := rows[operation]; row != nil {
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
	offset, limit, err := window(req.PageRequest)
	if err != nil {
		return none, err
	}
	gaps, total, err := db.Gaps(ctx, store.GapFilter{
		Operation: req.Operation, Reason: req.Reason, Page: store.Page{Offset: offset, Limit: limit},
	})
	if err != nil {
		return none, wrap(err)
	}
	views, err := db.gapViews(ctx, gaps)
	if err != nil {
		return none, err
	}
	return page(views, offset, total), nil
}

// blocked lists the operations of a gap: the ones it blocks, else the one it
// belongs to. A gap shared by several operations names none as its own.
func blocked(gap knowledge.Gap) []string {
	if len(gap.Blocks) > 0 {
		return gap.Blocks
	}
	return []string{gap.Operation}
}
