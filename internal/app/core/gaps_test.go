package core

import (
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// A gap that blocks several operations names none; each of them still has it.
func TestSharedGapsBelongToEveryOperationTheyBlock(t *testing.T) {
	declare := func(method, path string) knowledge.Fact {
		return knowledge.Fact{Kind: knowledge.KindOperation, Value: knowledge.Value{Method: method, Path: path}}
	}
	facts := []knowledge.Fact{declare("GET", "/a"), declare("GET", "/b"), declare("GET", "/c")}
	gaps := []knowledge.Gap{
		{ID: "shared", Blocks: []string{"GET /a", "GET /b"}},
		{ID: "own", Operation: "GET /a", Blocks: []string{"GET /a"}},
		{ID: "named", Operation: "GET /b"},
	}
	want := map[string]int{"GET /a": 2, "GET /b": 2, "GET /c": 0}
	for _, row := range summaries(facts, gaps) {
		if row.Gaps != want[row.ID] {
			t.Errorf("%s has %d gaps, want %d", row.ID, row.Gaps, want[row.ID])
		}
	}
	if !affects(gaps[0], "get /b") || affects(gaps[0], "GET /c") {
		t.Error("affects does not follow blocks")
	}
}
