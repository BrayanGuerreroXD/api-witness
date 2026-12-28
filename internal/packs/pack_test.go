package packs

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/project"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

type fake struct {
	name     string
	detected []knowledge.Framework
	found    knowledge.Extraction
	err      error
}

func (f fake) Name() string               { return f.name }
func (f fake) Capabilities() []Capability { return nil }
func (f fake) Rules() []Rule              { return nil }

func (f fake) Detect(context.Context, *reader.Index) ([]knowledge.Framework, error) {
	return f.detected, nil
}

func (f fake) Extract(context.Context, *reader.Index, []knowledge.Framework) (knowledge.Extraction, error) {
	return f.found, f.err
}

func index(t *testing.T) *reader.Index {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{"A.java": "class A {\n int = ;\n}\n", "B.java": "class B {}\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	root, err := project.NewRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	ix, err := reader.Build(context.Background(), root, reader.Options{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return ix
}

func ref(path string, line int) knowledge.SourceRef {
	return knowledge.SourceRef{Path: path, StartLine: line, EndLine: line, Symbol: "s", Hash: "h"}
}

func source(path string, line int) knowledge.Evidence {
	r := ref(path, line)
	return knowledge.Evidence{Type: knowledge.EvidenceSource, Source: &r}
}

func constraint(limit string, evidence ...knowledge.Evidence) knowledge.Fact {
	value := knowledge.Value{Rule: "max", Args: map[string]string{"value": limit}}
	return knowledge.Fact{
		ID:   knowledge.FactID(knowledge.KindConstraint, "", "User.name", value),
		Kind: knowledge.KindConstraint, Subject: "User.name", Value: value, Evidence: evidence,
	}
}

func analyze(t *testing.T, idx *reader.Index, facts ...knowledge.Fact) knowledge.Extraction {
	t.Helper()
	var r Registry
	fws := []knowledge.Framework{{Name: "demo"}}
	if err := r.Register(fake{name: "demo", detected: fws, found: knowledge.Extraction{Frameworks: fws, Facts: facts}}); err != nil {
		t.Fatal(err)
	}
	out, err := r.Analyze(context.Background(), idx)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestAC_RD_4_AnalysisIsByteIdentical(t *testing.T) {
	facts := []knowledge.Fact{
		constraint("9", source("B.java", 1)), constraint("5", source("A.java", 3)),
		constraint("5", source("A.java", 2)), constraint("7", source("A.java", 1)),
	}
	encode := func(e knowledge.Extraction) string {
		data, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	first := encode(analyze(t, index(t), facts...))
	slices.Reverse(facts)
	if second := encode(analyze(t, index(t), facts...)); first != second {
		t.Errorf("results differ:\n%s\n%s", first, second)
	}
}

func TestAnalyzeMergesDuplicateIDs(t *testing.T) {
	out := analyze(t, index(t),
		constraint("9", source("B.java", 1)),
		constraint("5", source("A.java", 3)),
		constraint("5", source("A.java", 2)),
		constraint("5", source("A.java", 2)),
		constraint("7", source("A.java", 1)),
	)
	want := []string{"constraint:User.name:max", "constraint:User.name:max~2", "constraint:User.name:max~3"}
	var ids, limits []string
	for _, f := range out.Facts {
		ids, limits = append(ids, f.ID), append(limits, f.Value.Args["value"])
	}
	if !slices.Equal(ids, want) || !slices.Equal(limits, []string{"7", "5", "9"}) {
		t.Fatalf("ids = %v, limits = %v", ids, limits)
	}
	merged := out.Facts[1]
	if merged.Origin() != knowledge.OriginDeclared || len(merged.Evidence) != 1 ||
		!slices.Equal(merged.Evidence[0].Parts, []knowledge.SourceRef{ref("A.java", 3)}) ||
		*merged.Evidence[0].Source != ref("A.java", 2) {
		t.Errorf("merged = %+v", merged)
	}
	if len(out.Frameworks) != 1 || len(out.Gaps) != 1 || out.Gaps[0].Reason != knowledge.GapParseError {
		t.Errorf("frameworks = %v, gaps = %v", out.Frameworks, out.Gaps)
	}
}

func TestMergeKeepsTheOrigin(t *testing.T) {
	rule := knowledge.Evidence{Type: knowledge.EvidenceRule, Rule: &knowledge.RuleRef{ID: "r", Framework: "demo"}}
	chain := constraint("5", source("A.java", 1), source("A.java", 2))
	tests := []struct {
		name  string
		facts []knowledge.Fact
		want  knowledge.Origin
	}{
		{"chain and declaration", []knowledge.Fact{chain, constraint("5", source("B.java", 1))}, knowledge.OriginDeclared},
		{"two equal chains", []knowledge.Fact{chain, chain}, knowledge.OriginDerived},
		{"rule and declaration", []knowledge.Fact{constraint("5", rule), constraint("5", source("B.java", 1))}, knowledge.OriginDeclared},
		{"one rule twice", []knowledge.Fact{constraint("5", rule), constraint("5", rule)}, knowledge.OriginFrameworkRule},
	}
	for _, tt := range tests {
		got, err := mergeFacts(tt.facts)
		if err != nil || len(got) != 1 || got[0].Origin() != tt.want {
			t.Errorf("%s: %+v, %v", tt.name, got, err)
		}
	}
}

// broken is a pack that panics while it detects or extracts.
type broken struct {
	fake
	detecting bool
}

func (b broken) Detect(ctx context.Context, idx *reader.Index) ([]knowledge.Framework, error) {
	if b.detecting {
		panic("boom")
	}
	return b.fake.Detect(ctx, idx)
}

func (broken) Extract(context.Context, *reader.Index, []knowledge.Framework) (knowledge.Extraction, error) {
	panic("boom")
}

func TestAnalyzeKeepsTheRestAfterAFailure(t *testing.T) {
	fws := []knowledge.Framework{{Name: "demo", Module: "api"}}
	good := fake{name: "good", detected: fws, found: knowledge.Extraction{Facts: []knowledge.Fact{
		constraint("5", source("A.java", 1)),
	}}}
	tests := []struct {
		name            string
		pack            Pack
		symbol, message string
	}{
		{"pack error", fake{name: "p", detected: fws, err: errors.New("boom")}, "p:api", "boom"},
		{"panic while extracting", broken{fake: fake{name: "p", detected: fws}}, "p:api", "panic: boom"},
		{"panic while detecting", broken{fake: fake{name: "p"}, detecting: true}, "p", "panic: boom"},
		{"invalid fact", fake{name: "p", detected: fws, found: knowledge.Extraction{Facts: []knowledge.Fact{
			{ID: "constraint:User.age:max", Kind: knowledge.KindConstraint},
		}}}, "constraint:User.age:max", "evidence is required"},
	}
	idx := index(t)
	for _, tt := range tests {
		var r Registry
		for _, p := range []Pack{good, tt.pack} {
			if err := r.Register(p); err != nil {
				t.Fatal(err)
			}
		}
		out, err := r.Analyze(context.Background(), idx)
		if err != nil || len(out.Facts) != 1 {
			t.Fatalf("%s: facts = %+v, %v", tt.name, out.Facts, err)
		}
		found := slices.ContainsFunc(out.Gaps, func(g knowledge.Gap) bool {
			return g.Reason == knowledge.GapUnsupportedSyntax && g.Symbol == tt.symbol && strings.Contains(g.Message, tt.message)
		})
		if !found {
			t.Errorf("%s: gaps = %+v", tt.name, out.Gaps)
		}
	}
}

func TestAnalyzeStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var r Registry
	_ = r.Register(fake{name: "p"})
	if _, err := r.Analyze(ctx, index(t)); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled: %v", err)
	}
}

func TestRegister(t *testing.T) {
	var r Registry
	for _, name := range []string{"b", "a"} {
		if err := r.Register(fake{name: name}); err != nil {
			t.Fatal(err)
		}
	}
	if r.Register(fake{name: "a"}) == nil || r.Register(fake{}) == nil {
		t.Error("a duplicate or unnamed pack was accepted")
	}
	if all := r.All(); len(all) != 2 || all[0].Name() != "a" {
		t.Errorf("All = %v", all)
	}
}

type speaking struct {
	fake
	languages []syntax.Language
}

func (s speaking) Languages() []syntax.Language { return s.languages }

func TestLanguages(t *testing.T) {
	var r Registry
	if r.Languages() != nil {
		t.Error("no pack means every language")
	}
	for _, p := range []Pack{
		speaking{fake{name: "a"}, []syntax.Language{syntax.Python, syntax.Java}},
		speaking{fake{name: "b"}, []syntax.Language{syntax.Java}},
	} {
		if err := r.Register(p); err != nil {
			t.Fatal(err)
		}
	}
	if got := r.Languages(); !slices.Equal(got, []syntax.Language{syntax.Java, syntax.Python}) {
		t.Errorf("Languages = %v", got)
	}
	if err := r.Register(fake{name: "c"}); err != nil {
		t.Fatal(err)
	}
	if r.Languages() != nil {
		t.Error("a pack that does not say needs every language")
	}
}
