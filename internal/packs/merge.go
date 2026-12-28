package packs

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// keyed is a fact with what is needed to order it.
type keyed struct {
	fact knowledge.Fact
	at   knowledge.SourceRef // where it is stated
	json string
}

// mergeFacts gives every fact a unique id, since FactID leaves out constraint
// arguments. The result does not depend on the order of the input.
//
// Facts with one id and an equal value are one fact: their evidence is joined
// without equal records, and a declared fact stays declared, because the other
// statements of it become Parts of its source record. Facts with one id and
// different values are all kept; in order of path and line, the second gets
// "~2", the third "~3".
func mergeFacts(facts []knowledge.Fact) ([]knowledge.Fact, error) {
	all := make([]keyed, 0, len(facts))
	for _, f := range facts {
		data, err := json.Marshal(f)
		if err != nil {
			return nil, fmt.Errorf("merge fact %q: %w", f.ID, err)
		}
		all = append(all, keyed{fact: f, at: location(f), json: string(data)})
	}
	slices.SortFunc(all, func(a, b keyed) int {
		return cmp.Or(cmp.Compare(a.fact.ID, b.fact.ID), cmp.Compare(a.at.Path, b.at.Path),
			cmp.Compare(a.at.StartLine, b.at.StartLine), cmp.Compare(a.at.EndLine, b.at.EndLine),
			cmp.Compare(a.json, b.json))
	})
	var out []knowledge.Fact
	for start := 0; start < len(all); {
		end := start + 1
		for end < len(all) && all[end].fact.ID == all[start].fact.ID {
			end++
		}
		var groups [][]knowledge.Fact // one per value, in order of first statement
		for _, k := range all[start:end] {
			i := slices.IndexFunc(groups, func(g []knowledge.Fact) bool { return sameStatement(g[0], k.fact) })
			if i < 0 {
				groups = append(groups, nil)
				i = len(groups) - 1
			}
			groups[i] = append(groups[i], k.fact)
		}
		for i, g := range groups {
			f := join(g)
			if i > 0 {
				f.ID += "~" + strconv.Itoa(i+1)
			}
			out = append(out, f)
		}
		start = end
	}
	return out, nil
}

// location returns the first place that states a fact.
func location(f knowledge.Fact) knowledge.SourceRef {
	for _, e := range f.Evidence {
		if e.Source != nil {
			return *e.Source
		}
	}
	for _, e := range f.Evidence {
		switch {
		case e.Rule != nil:
			return e.Rule.Trigger
		case e.Contract != nil:
			return knowledge.SourceRef{Path: e.Contract.Path}
		}
	}
	return knowledge.SourceRef{}
}

func sameJSON[T any](a, b T) bool {
	x, errA := json.Marshal(a)
	y, errB := json.Marshal(b)
	return errA == nil && errB == nil && string(x) == string(y)
}

func sameStatement(a, b knowledge.Fact) bool {
	return a.Kind == b.Kind && a.Operation == b.Operation && a.Subject == b.Subject && sameJSON(a.Value, b.Value)
}

// join merges facts that say the same thing, given in order of location.
func join(group []knowledge.Fact) knowledge.Fact {
	if len(group) == 1 {
		return group[0]
	}
	// The first declared statement leads, so that its source record stays.
	lead := max(0, slices.IndexFunc(group, func(f knowledge.Fact) bool { return f.Origin() == knowledge.OriginDeclared }))
	declared := group[lead].Origin() == knowledge.OriginDeclared
	ordered := append([]knowledge.Fact{group[lead]}, slices.Delete(slices.Clone(group), lead, lead+1)...)

	out := ordered[0]
	var evidence []knowledge.Evidence
	for _, f := range ordered {
		if out.ProposedBy == "" {
			out.ProposedBy = f.ProposedBy
		}
		if out.Observation == nil {
			out.Observation = f.Observation
		}
		out.Stale = out.Stale || f.Stale
		for _, e := range f.Evidence {
			if !slices.ContainsFunc(evidence, func(have knowledge.Evidence) bool { return sameJSON(have, e) }) {
				evidence = append(evidence, e)
			}
		}
	}
	var conflicts []string
	for _, f := range ordered {
		conflicts = append(conflicts, f.Conflicts...)
	}
	slices.Sort(conflicts)
	out.Conflicts = slices.Compact(conflicts)
	out.Evidence = evidence
	// Two or more source records form a chain and make a fact derived.
	// Independent declarations must not, so they become parts of the first.
	if declared {
		out.Evidence = foldSources(evidence)
	}
	return out
}

// foldSources keeps the first source record and moves the places of the others
// into its Parts.
func foldSources(evidence []knowledge.Evidence) []knowledge.Evidence {
	var out []knowledge.Evidence
	first := -1
	for _, e := range evidence {
		if e.Type != knowledge.EvidenceSource || e.Source == nil {
			out = append(out, e)
			continue
		}
		if first < 0 {
			first = len(out)
			e.Parts = slices.Clone(e.Parts)
			out = append(out, e)
			continue
		}
		record := &out[first]
		for _, place := range append([]knowledge.SourceRef{*e.Source}, e.Parts...) {
			if place != *record.Source && !slices.Contains(record.Parts, place) {
				record.Parts = append(record.Parts, place)
			}
		}
	}
	return out
}
