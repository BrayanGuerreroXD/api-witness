package knowledge

import (
	"slices"
	"strings"
	"testing"
)

// fakeSources maps a path to its text and "path#symbol" to line ranges.
type fakeSources struct {
	files   map[string]string
	symbols map[string][][2]int
}

func (s fakeSources) Lines(path string, start, end int) (string, bool) {
	lines := strings.Split(s.files[path], "\n")
	if start < 1 || end < start || end > len(lines) {
		return "", false
	}
	return strings.Join(lines[start-1:end], "\n"), true
}

func (s fakeSources) Symbol(path, symbol string) []Snippet {
	var found []Snippet
	for _, r := range s.symbols[path+"#"+symbol] {
		text, _ := s.Lines(path, r[0], r[1])
		found = append(found, Snippet{StartLine: r[0], EndLine: r[1], Text: text})
	}
	return found
}

func cite(path, symbol string, start int, text string) SourceRef {
	return SourceRef{Path: path, Symbol: symbol, StartLine: start,
		EndLine: start + strings.Count(text, "\n"), Hash: HashSnippet(text)}
}

func TestAC_KM_3_LocateFollowsMovedCodeAndDetectsChanges(t *testing.T) {
	ref := cite("A.java", "A.name", 2, "  @NotBlank\n  String name;")
	tests := []struct {
		name, file string
		symbols    [][2]int
		start      int // 0 means stale
	}{
		{"unchanged", "class A {\n  @NotBlank\n  String name;\n}", [][2]int{{2, 3}}, 2},
		{"lines added above", "// a\n// b\nclass A {\n  @NotBlank\n  String name;\n}", [][2]int{{4, 5}}, 4},
		{"changed", "class A {\n  @NotNull\n  String name;\n}", [][2]int{{2, 3}}, 0},
		{"moved without symbol index", "// a\nclass A {\n  @NotBlank\n  String name;\n}", nil, 0},
		{"no symbol, same lines", "class A {\n  @NotBlank\n  String name;\n}", nil, 2},
		{"same text in another symbol",
			"class A {\n  @NotBlank\n  String name;\n  int name2;\n}", [][2]int{{4, 4}}, 0},
		{"nearest of two declarations",
			"  @NotBlank\n  String name;\n\n  @NotBlank\n  String name;", [][2]int{{1, 2}, {4, 5}}, 1},
		{"file gone", "", nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sources := fakeSources{map[string]string{"A.java": tt.file}, map[string][][2]int{"A.java#A.name": tt.symbols}}
			got, ok := Locate(ref, sources)
			if ok != (tt.start != 0) {
				t.Fatalf("fresh = %v", ok)
			}
			if ok && (got.StartLine != tt.start || got.EndLine != tt.start+1) {
				t.Fatalf("lines %d-%d, want start %d", got.StartLine, got.EndLine, tt.start)
			}
		})
	}
}

func TestAC_KM_3_RefreshMarksExactlyTheFactsCitingAChange(t *testing.T) {
	sources := fakeSources{files: map[string]string{"a": "new\nkept\nchanged"}, symbols: map[string][][2]int{"a#s": {{1, 3}}}}
	kept, gone := cite("a", "s", 1, "kept"), cite("a", "s", 2, "old")
	tests := []struct {
		name  string
		e     Evidence
		stale bool
	}{
		{"source", Evidence{Type: EvidenceSource, Source: &kept}, false},
		{"changed source", Evidence{Type: EvidenceSource, Source: &gone}, true},
		{"changed part", Evidence{Type: EvidenceSource, Source: &kept, Parts: []SourceRef{gone}}, true},
		{"rule trigger", Evidence{Type: EvidenceRule, Rule: &RuleRef{Trigger: gone}}, true},
		{"rule without trigger", Evidence{Type: EvidenceRule, Rule: &RuleRef{}}, false},
		{"trace", Evidence{Type: EvidenceTrace, Trace: &TraceRef{Citations: []SourceRef{kept, gone}}}, true},
	}
	for _, tt := range tests {
		f := Fact{ID: "outcome:x", Evidence: []Evidence{tt.e}}
		before := slices.Clone(f.Evidence)
		got := Refresh(f, sources)
		if got.Stale != tt.stale || got.ID != f.ID {
			t.Errorf("%s: stale = %v, id %q", tt.name, got.Stale, got.ID)
		}
		if kept.StartLine != 1 || (before[0].Source != nil && before[0].Source.StartLine != f.Evidence[0].Source.StartLine) {
			t.Errorf("%s: input was modified", tt.name)
		}
		if got.Evidence[0].Source != nil && !tt.stale && got.Evidence[0].Source.StartLine != 2 {
			t.Errorf("%s: line not updated", tt.name)
		}
	}
}
