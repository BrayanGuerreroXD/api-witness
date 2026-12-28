package spring

import (
	"context"
	"slices"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/brayanguerrero/apiwitness/internal/packs"
	"github.com/brayanguerrero/apiwitness/internal/reader"
	"github.com/brayanguerrero/apiwitness/internal/reader/syntax"
)

// analysis is the state of one extraction.
type analysis struct {
	ctx   context.Context
	idx   *reader.Index
	rules []packs.Rule

	classes  map[string]*class // by qualified name
	ordered  []*class          // in file and source order
	modules  []*module
	handlers []*handler
	packages map[string]bool // first two segments of the project packages

	facts   []knowledge.Fact
	seen    map[string]bool // call ids and schema names already emitted
	gaps    map[gapKey]*knowledge.Gap
	gapKeys []gapKey
}

type gapKey struct {
	reason       knowledge.GapReason
	symbol, path string
}

func newAnalysis(ctx context.Context, idx *reader.Index, rules []packs.Rule) *analysis {
	return &analysis{
		ctx: ctx, idx: idx, rules: rules,
		classes: map[string]*class{}, seen: map[string]bool{},
		gaps: map[gapKey]*knowledge.Gap{}, packages: map[string]bool{},
	}
}

// ref cites a node of a file.
func (a *analysis) ref(file string, n syntax.Node, symbol string) knowledge.SourceRef {
	return a.idx.Ref(file, n, symbol)
}

// span cites the lines from the start of one node to the start of another.
func (a *analysis) span(file string, from, to syntax.Node, symbol string) knowledge.SourceRef {
	return a.idx.RefLines(file, from.Range().StartLine, to.Range().StartLine, symbol)
}

func sourceEvidence(ref knowledge.SourceRef, parts ...knowledge.SourceRef) knowledge.Evidence {
	return knowledge.Evidence{Type: knowledge.EvidenceSource, Source: &ref, Parts: parts}
}

// chain builds one source record for each different link of a derivation.
func chain(links ...knowledge.SourceRef) []knowledge.Evidence {
	var seen []knowledge.SourceRef
	var out []knowledge.Evidence
	for _, l := range links {
		if l != (knowledge.SourceRef{}) && !slices.Contains(seen, l) {
			seen = append(seen, l)
			out = append(out, sourceEvidence(l))
		}
	}
	return out
}

func (a *analysis) fact(kind knowledge.FactKind, operation, subject string, value knowledge.Value, evidence ...knowledge.Evidence) {
	a.facts = append(a.facts, knowledge.Fact{
		ID:   knowledge.FactID(kind, operation, subject, value),
		Kind: kind, Operation: operation, Subject: subject, Value: value, Evidence: evidence,
	})
}

// gap records something that was not resolved. One gap is kept for each
// reason, symbol and file; the operations it affects are listed in Blocks.
func (a *analysis) gap(reason knowledge.GapReason, symbol, message, operation string, source knowledge.SourceRef, candidates ...knowledge.SourceRef) {
	key := gapKey{reason, symbol, source.Path}
	g, ok := a.gaps[key]
	if !ok {
		g = &knowledge.Gap{
			ID:     knowledge.GapID(reason, "", symbol, source.Path),
			Reason: reason, Symbol: symbol, Message: message, Source: source, Candidates: candidates,
		}
		a.gaps[key] = g
		a.gapKeys = append(a.gapKeys, key)
	}
	if operation != "" && !slices.Contains(g.Blocks, operation) {
		g.Blocks = append(g.Blocks, operation)
	}
}

// unsupported is the gap for a pattern the pack does not read.
func (a *analysis) unsupported(symbol, message, operation string, source knowledge.SourceRef) {
	a.gap(knowledge.GapUnsupportedSyntax, symbol, message, operation, source)
}

func (a *analysis) gapList() []knowledge.Gap {
	out := make([]knowledge.Gap, 0, len(a.gapKeys))
	for _, k := range a.gapKeys {
		out = append(out, *a.gaps[k])
	}
	return out
}
