package express

import (
	"context"
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/packs"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

// analysis is the state of one extraction.
type analysis struct {
	ctx       context.Context
	idx       *reader.Index
	modules   []knowledge.Framework
	rules     []packs.Rule
	manifests []manifest

	files   map[string]*file // nil entries are files that are not read
	routers map[string]*router
	ordered []*router
	callers map[string]value // parameters of registering functions
	memo    map[spot]value
	scopes  map[spot]map[string][]node
	calls   map[spot][]site
	active  int // evaluations in progress
	steps   int // spent by the outermost one
	chains  map[spot]chained
	answers *bool // whether celebrate errors() is installed

	facts   []knowledge.Fact
	seen    map[string]bool
	gaps    map[gapKey]*knowledge.Gap
	gapKeys []gapKey
	// wrappedAll is set when a library makes every async error reach the
	// error middleware.
	wrappedAll bool
}

type gapKey struct {
	reason       knowledge.GapReason
	symbol, path string
}

func newAnalysis(ctx context.Context, idx *reader.Index, fws []knowledge.Framework, rules []packs.Rule) *analysis {
	return &analysis{
		ctx: ctx, idx: idx, modules: fws, rules: rules, manifests: manifests(idx),
		files: map[string]*file{}, routers: map[string]*router{}, callers: map[string]value{}, memo: map[spot]value{}, scopes: map[spot]map[string][]node{}, chains: map[spot]chained{},
		seen: map[string]bool{}, gaps: map[gapKey]*knowledge.Gap{},
	}
}

func (a *analysis) close() { a.files, a.memo, a.scopes, a.calls, a.chains = nil, nil, nil, nil, nil }

// moduleOf returns the module with the longest folder that holds a file.
func (a *analysis) moduleOf(p string) *knowledge.Framework {
	if m := owner(a.manifests, p); m != nil && m.nest {
		return nil
	}
	var best *knowledge.Framework
	for i := range a.modules {
		if m := &a.modules[i]; within(m.Module, p) && (best == nil || len(m.Module) > len(best.Module)) {
			best = m
		}
	}
	return best
}

func (a *analysis) ref(f *file, n node, symbol string) knowledge.SourceRef {
	if f == nil {
		return knowledge.SourceRef{}
	}
	return a.idx.Ref(f.path, n, symbol)
}

// line cites the first line of a node.
func (a *analysis) line(f *file, n node, symbol string) knowledge.SourceRef {
	if f == nil || n.IsZero() {
		return knowledge.SourceRef{}
	}
	start := n.Range().StartLine
	return a.idx.RefLines(f.path, start, start, symbol)
}

// chain builds one source record for each different link of a derivation.
func chain(links ...knowledge.SourceRef) []knowledge.Evidence {
	var seen []knowledge.SourceRef
	var out []knowledge.Evidence
	for _, l := range links {
		if l != (knowledge.SourceRef{}) && !slices.Contains(seen, l) {
			seen = append(seen, l)
			out = append(out, knowledge.Evidence{Type: knowledge.EvidenceSource, Source: &l})
		}
	}
	return out
}

// fact records a fact once; the first statement of an id wins.
func (a *analysis) fact(kind knowledge.FactKind, operation, subject string, value knowledge.Value, evidence []knowledge.Evidence) {
	id := knowledge.FactID(kind, operation, subject, value)
	if a.seen[id] || len(evidence) == 0 {
		return
	}
	a.seen[id] = true
	a.facts = append(a.facts, knowledge.Fact{
		ID: id, Kind: kind, Operation: operation, Subject: subject, Value: value, Evidence: evidence,
	})
}

// propose records a fact without evidence, so that it needs review.
func (a *analysis) propose(kind knowledge.FactKind, operation, subject string, value knowledge.Value) {
	id := knowledge.FactID(kind, operation, subject, value)
	if a.seen[id] {
		return
	}
	a.seen[id] = true
	a.facts = append(a.facts, knowledge.Fact{
		ID: id, Kind: kind, Operation: operation, Subject: subject, Value: value, ProposedBy: "reader",
	})
}

// gap records something that was not resolved. One gap is kept for each
// reason, symbol and file, with the operations it blocks.
func (a *analysis) gap(reason knowledge.GapReason, symbol, message, operation string, source knowledge.SourceRef, candidates ...knowledge.SourceRef) {
	key := gapKey{reason, symbol, source.Path}
	g, ok := a.gaps[key]
	if !ok {
		g = &knowledge.Gap{Reason: reason, Symbol: symbol, Message: message, Source: source, Candidates: candidates}
		a.gaps[key] = g
		a.gapKeys = append(a.gapKeys, key)
	}
	if operation != "" && !slices.Contains(g.Blocks, operation) {
		g.Blocks = append(g.Blocks, operation)
	}
}

func (a *analysis) unsupported(symbol, message, operation string, source knowledge.SourceRef) {
	a.gap(knowledge.GapUnsupportedSyntax, symbol, message, operation, source)
}

// gapList returns the gaps; one that blocks a single operation names it.
func (a *analysis) gapList() []knowledge.Gap {
	out := make([]knowledge.Gap, 0, len(a.gapKeys))
	for _, k := range a.gapKeys {
		g := *a.gaps[k]
		if len(g.Blocks) == 1 {
			g.Operation = g.Blocks[0]
		}
		g.ID = knowledge.GapID(g.Reason, g.Operation, g.Symbol, g.Source.Path)
		out = append(out, g)
	}
	return out
}
