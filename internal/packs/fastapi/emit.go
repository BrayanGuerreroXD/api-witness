package fastapi

import (
	"maps"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

type nodeT = syntax.Node

// analysis is the state of one extraction.
type analysis struct {
	code        *code
	ix          *reader.Index
	modules     []knowledge.Framework
	rules       map[string]knowledgeRule
	facts       []knowledge.Fact
	gaps        []knowledge.Gap
	gapIDs      map[string]bool
	handlers    map[*router][]handlerReg
	flows       map[key]*flow
	bodies      map[string]key  // synthetic body names and their handlers
	dynamic     bool            // some routes are added in a way that cannot be read
	current     string          // operation being described, if any
	memo        map[key]outcome // what each function raises, per operation
	cuts        []tooDeep       // calls of the operation the depth limit stopped
	calls       map[callKey]bool
	schema      string // schema being described, if any
	assumptions map[string]*assumption
	uncertain   bool                     // the field being described has an unknown name
	exact       map[string]bool          // modules that pin the version
	rootPaths   []condition              // conditional root paths
	deferred    map[string][]deferredGap // gaps of schemas, until their users are known
}

// callable resolves an endpoint.
func (a *analysis) callable(s *scope, e expr) *def { return a.code.callable(s, e, 0) }

func sources(refs ...knowledge.SourceRef) []knowledge.Evidence {
	var out []knowledge.Evidence
	var seen []knowledge.SourceRef
	for _, r := range refs {
		if r == (knowledge.SourceRef{}) || slices.Contains(seen, r) {
			continue
		}
		seen = append(seen, r)
		out = append(out, knowledge.Evidence{Type: knowledge.EvidenceSource, Source: &r})
	}
	return out
}

func (a *analysis) fact(kind knowledge.FactKind, operation, subject string, value knowledge.Value, evidence ...knowledge.Evidence) {
	if len(evidence) == 0 {
		return
	}
	a.facts = append(a.facts, knowledge.Fact{
		ID: knowledge.FactID(kind, operation, subject, value), Kind: kind,
		Operation: operation, Subject: subject, Value: value, Evidence: evidence,
	})
}

// gap records what could not be read, for the current operation if there is
// one.
func (a *analysis) gap(reason knowledge.GapReason, symbol, file string, node nodeT, message string) {
	a.addGap(knowledge.Gap{Reason: reason, Symbol: symbol, Message: message, Source: a.ix.Ref(file, node, symbol)}, file)
}

// addGap keeps a gap of one operation until it is known which others share it;
// a gap of a schema waits for the operations that use the schema.
func (a *analysis) addGap(g knowledge.Gap, file string) {
	switch {
	case a.schema != "":
		a.deferred[a.schema] = append(a.deferred[a.schema], deferredGap{g, file})
	case a.current != "":
		a.assume(string(g.Reason)+":"+g.Symbol+"@"+file, a.current, g, file)
	default:
		a.store(g, file)
	}
}

// store records a gap once. The operation is set when only one is blocked.
func (a *analysis) store(g knowledge.Gap, file string) {
	if len(g.Blocks) == 1 {
		g.Operation = g.Blocks[0]
	}
	g.ID = knowledge.GapID(g.Reason, g.Operation, g.Symbol, file)
	if !a.gapIDs[g.ID] {
		a.gapIDs[g.ID] = true
		a.gaps = append(a.gaps, g)
	}
}

// deferredGap is a gap of a schema.
type deferredGap struct {
	gap  knowledge.Gap
	file string
}

// schemaGaps records the gaps of schemas with the operations they block. The
// operation is set when only one uses the schema.
func (a *analysis) schemaGaps() {
	users := map[string]map[string]bool{}
	use := func(schema, operation string) bool {
		if schema == "" || operation == "" || users[schema][operation] {
			return false
		}
		if users[schema] == nil {
			users[schema] = map[string]bool{}
		}
		users[schema][operation] = true
		return true
	}
	for _, f := range a.facts {
		use(referenced(f.Value), f.Operation)
	}
	// A schema used by a field is used by whoever uses its owner.
	for changed := true; changed; {
		changed = false
		for _, f := range a.facts {
			if f.Kind != knowledge.KindSchemaField {
				continue
			}
			owner := f.Subject[:max(0, strings.LastIndex(f.Subject, "."))]
			for operation := range users[owner] {
				changed = use(referenced(f.Value), operation) || changed
			}
		}
	}
	// A declaration shared by several schemas is reported once.
	merged := map[string]*deferredGap{}
	var order []string
	for _, schema := range slices.Sorted(maps.Keys(a.deferred)) {
		for _, d := range a.deferred[schema] {
			id := knowledge.GapID(d.gap.Reason, "", d.gap.Symbol, d.file)
			have, ok := merged[id]
			if !ok {
				have = &d
				merged[id], order = have, append(order, id)
			}
			have.gap.Blocks = append(have.gap.Blocks, slices.Collect(maps.Keys(users[schema]))...)
		}
	}
	for _, id := range order {
		d := merged[id]
		slices.Sort(d.gap.Blocks)
		d.gap.Blocks = slices.Compact(d.gap.Blocks)
		a.store(d.gap, d.file)
	}
}

// reader is who proposes a fact whose name the source does not settle.
const proposer = "reader"

// propose emits a fact with no evidence, so that it needs review.
func (a *analysis) propose(kind knowledge.FactKind, operation, subject string, value knowledge.Value) {
	a.facts = append(a.facts, knowledge.Fact{
		ID: knowledge.FactID(kind, operation, subject, value), Kind: kind,
		Operation: operation, Subject: subject, Value: value, ProposedBy: proposer,
	})
}
