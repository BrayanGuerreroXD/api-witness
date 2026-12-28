package knowledge

import (
	"maps"
	"slices"
)

// Differ reports whether two facts say different things about the same
// subject, such as two statuses for one outcome condition, or a field that is
// required in one and optional in the other. A detail that only one of them
// states is not a difference. Facts that differ are not necessarily in
// conflict, see Disagree.
func Differ(a, b Fact) bool {
	return a.Kind == b.Kind && statement(a) == statement(b) && valuesDiffer(a.Value, b.Value)
}

// Disagree reports whether two facts are in conflict (KM-10): they differ,
// and one of them rests only on a contract or a trace. What the code reader
// found never conflicts with what it also found, whatever other evidence the
// facts have, because both are alternatives that are true, such as two
// branches that return different statuses.
func Disagree(a, b Fact) bool {
	return Differ(a, b) && (otherWitnessOnly(a) || otherWitnessOnly(b))
}

// readByReader reports whether the fact has evidence from the code reader.
func readByReader(f Fact) bool {
	return slices.ContainsFunc(f.Evidence, func(e Evidence) bool {
		return e.Type == EvidenceSource || e.Type == EvidenceRule
	})
}

// otherWitnessOnly reports whether the fact is supported by a contract or a
// trace and not by the code reader.
func otherWitnessOnly(f Fact) bool {
	return !readByReader(f) && slices.ContainsFunc(f.Evidence, func(e Evidence) bool {
		return e.Type == EvidenceContract || e.Type == EvidenceTrace
	})
}

// statement identifies what a fact is about, leaving out the status it claims.
func statement(f Fact) string {
	value := f.Value
	value.Status = 0
	return FactID(f.Kind, f.Operation, f.Subject, value)
}

// conclusionsDisagree compares the conclusions of two traces that answer the
// same gap. Two traces need no other witness, and two different targets of one
// call disagree, unless the code reader found both conclusions.
func conclusionsDisagree(a, b Fact) bool {
	if readByReader(a) && readByReader(b) {
		return false
	}
	if Differ(a, b) {
		return true
	}
	return a.Kind == KindCall && b.Kind == KindCall && a.Operation == b.Operation &&
		a.Value.From != "" && a.Value.From == b.Value.From && differ(a.Value.To, b.Value.To)
}

func differ[T comparable](a, b T) bool {
	var zero T
	return a != zero && b != zero && a != b
}

func differBool(a, b *bool) bool { return a != nil && b != nil && *a != *b }

func valuesDiffer(a, b Value) bool {
	sorted := func(s []string) []string { return slices.Sorted(slices.Values(s)) }
	return differ(a.Method, b.Method) || differ(a.Path, b.Path) || differ(a.Location, b.Location) ||
		differ(a.Name, b.Name) || differ(a.Type, b.Type) || differ(a.Rule, b.Rule) ||
		differ(a.Condition, b.Condition) || differ(a.Status, b.Status) || differ(a.Schema, b.Schema) ||
		differ(a.From, b.From) || differ(a.To, b.To) || differ(a.Scheme, b.Scheme) ||
		differBool(a.Required, b.Required) || differBool(a.Nullable, b.Nullable) ||
		(len(a.Args) > 0 && len(b.Args) > 0 && !maps.Equal(a.Args, b.Args)) ||
		(len(a.Enum) > 0 && len(b.Enum) > 0 && !slices.Equal(sorted(a.Enum), sorted(b.Enum)))
}

// LinkConflicts fills Conflicts of the facts that Disagree, in both directions.
// Each trace group holds the ids of the facts concluded by traces of one gap.
// Links already present are kept when both facts exist. The facts are changed
// in place; their ids must be unique.
func LinkConflicts(facts []Fact, traceGroups ...[]string) {
	index := make(map[string]int, len(facts))
	for i, f := range facts {
		index[f.ID] = i
	}
	links := make([]map[string]bool, len(facts))
	link := func(i, j int) {
		if i == j {
			return
		}
		for _, pair := range [][2]int{{i, j}, {j, i}} {
			if links[pair[0]] == nil {
				links[pair[0]] = map[string]bool{}
			}
			links[pair[0]][facts[pair[1]].ID] = true
		}
	}

	statements := map[string][]int{}
	for i, f := range facts {
		for _, id := range f.Conflicts {
			if j, ok := index[id]; ok {
				link(i, j)
			}
		}
		key := statement(f)
		for _, j := range statements[key] {
			if Disagree(f, facts[j]) {
				link(i, j)
			}
		}
		statements[key] = append(statements[key], i)
	}
	for _, group := range traceGroups {
		for n, id := range group {
			for _, other := range group[n+1:] {
				i, ok := index[id]
				j, found := index[other]
				if ok && found && conclusionsDisagree(facts[i], facts[j]) {
					link(i, j)
				}
			}
		}
	}
	for i := range facts {
		facts[i].Conflicts = slices.Sorted(maps.Keys(links[i]))
	}
}
