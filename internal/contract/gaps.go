package contract

import (
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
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
	}
	return false
}

// loose returns the gaps that can hide a route and touch no statement of the
// report, when the contract states something the code does not.
func loose(gaps []knowledge.Gap, r Report) []knowledge.Gap {
	if len(r.OnlyInContract) == 0 {
		return nil
	}
	shown := map[string]bool{}
	for _, e := range slices.Concat(r.OnlyInCode, r.OnlyInContract) {
		for _, g := range e.Gaps {
			shown[g.ID] = true
		}
	}
	for _, d := range r.Different {
		for _, g := range d.Gaps {
			shown[g.ID] = true
		}
	}
	return slices.DeleteFunc(slices.Clone(gaps), func(g knowledge.Gap) bool {
		hides := g.Reason == knowledge.GapGeneratedCode || g.Reason == knowledge.GapDynamicRoute ||
			g.Reason == knowledge.GapParseError || g.Reason == knowledge.GapLimitReached
		return shown[g.ID] || g.Operation != "" || !hides
	})
}
