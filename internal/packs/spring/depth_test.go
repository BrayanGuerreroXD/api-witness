package spring

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// chained has a handler that reaches x() through seven calls, and then, when
// direct says so, by itself. The method x calls, after two more, throws.
func chained(direct bool) string {
	var methods strings.Builder
	for i := 1; i < 7; i++ {
		fmt.Fprintf(&methods, "    void a%d() { a%d(); }\n", i, i+1)
	}
	second := ""
	if direct {
		second = "x();"
	}
	return `package deep;
import org.springframework.web.bind.annotation.*;
import org.springframework.web.server.ResponseStatusException;
import org.springframework.http.HttpStatus;
@RestController
class DeepController {
    @GetMapping("/x")
    String read() { a1(); ` + second + ` return "ok"; }
` + methods.String() + `    void a7() { x(); }
    void x() { y(); }
    void y() { z(); }
    void z() { throw new ResponseStatusException(HttpStatus.NOT_FOUND); }
}
`
}

func TestAC_RD_12_ADepthLimitIsNeverSilent(t *testing.T) {
	for _, direct := range []bool{false, true} {
		out, err := Pack{}.Extract(t.Context(), index(t, map[string]string{
			"src/main/java/deep/DeepController.java": chained(direct),
		}), nil)
		if err != nil {
			t.Fatal(err)
		}
		found := slices.ContainsFunc(out.Facts, func(f knowledge.Fact) bool {
			return f.Kind == knowledge.KindOutcome && f.Value.Status == 404
		})
		limited := slices.ContainsFunc(out.Gaps, func(g knowledge.Gap) bool { return g.Reason == knowledge.GapLimitReached })
		if found != direct || limited == direct {
			t.Errorf("called directly too: %v; outcome %v, limit gap %v", direct, found, limited)
		}
	}
}
