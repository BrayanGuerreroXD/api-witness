package nestjs

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// chained has a handler that reaches x() through seven calls, and then, when
// direct says so, by itself. y(), which x calls, throws.
func chained(direct bool) string {
	var methods strings.Builder
	for i := 1; i < 7; i++ {
		fmt.Fprintf(&methods, "  a%d() { this.a%d(); }\n", i, i+1)
	}
	second := ""
	if direct {
		second = "this.x();"
	}
	return `import { Controller, Get, NotFoundException } from '@nestjs/common';
@Controller('x')
export class XController {
  @Get()
  read() { this.a1(); ` + second + ` }
` + methods.String() + `  a7() { this.x(); }
  x() { this.y(); }
  y() { this.z(); }
  z() { throw new NotFoundException(); }
}`
}

func TestAC_RD_12_ADepthLimitIsNeverSilent(t *testing.T) {
	for _, direct := range []bool{false, true} {
		out := readProject(t, map[string]string{
			"src/main.ts":         mainFile(""),
			"src/app.module.ts":   moduleFile("import { XController } from './x.controller';", "XController", ""),
			"src/x.controller.ts": chained(direct),
		})
		found := slices.ContainsFunc(out.Facts, func(f knowledge.Fact) bool {
			return f.Kind == knowledge.KindOutcome && f.Value.Status == 404
		})
		limited := slices.ContainsFunc(out.Gaps, func(g knowledge.Gap) bool { return g.Reason == knowledge.GapLimitReached })
		if found != direct || limited == direct {
			t.Errorf("called directly too: %v; outcome %v, limit gap %v", direct, found, limited)
		}
	}
}
