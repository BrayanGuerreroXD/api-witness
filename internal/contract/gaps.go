package contract

import (
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// near returns the gaps that touch a difference (OA-5): the reader may have
// missed something there.
func (c *comparison) near(facts ...knowledge.Fact) []knowledge.Gap {
	var out []knowledge.Gap
	for _, gap := range c.gaps {
		if slices.ContainsFunc(facts, func(f knowledge.Fact) bool { return touches(gap, f) }) {
			out = append(out, gap)
		}
	}
	return out
}

func touches(gap knowledge.Gap, f knowledge.Fact) bool {
	if gap.Operation != "" && gap.Operation == f.Operation || slices.Contains(gap.Blocks, f.ID) {
		return true
	}
	switch f.Kind {
	case knowledge.KindSchemaField, knowledge.KindConstraint:
		return gap.Symbol != "" && (f.Subject == gap.Symbol || strings.HasPrefix(f.Subject, gap.Symbol+"."))
	case knowledge.KindOperation:
		// A route that was not read has no operation to carry its gap.
		return gap.Operation == "" && f.ID != "" && strings.HasSuffix(f.ID, idSuffix) &&
			(gap.Reason == knowledge.GapGeneratedCode || gap.Reason == knowledge.GapDynamicRoute ||
				gap.Reason == knowledge.GapParseError || gap.Reason == knowledge.GapLimitReached)
	}
	return false
}
