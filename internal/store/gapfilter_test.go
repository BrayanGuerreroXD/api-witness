package store

import (
	"context"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

func TestGapsOfAnOperationIncludeThoseThatBlockIt(t *testing.T) {
	db := openTest(t)
	gap := func(symbol, operation string, blocks ...string) knowledge.Gap {
		return knowledge.Gap{ID: "gap-" + symbol, Reason: knowledge.GapDynamicRoute, Symbol: symbol,
			Message: "m", Operation: operation, Blocks: blocks}
	}
	extraction := knowledge.Extraction{Gaps: []knowledge.Gap{
		gap("own", op, op),
		gap("shared", "", "GET /a", op),
		gap("other", "GET /a", "GET /a"),
		gap("none", ""),
	}}
	if err := db.SaveExtraction(context.Background(), Analysis{Extraction: extraction}, sources{}); err != nil {
		t.Fatal(err)
	}
	found, total, err := db.Gaps(context.Background(), GapFilter{Operation: op})
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(found) != 2 || found[0].Symbol != "own" || found[1].Symbol != "shared" {
		t.Errorf("got %d gaps: %+v", total, found)
	}
}
