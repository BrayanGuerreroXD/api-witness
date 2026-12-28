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
	tests := []struct {
		name   string
		a, b   Fact
		groups bool
		want   bool
	}{
		{"two statuses", outcome(ConditionSuccess, 200), outcome(ConditionSuccess, 201), false, true},
		{"different conditions", outcome(ConditionSuccess, 200), outcome(ConditionConflict, 409), false, false},
		{"required against optional", field("a", &yes, ""), field("b", &no, ""), false, true},
		{"different type", field("a", nil, "string"), field("b", nil, "integer"), false, true},
		{"detail stated once", field("a", &yes, "string"), field("b", nil, "string"), false, false},
		{"two calls", call("B"), call("C"), false, false},
		{"two traces, two targets", call("B"), call("C"), true, true},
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
