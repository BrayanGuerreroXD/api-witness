package packs

import (
	"fmt"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// separation keeps what the packs found apart (RD-16). Each pack separates the
// applications it reads; this does the same between packs, whose applications
// can list the same operations and name their schemas alike. The pack that
// comes first by name keeps an operation or a name.
type separation struct {
	operations map[string]string // operation to the pack that listed it
	schemas    map[string]bool
	calls      map[string]bool
}

func newSeparation() *separation {
	return &separation{operations: map[string]string{}, schemas: map[string]bool{}, calls: map[string]bool{}}
}

// operationOf returns the operation a fact is about, "" for none.
func operationOf(f knowledge.Fact) string {
	if f.Operation == "" && f.Kind == knowledge.KindOperation {
		return knowledge.OperationID(f.Value.Method, f.Value.Path)
	}
	return f.Operation
}

// schemaOf returns the schema a schema-level field or constraint belongs to.
func schemaOf(f knowledge.Fact) string {
	if f.Operation != "" || f.Kind != knowledge.KindSchemaField && f.Kind != knowledge.KindConstraint {
		return ""
	}
	if dot := strings.LastIndex(f.Subject, "."); dot > 0 {
		return f.Subject[:dot]
	}
	return ""
}

// apply removes from what a pack found the facts that an earlier pack already
// states, and renames the schemas that would be taken for another's.
func (s *separation) apply(pack string, frameworks []knowledge.Framework, found knowledge.Extraction) knowledge.Extraction {
	taken := map[string][]string{} // earlier pack to the operations left out
	for _, f := range found.Facts {
		if op := operationOf(f); f.Kind == knowledge.KindOperation && s.operations[op] != "" {
			taken[s.operations[op]] = append(taken[s.operations[op]], op)
		}
	}
	lost := map[string]bool{}
	for _, operations := range taken {
		for _, op := range operations {
			lost[op] = true
		}
	}
	renamed := map[string]string{}
	for _, f := range found.Facts {
		if name := schemaOf(f); name != "" && s.schemas[name] {
			renamed[name] = name + "@" + pack
		}
	}
	facts := found.Facts[:0:0]
	for _, f := range found.Facts {
		if lost[operationOf(f)] || f.Kind == knowledge.KindCall && s.calls[f.ID] {
			continue
		}
		facts = append(facts, rename(f, renamed))
	}
	for _, f := range facts {
		if op := operationOf(f); f.Kind == knowledge.KindOperation {
			s.operations[op] = pack
		}
		if name := schemaOf(f); name != "" {
			s.schemas[name] = true
		}
		if f.Kind == knowledge.KindCall {
			s.calls[f.ID] = true
		}
	}
	found.Facts = facts
	found.Gaps = append(withoutOperations(found.Gaps, lost), leftOut(pack, frameworks, taken)...)
	return found
}

// rename gives the facts of a schema, and those that refer to it, its new name.
func rename(f knowledge.Fact, renamed map[string]string) knowledge.Fact {
	if len(renamed) == 0 {
		return f
	}
	if to, ok := renamed[f.Value.Schema]; ok {
		f.Value.Schema = to
	} else {
		f.Value.Schema = renameRef(f.Value.Schema, renamed)
	}
	f.Value.Type = renameRef(f.Value.Type, renamed)
	name := schemaOf(f)
	if to, ok := renamed[name]; ok {
		f.Subject = to + strings.TrimPrefix(f.Subject, name)
		f.ID = knowledge.FactID(f.Kind, f.Operation, f.Subject, f.Value)
	}
	return f
}

// renameRef renames the schema a type such as "array<ref:User>" refers to.
func renameRef(typ string, renamed map[string]string) string {
	parsed, err := knowledge.ParseType(typ)
	if err != nil {
		return typ
	}
	inner := &parsed
	for inner.Elem != nil {
		inner = inner.Elem
	}
	to, ok := renamed[inner.Ref]
	if !ok {
		return typ
	}
	inner.Ref = to
	return parsed.String()
}

// withoutOperations takes the operations that were left out off the gaps; a gap
// that was only about them goes with them.
func withoutOperations(gaps []knowledge.Gap, lost map[string]bool) []knowledge.Gap {
	if len(lost) == 0 {
		return gaps
	}
	var out []knowledge.Gap
	for _, g := range gaps {
		about := g.Operation != "" || len(g.Blocks) > 0
		g.Blocks = slices.DeleteFunc(slices.Clone(g.Blocks), func(op string) bool { return lost[op] })
		if lost[g.Operation] {
			g.Operation = ""
		}
		if !about || g.Operation != "" || len(g.Blocks) > 0 {
			out = append(out, g)
		}
	}
	return out
}

// leftOut reports the operations of a pack that another one had listed.
func leftOut(pack string, frameworks []knowledge.Framework, taken map[string][]string) []knowledge.Gap {
	var out []knowledge.Gap
	for other, operations := range taken {
		slices.Sort(operations)
		var at knowledge.SourceRef
		if len(frameworks) > 0 {
			at = frameworks[0].Evidence
		}
		symbol := pack + " and " + other
		out = append(out, knowledge.Gap{
			ID:     knowledge.GapID(knowledge.GapUnsupportedSyntax, "", symbol, at.Path),
			Reason: knowledge.GapUnsupportedSyntax, Symbol: symbol, Source: at, Blocks: slices.Compact(operations),
			Message: fmt.Sprintf("These operations are also listed by the %s application; what the %s application "+
				"says about them is not shown. Analyse its folder alone to see it.", other, pack),
		})
	}
	return out
}
