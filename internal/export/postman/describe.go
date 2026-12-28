package postman

import (
	"fmt"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

// describe lists the evidence behind the assertions of a step: file, lines and
// rule ids. It never includes source text.
func (b *builder) describe(step scenario.Step) string {
	var out []string
	seen := map[string]bool{}
	for _, a := range step.Assert {
		fact, ok := b.in.Facts.Fact(a.Evidence)
		if !ok || seen[fact.ID] {
			continue
		}
		seen[fact.ID] = true
		out = append(out, fmt.Sprintf("- %s (%s)", fact.ID, fact.Label()))
		for _, e := range fact.Evidence {
			out = append(out, records(e)...)
		}
	}
	if len(out) == 0 {
		return ""
	}
	return "Evidence\n\n" + strings.Join(out, "\n")
}

func records(e knowledge.Evidence) []string {
	var out []string
	add := func(format string, args ...any) { out = append(out, "  - "+fmt.Sprintf(format, args...)) }
	if e.Source != nil {
		for _, ref := range append([]knowledge.SourceRef{*e.Source}, e.Parts...) {
			add("%s", lines(ref))
		}
	}
	if e.Rule != nil {
		if e.Rule.Trigger.Path == "" {
			add("rule %s", e.Rule.ID)
		} else {
			add("rule %s, triggered at %s", e.Rule.ID, lines(e.Rule.Trigger))
		}
	}
	if e.Contract != nil {
		add("contract %s %s", e.Contract.Path, e.Contract.Pointer)
	}
	if e.Trace != nil {
		add("trace %s by %s", e.Trace.ID, e.Trace.Agent)
		for _, ref := range e.Trace.Citations {
			add("%s", lines(ref))
		}
	}
	return out
}

func lines(ref knowledge.SourceRef) string {
	if ref.EndLine > ref.StartLine {
		return fmt.Sprintf("%s lines %d-%d", ref.Path, ref.StartLine, ref.EndLine)
	}
	return fmt.Sprintf("%s line %d", ref.Path, ref.StartLine)
}
