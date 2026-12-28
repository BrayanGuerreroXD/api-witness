package nestjs

import (
	"slices"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// Two methods that call each other: whatever is entered first, both
// exceptions are read.
func TestAC_RD_12_MutualRecursionLosesNoException(t *testing.T) {
	for _, order := range [][2]string{{"ping", "pong"}, {"pong", "ping"}} {
		out := readProject(t, map[string]string{
			"src/main.ts":       mainFile(""),
			"src/app.module.ts": moduleFile("import { XController } from './x.controller';", "XController", ""),
			"src/x.controller.ts": `import { Controller, Get, ConflictException, NotFoundException } from '@nestjs/common';
@Controller('x')
export class XController {
  @Get()
  read() {
    try { this.` + order[0] + `(); } catch (e) {}
    this.` + order[1] + `();
  }
  ping() { this.pong(); throw new NotFoundException(); }
  pong() { this.ping(); throw new ConflictException(); }
}`,
		})
		var statuses []int
		for _, f := range out.Facts {
			if f.Kind == knowledge.KindOutcome {
				statuses = append(statuses, f.Value.Status)
			}
		}
		for _, want := range []int{404, 409} {
			if !slices.Contains(statuses, want) {
				t.Errorf("%s caught, then %s: no outcome %d in %v", order[0], order[1], want, statuses)
			}
		}
	}
}
