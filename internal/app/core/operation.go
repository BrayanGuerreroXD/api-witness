package core

import (
	"context"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

// acceptedKey is the meta key of an accepted hypothesis.
func acceptedKey(factID string) string { return "accepted:" + factID }

// view builds the view of a fact and says whether a user accepted it.
func (db *projectDB) view(ctx context.Context, f knowledge.Fact) (app.FactView, error) {
	view := app.NewFactView(f)
	at, err := meta(ctx, db.DB, acceptedKey(f.ID))
	if err != nil {
		return view, wrap(err)
	}
	view.Accepted = at != ""
	view.Observations, err = db.observations(ctx, f)
	return view, wrap(err)
}

// views is view for many facts, with few queries.
func (db *projectDB) views(ctx context.Context, facts []knowledge.Fact) ([]app.FactView, error) {
	accepted, observed, err := db.marks(ctx)
	if err != nil {
		return nil, wrap(err)
	}
	out := make([]app.FactView, len(facts))
	for i, f := range facts {
		out[i] = app.NewFactView(f)
		out[i].Accepted = accepted[f.ID]
		if observed[f.ID] {
			if out[i].Observations, err = db.observations(ctx, f); err != nil {
				return nil, wrap(err)
			}
		}
	}
	return out, nil
}

// typeOf is the neutral type a fact describes: its type or its schema.
func typeOf(v knowledge.Value) string {
	switch {
	case v.Type != "":
		return v.Type
	case v.Schema == "" || knowledge.ValidType(v.Schema):
		return v.Schema
	default:
		return knowledge.TypeRef + ":" + v.Schema
	}
}

// referenced returns the schema a type refers to, through arrays and maps.
func referenced(typ string) string {
	t, err := knowledge.ParseType(typ)
	if err != nil {
		return ""
	}
	for t.Elem != nil {
		t = *t.Elem
	}
	return t.Ref
}

// operationFacts returns the facts of an operation followed by the facts of
// every schema reachable from them, each schema once.
func operationFacts(all []knowledge.Fact, operation string) []knowledge.Fact {
	source := scenario.NewFacts(all)
	out := append([]knowledge.Fact(nil), source.OperationFacts(operation)...)
	seen := map[string]bool{}
	for i := 0; i < len(out); i++ { // out grows while schemas are followed
		name := referenced(typeOf(out[i].Value))
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, source.SchemaFacts(name)...)
	}
	return out
}

// GetOperation returns everything known about one operation.
func (s *Service) GetOperation(ctx context.Context, req app.OperationRequest) (app.OperationView, error) {
	var none app.OperationView
	p, db, err := s.open(ctx, req.ProjectID)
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
	var out app.OperationView
	for _, row := range summaries(facts, gaps) {
		if row.ID == req.Operation {
			out.OperationSummary = row
		}
	}
	if out.ID == "" {
		return none, notFound("the project has no operation "+req.Operation, "list the operations to see them")
	}
	groups := map[knowledge.FactKind]*[]app.FactView{
		knowledge.KindOperation: &out.Declaration, knowledge.KindParameter: &out.Parameters,
		knowledge.KindSchemaField: &out.SchemaFields, knowledge.KindConstraint: &out.Constraints,
		knowledge.KindOutcome: &out.Outcomes, knowledge.KindResponseSchema: &out.ResponseSchemas,
		knowledge.KindCall: &out.Calls, knowledge.KindAuth: &out.Auth,
	}
	views, err := db.views(ctx, operationFacts(facts, req.Operation))
	if err != nil {
		return none, err
	}
	for _, view := range views {
		if group := groups[view.Kind]; group != nil {
			*group = append(*group, view)
		}
	}
	var own []knowledge.Gap
	for _, gap := range gaps {
		if affects(gap, req.Operation) {
			own = append(own, gap)
		}
	}
	out.GapDetails, err = db.gapViews(ctx, own)
	if out.GapDetails == nil {
		out.GapDetails = []app.GapView{}
	}
	return out, err
}

// AcceptHypothesis records that a user accepted a hypothesis. The origin of the
// fact does not change (KM-6).
func (s *Service) AcceptHypothesis(ctx context.Context, req app.FactRequest) (app.FactView, error) {
	var none app.FactView
	_, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	f, err := db.Fact(ctx, req.FactID)
	if err != nil {
		return none, wrap(err)
	}
	if f.Origin() != knowledge.OriginHypothesis {
		return none, invalid("only a hypothesis can be accepted", "choose a fact labelled Needs review")
	}
	at := s.opts.Now().UTC().Format("2006-01-02T15:04:05Z07:00")
	if err := setMeta(ctx, db.DB, acceptedKey(f.ID), at, "knowledge"); err != nil {
		return none, wrap(err)
	}
	return db.view(ctx, f)
}
