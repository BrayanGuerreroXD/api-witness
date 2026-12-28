package fastapi

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// assumption is something taken to hold that the source cannot settle. One gap
// lists the operations that depend on it.
type assumption struct {
	gap        knowledge.Gap
	file       string
	operations map[string]bool
}

func (a *analysis) assume(key, operation string, g knowledge.Gap, file string) {
	have, ok := a.assumptions[key]
	if !ok {
		have = &assumption{gap: g, file: file, operations: map[string]bool{}}
		a.assumptions[key] = have
	}
	have.operations[operation] = true
}

func (a *analysis) assumeSettings(operation string, used []setting) {
	for _, u := range used {
		a.assume("setting:"+u.symbol+"@"+u.def.Path, operation, knowledge.Gap{
			Reason: knowledge.GapDynamicRoute, Symbol: u.symbol,
			Message: fmt.Sprintf("The environment can change this setting; its default %q was assumed.", u.value),
			Source:  a.ix.Ref(u.file, u.node, u.symbol),
		}, u.file)
	}
}

// assumeConditions reports registrations that happen only under a condition.
func (a *analysis) assumeConditions(operation string, conditions []condition) {
	for _, c := range conditions {
		text := strings.Join(strings.Fields(c.node.Text()), " ")
		a.assume("condition:"+c.file+":"+text, operation, knowledge.Gap{
			Reason: knowledge.GapDynamicRoute, Symbol: text,
			Message: "These routes are registered only under this condition; they are listed as if it held.",
			Source:  a.ix.Ref(c.file, c.node, text),
		}, c.file)
	}
}

func (a *analysis) assumptionGaps() {
	for _, key := range slices.Sorted(maps.Keys(a.assumptions)) {
		x := a.assumptions[key]
		x.gap.Blocks = slices.Sorted(maps.Keys(x.operations))
		a.current = ""
		if len(x.gap.Blocks) == 1 {
			a.current = x.gap.Blocks[0]
		}
		a.addGap(x.gap, x.file)
	}
	a.current = ""
}
