package spring

import (
	"context"
	"regexp"
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/packs"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// analysis is the state of one extraction.
type analysis struct {
	ctx   context.Context
	idx   *reader.Index
	rules []packs.Rule

	classes  map[string]*class // by qualified name
	declared []*class          // every declaration, shared names included
	ordered  []*class          // in file and source order
	modules  []*module
	handlers []*handler
	// validated lists the components that check their arguments.
	validated []*validated
	// bodyAdvice changes the status of responses after the handler.
	bodyAdvice *class
	packages   map[string]bool // of the project sources

	// The program being read; see scopes.
	scope       scope
	scopeNumber int
	programs    []*module
	claimed     map[string]int // operation to the scope that lists it
	conflicts   []*conflict
	names       typeNames
	namespaces  map[string]bool // interfaces of mapper files
	scanned     []*regexp.Regexp

	facts   []knowledge.Fact
	seen    map[string]bool // call ids and schema names already emitted
	gaps    map[gapKey]*knowledge.Gap
	gapKeys []gapKey
}

type gapKey struct {
	reason       knowledge.GapReason
	symbol, path string
	operation    string // only for gaps kept for each operation
}

func newAnalysis(ctx context.Context, idx *reader.Index, rules []packs.Rule) *analysis {
	return &analysis{
		ctx: ctx, idx: idx, rules: rules,
		classes: map[string]*class{}, seen: map[string]bool{},
		gaps: map[gapKey]*knowledge.Gap{}, packages: map[string]bool{},
		claimed: map[string]int{}, namespaces: map[string]bool{},
	}
}

// enter forgets what was read of the previous program.
func (a *analysis) enter(number int, s scope) {
	a.scope, a.scopeNumber = s, number
	a.classes, a.packages = map[string]*class{}, map[string]bool{}
	a.ordered, a.handlers, a.validated, a.bodyAdvice = nil, nil, nil, nil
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
	a.addGap(gapKey{reason: reason, symbol: symbol, path: source.Path}, message, operation, source, candidates...)
}

func (a *analysis) addGap(key gapKey, message, operation string, source knowledge.SourceRef, candidates ...knowledge.SourceRef) {
	reason, symbol := key.reason, key.symbol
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

// gapList returns the gaps; one that affects a single operation names it.
func (a *analysis) gapList() []knowledge.Gap {
	out := make([]knowledge.Gap, 0, len(a.gapKeys))
	for _, k := range a.gapKeys {
		g := *a.gaps[k]
		if len(g.Blocks) == 1 {
			g.Operation = g.Blocks[0]
			g.ID = knowledge.GapID(g.Reason, g.Operation, g.Symbol, g.Source.Path)
		}
		out = append(out, g)
	}
	return out
}
