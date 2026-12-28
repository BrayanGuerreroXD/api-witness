package contract

import (
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// OperationCounts says how many operations each side has.
type OperationCounts struct {
	Both           int `json:"both"`
	OnlyInCode     int `json:"only_in_code"`
	OnlyInContract int `json:"only_in_contract"`
}

// MatchedFacts counts the matches that are not operations.
func (r Report) MatchedFacts() int {
	n := 0
	for _, m := range r.Matched {
		if m.Code.Kind != knowledge.KindOperation {
			n++
		}
	}
	return n
}

func (c *comparison) count(r Report) OperationCounts {
	operations := func(entries []Entry) int {
		return len(slices.DeleteFunc(slices.Clone(entries), func(e Entry) bool {
			return e.Fact.Kind != knowledge.KindOperation
		}))
	}
	return OperationCounts{Both: len(c.shared), OnlyInCode: operations(r.OnlyInCode),
		OnlyInContract: operations(r.OnlyInContract)}
}
