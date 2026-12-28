package nestjs

import (
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/packs"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// analysis is the state of one extraction.
type analysis struct {
	idx        *reader.Index
	rules      []packs.Rule
	frameworks []knowledge.Framework

	classes map[string]*class // by file and position
	ordered []*class          // in file and source order
	names   map[string][]string

	app    *application
	number int // of the application being read
	graph  *graph

	claimed   map[string]int // operation to the application that lists it
	conflicts []*conflict
	apps      []*application

	configs        []configSource
	schemaDefaults map[string]configSource // by key

	// what is computed once
	memberMemo map[string][]member
	classMemo  map[string]*class // by file and name
	propMemo   map[string][]prop // by class and type arguments
	aliasMemo  map[string]*rtype
	guardMemo  map[*class]guardReads
	refMemo    map[refKey]knowledge.SourceRef
	bodyMemo   map[string]bodyRead
	fieldMemo  map[fieldKey]fieldOf

	// see the budgets
	calls, entries, choices, schemas, steps int

	facts   []knowledge.Fact
	seen    map[string]bool // ids of derived facts and names of schemas
	gaps    map[gapKey]*knowledge.Gap
	gapKeys []gapKey
}

type gapKey struct {
	reason       knowledge.GapReason
	symbol, path string
}

func newAnalysis(idx *reader.Index, rules []packs.Rule, fws []knowledge.Framework) *analysis {
	return &analysis{
		idx: idx, rules: rules, frameworks: fws,
		classes: map[string]*class{}, names: map[string][]string{}, claimed: map[string]int{},
		seen: map[string]bool{}, gaps: map[gapKey]*knowledge.Gap{},
		schemaDefaults: map[string]configSource{},
		memberMemo:     map[string][]member{}, classMemo: map[string]*class{}, propMemo: map[string][]prop{},
		aliasMemo: map[string]*rtype{}, guardMemo: map[*class]guardReads{},
		refMemo:  map[refKey]knowledge.SourceRef{},
		bodyMemo: map[string]bodyRead{}, fieldMemo: map[fieldKey]fieldOf{},
	}
}

func (a *analysis) enter(number int, app *application) {
	a.number, a.app, a.entries, a.choices = number, app, 0, 0
}

// ref cites the lines of a node.
func (a *analysis) ref(file string, n syntax.Node, symbol string) knowledge.SourceRef {
	if n.IsZero() {
		return knowledge.SourceRef{}
	}
	r := n.Range()
	return a.lines(file, r.StartLine, r.EndLine, symbol)
}

// span cites the lines from the start of one node to the start of another.
func (a *analysis) span(file string, from, to syntax.Node, symbol string) knowledge.SourceRef {
	if from.IsZero() || to.IsZero() {
		return knowledge.SourceRef{}
	}
	return a.lines(file, from.Range().StartLine, to.Range().StartLine, symbol)
}

// lines cites lines of a file. Each citation is made once: it hashes a snippet
// that is cut out of the whole file.
func (a *analysis) lines(file string, start, end int, symbol string) knowledge.SourceRef {
	key := refKey{file, symbol, start, end}
	out, ok := a.refMemo[key]
	if !ok {
		out = a.idx.RefLines(file, start, end, symbol)
		a.refMemo[key] = out
	}
	return out
}

type refKey struct {
	file, symbol string
	start, end   int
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
	f := knowledge.Fact{
		ID:   knowledge.FactID(kind, operation, subject, value),
		Kind: kind, Operation: operation, Subject: subject, Value: value, Evidence: evidence,
	}
	// Equal declarations are merged later; a second derivation is not.
	if len(evidence) > 1 {
		if a.seen["fact "+f.ID] {
			return
		}
		a.seen["fact "+f.ID] = true
	}
	a.facts = append(a.facts, f)
}

// gap records something that was not resolved. One gap is kept for each
// reason, symbol and file; the operations it affects are listed in Blocks.
func (a *analysis) gap(reason knowledge.GapReason, symbol, message, operation string, source knowledge.SourceRef, candidates ...knowledge.SourceRef) {
	key := gapKey{reason, symbol, source.Path}
	g, ok := a.gaps[key]
	if !ok {
		g = &knowledge.Gap{Reason: reason, Symbol: symbol, Message: message, Source: source, Candidates: candidates}
		a.gaps[key] = g
		a.gapKeys = append(a.gapKeys, key)
	} else if symbol == "conditional registration" {
		for _, c := range candidates {
			if !slices.Contains(g.Candidates, c) {
				g.Candidates = append(g.Candidates, c)
			}
		}
	}
	if operation != "" && !slices.Contains(g.Blocks, operation) {
		g.Blocks = append(g.Blocks, operation)
	}
}

// unsupported is the gap for a pattern the pack does not read.
func (a *analysis) unsupported(symbol, message, operation string, source knowledge.SourceRef) {
	a.gap(knowledge.GapUnsupportedSyntax, symbol, message, operation, source)
}

// gapList returns the gaps, one for each cause: the places of a cause found
// in several files become its candidates. A gap that affects a single operation
// names it.
func (a *analysis) gapList() []knowledge.Gap {
	type cause struct {
		reason          knowledge.GapReason
		symbol, message string
	}
	var order []cause
	merged := map[cause]*knowledge.Gap{}
	places := map[cause][]knowledge.SourceRef{}
	for _, k := range a.gapKeys {
		g := a.gaps[k]
		key := cause{g.Reason, g.Symbol, g.Message}
		have, ok := merged[key]
		if !ok {
			copied := *g
			merged[key], have = &copied, &copied
			order = append(order, key)
		} else {
			for _, op := range g.Blocks {
				if !slices.Contains(have.Blocks, op) {
					have.Blocks = append(have.Blocks, op)
				}
			}
		}
		places[key] = append(places[key], g.Source)
	}
	out := make([]knowledge.Gap, 0, len(order))
	for _, key := range order {
		g := *merged[key]
		if at := places[key]; len(at) > 1 && len(g.Candidates) == 0 {
			slices.SortFunc(at, compareRefs)
			g.Source, g.Candidates = at[0], at
		}
		slices.Sort(g.Blocks)
		if len(g.Blocks) == 1 {
			g.Operation = g.Blocks[0]
		}
		g.ID = knowledge.GapID(g.Reason, g.Operation, g.Symbol, g.Source.Path)
		out = append(out, g)
	}
	return out
}
