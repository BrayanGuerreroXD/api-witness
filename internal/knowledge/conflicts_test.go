package knowledge

import (
	"slices"
	"testing"
)

func outcome(condition Condition, status int) Fact {
	v := Value{Condition: condition, Status: status}
	return Fact{ID: FactID(KindOutcome, "POST /a", "", v), Kind: KindOutcome, Operation: "POST /a", Value: v}
}

func TestLinkConflicts(t *testing.T) {
	yes, no := true, false
	field := func(id string, required *bool, typ string) Fact {
		return Fact{ID: id, Kind: KindSchemaField, Subject: "A.name", Value: Value{Required: required, Type: typ}}
	}
	call := func(to string) Fact {
		return Fact{ID: "call:" + to, Kind: KindCall, Subject: "A.create", Value: Value{From: "A.create", To: to}}
	}
	from := func(kind EvidenceType, f Fact) Fact {
		f.Evidence = []Evidence{{Type: kind}}
		return f
	}
	contract := func(f Fact) Fact { return from(EvidenceContract, f) }
	source := func(f Fact) Fact { return from(EvidenceSource, f) }
	// from replaces the evidence, with adds to it.
	with := func(kind EvidenceType, f Fact) Fact {
		f.Evidence = append(f.Evidence, Evidence{Type: kind})
		return f
	}
	pattern := func(id, expr string) Fact {
		return source(Fact{ID: id, Kind: KindConstraint, Subject: "A.name",
			Value: Value{Rule: "pattern", Args: map[string]string{"regexp": expr}}})
	}
	tests := []struct {
		name   string
		a, b   Fact
		groups bool
		want   bool
	}{
		{"two statuses in the code", source(outcome(ConditionSuccess, 200)),
			source(outcome(ConditionSuccess, 201)), false, false},
		{"rule and source", source(outcome(ConditionSuccess, 200)),
			from(EvidenceRule, outcome(ConditionSuccess, 201)), false, false},
		{"contract against code", source(outcome(ConditionSuccess, 200)),
			contract(outcome(ConditionSuccess, 201)), false, true},
		{"trace against code", source(outcome(ConditionSuccess, 200)),
			from(EvidenceTrace, outcome(ConditionSuccess, 201)), false, true},
		{"code and trace against code", with(EvidenceTrace, source(outcome(ConditionSuccess, 200))),
			source(outcome(ConditionSuccess, 201)), false, false},
		{"two patterns in the code", pattern("x", "a"), pattern("x~2", "b"), false, false},
		{"different conditions", contract(outcome(ConditionSuccess, 200)),
			contract(outcome(ConditionConflict, 409)), false, false},
		{"required against optional", contract(field("a", &yes, "")), field("b", &no, ""), false, true},
		{"different type", field("a", nil, "string"), contract(field("b", nil, "integer")), false, true},
		{"detail stated once", contract(field("a", &yes, "string")), field("b", nil, "string"), false, false},
		{"two calls", call("B"), call("C"), false, false},
		{"two traces, two targets", call("B"), call("C"), true, true},
		{"two traces, both also in the code", with(EvidenceTrace, source(call("B"))),
			with(EvidenceTrace, source(call("C"))), true, false},
	}
	for _, tt := range tests {
		facts := []Fact{tt.a, tt.b}
		var groups [][]string
		if tt.groups {
			groups = append(groups, []string{tt.a.ID, tt.b.ID})
		}
		LinkConflicts(facts, groups...)
		linked := slices.Equal(facts[0].Conflicts, []string{tt.b.ID}) && slices.Equal(facts[1].Conflicts, []string{tt.a.ID})
		if linked != tt.want || (!tt.want && len(facts[0].Conflicts)+len(facts[1].Conflicts) != 0) {
			t.Errorf("%s: %v %v", tt.name, facts[0].Conflicts, facts[1].Conflicts)
		}
	}
}

func TestLinkConflictsKeepsExistingLinksToExistingFacts(t *testing.T) {
	facts := []Fact{{ID: "a", Conflicts: []string{"b", "gone"}}, {ID: "b"}}
	LinkConflicts(facts)
	if !slices.Equal(facts[0].Conflicts, []string{"b"}) || !slices.Equal(facts[1].Conflicts, []string{"a"}) {
		t.Fatalf("%v %v", facts[0].Conflicts, facts[1].Conflicts)
	}
}
