package knowledge

import (
	"cmp"
	"encoding/json"
	"slices"
)

// SortExtraction puts frameworks, facts and gaps, and the unordered lists
// inside them, in a stable order. Evidence records and trace citations keep
// their order, because it is the order of the chain.
func SortExtraction(e *Extraction) {
	slices.SortStableFunc(e.Frameworks, func(a, b Framework) int {
		return cmp.Or(cmp.Compare(a.Module, b.Module), cmp.Compare(a.Name, b.Name),
			cmp.Compare(a.Version, b.Version), compareSource(a.Evidence, b.Evidence))
	})
	for i := range e.Facts {
		slices.Sort(e.Facts[i].Conflicts)
	}
	slices.SortStableFunc(e.Facts, func(a, b Fact) int {
		if c := cmp.Compare(a.ID, b.ID); c != 0 {
			return c
		}
		return compareJSON(a, b)
	})
	for i := range e.Gaps {
		slices.SortStableFunc(e.Gaps[i].Candidates, compareSource)
		slices.Sort(e.Gaps[i].Blocks)
	}
	slices.SortStableFunc(e.Gaps, func(a, b Gap) int {
		if c := cmp.Or(cmp.Compare(a.ID, b.ID), compareSource(a.Source, b.Source)); c != 0 {
			return c
		}
		return compareJSON(a, b)
	})
}

func compareSource(a, b SourceRef) int {
	return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.StartLine, b.StartLine),
		cmp.Compare(a.EndLine, b.EndLine), cmp.Compare(a.Symbol, b.Symbol))
}

// compareJSON breaks ties between entries that share an identifier. Neither
// type has a field that can fail to marshal.
func compareJSON(a, b any) int {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return slices.Compare(x, y)
}
