package fastapi

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// chained has a handler that reaches x() through seven calls, and then, when
// direct says so, by itself. The function x calls, after two more, raises.
func chained(direct bool) string {
	var code strings.Builder
	code.WriteString("from fastapi import FastAPI, HTTPException\n\napp = FastAPI()\n\n")
	for i := 1; i < 7; i++ {
		fmt.Fprintf(&code, "def a%d():\n    a%d()\n\n", i, i+1)
	}
	second := ""
	if direct {
		second = "    x()\n"
	}
	code.WriteString("def a7():\n    x()\n\ndef x():\n    y()\n\ndef y():\n    z()\n\n" +
		"def z():\n    raise HTTPException(status_code=404)\n\n@app.get(\"/x\")\ndef read():\n    a1()\n" + second)
	return code.String()
}

func TestAC_RD_12_ADepthLimitIsNeverSilent(t *testing.T) {
	for _, direct := range []bool{false, true} {
		out := projectOf(t, map[string]string{"requirements.txt": "fastapi==0.115.0\n", "main.py": chained(direct)})
		found := slices.ContainsFunc(out.Facts, func(f knowledge.Fact) bool {
			return f.Kind == knowledge.KindOutcome && f.Value.Status == 404
		})
		limited := slices.ContainsFunc(out.Gaps, func(g knowledge.Gap) bool { return g.Reason == knowledge.GapLimitReached })
		if found != direct || limited == direct {
			t.Errorf("called directly too: %v; outcome %v, limit gap %v", direct, found, limited)
		}
	}
}
