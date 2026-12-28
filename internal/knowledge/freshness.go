package knowledge

import (
	"slices"
	"strings"
)

// Snippet is a range of a project file with its current text. Lines start at 1
// and are inclusive.
type Snippet struct {
	StartLine int
	EndLine   int
	Text      string
}

// SnippetLookup reads the current sources of a project.
type SnippetLookup interface {
	// Symbol returns the declarations of symbol in the file at path, one per
	// declaration. A range includes the annotations or decorators of the
	// declaration.
	Symbol(path, symbol string) []Snippet
	// Lines returns the text of lines start to end of the file at path, and
	// false when the file has no such lines.
	Lines(path string, start, end int) (string, bool)
}

// Locate finds the cited snippet in the current sources (KM-9). It searches the
// declarations of the symbol first, so that moved code stays fresh, and reads
// the cited lines only when the symbol is not found. It returns the reference
// with its current line numbers, or the unchanged reference and false when the
// snippet is gone or changed.
func Locate(ref SourceRef, lookup SnippetLookup) (SourceRef, bool) {
	size := ref.EndLine - ref.StartLine + 1
	declarations := lookup.Symbol(ref.Path, ref.Symbol)
	if len(declarations) == 0 {
		text, ok := lookup.Lines(ref.Path, ref.StartLine, ref.EndLine)
		return ref, ok && HashSnippet(text) == ref.Hash
	}
	best := 0 // start of the matching window nearest to the cited one
	for _, d := range declarations {
		lines := strings.Split(d.Text, "\n")
		for i := 0; size > 0 && i+size <= len(lines); i++ {
			if HashSnippet(strings.Join(lines[i:i+size], "\n")) != ref.Hash {
				continue
			}
			start := d.StartLine + i
			if best == 0 || distance(start, ref.StartLine) < distance(best, ref.StartLine) {
				best = start
			}
		}
	}
	if best == 0 {
		return ref, false
	}
	ref.StartLine, ref.EndLine = best, best+size-1
	return ref, true
}

func distance(a, b int) int { return max(a-b, b-a) }

// Refresh checks every snippet a fact cites. It returns a copy of the fact with
// the line numbers of moved snippets updated, and with Stale set when any
// snippet no longer matches. The fact given is not modified.
func Refresh(f Fact, lookup SnippetLookup) Fact {
	stale := false
	check := func(ref *SourceRef) {
		found, ok := Locate(*ref, lookup)
		*ref = found
		stale = stale || !ok
	}
	f.Evidence = slices.Clone(f.Evidence)
	for i := range f.Evidence {
		e := &f.Evidence[i]
		if e.Source != nil {
			source := *e.Source
			check(&source)
			e.Source = &source
		}
		e.Parts = slices.Clone(e.Parts)
		for j := range e.Parts {
			check(&e.Parts[j])
		}
		if e.Rule != nil && e.Rule.Trigger != (SourceRef{}) {
			rule := *e.Rule
			check(&rule.Trigger)
			e.Rule = &rule
		}
		if e.Trace != nil {
			trace := *e.Trace
			trace.Citations = slices.Clone(trace.Citations)
			for j := range trace.Citations {
				check(&trace.Citations[j])
			}
			e.Trace = &trace
		}
	}
	f.Stale = stale
	return f
}
