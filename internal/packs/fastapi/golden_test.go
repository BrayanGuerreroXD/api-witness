package fastapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/packs"
	"github.com/BrayanGuerreroXD/api-witness/internal/project"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

var fixtures = filepath.Join("..", "..", "..", "testdata", "fastapi")

func fixtureNames(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(fixtures, "*", "expected.json"))
	if err != nil || len(files) < 4 {
		t.Fatalf("want at least 4 fixtures, got %v (%v)", files, err)
	}
	var out []string
	for _, f := range files {
		out = append(out, filepath.Base(filepath.Dir(f)))
	}
	return out
}

func analyze(t *testing.T, dir string) knowledge.Extraction {
	t.Helper()
	root, err := project.NewRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	ix, err := reader.Build(context.Background(), root, reader.Options{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	pack, err := New()
	if err != nil {
		t.Fatal(err)
	}
	var registry packs.Registry
	if err := registry.Register(pack); err != nil {
		t.Fatal(err)
	}
	out, err := registry.Analyze(context.Background(), ix)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

type expectation struct {
	Operations []string `json:"operations"`
	Facts      []struct {
		ID     string `json:"id"`
		Origin string `json:"origin"`
		Path   string `json:"path"`
		Line   int    `json:"line"`
	} `json:"facts"`
	Gaps []struct {
		Reason, Symbol, Path string
	} `json:"gaps"`
}

func expected(t *testing.T, fixture string) expectation {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(fixtures, fixture, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	var e expectation
	if err := json.NewDecoder(bytes.NewReader(data)).Decode(&e); err != nil {
		t.Fatal(err)
	}
	return e
}

// at is where a fact is stated: its first source record, else its rule trigger.
func at(f knowledge.Fact) knowledge.SourceRef {
	for _, e := range f.Evidence {
		if e.Source != nil {
			return *e.Source
		}
	}
	for _, e := range f.Evidence {
		if e.Rule != nil {
			return e.Rule.Trigger
		}
	}
	return knowledge.SourceRef{}
}

func factLine(id, origin, path string, line int) string {
	return fmt.Sprintf("%s  [%s] %s:%d", id, origin, path, line)
}

// diff lists what is in one sorted list and not in the other.
func diff(want, got []string) (missing, unexpected []string) {
	rest := slices.Clone(got)
	for _, w := range want {
		if i := slices.Index(rest, w); i >= 0 {
			rest = slices.Delete(rest, i, i+1)
			continue
		}
		missing = append(missing, w)
	}
	return missing, rest
}

func compare(t *testing.T, what string, want, got []string) {
	t.Helper()
	slices.Sort(want)
	slices.Sort(got)
	missing, unexpected := diff(want, got)
	if len(missing)+len(unexpected) == 0 {
		return
	}
	var b strings.Builder
	for _, m := range missing {
		b.WriteString("\n  - missing    " + m)
	}
	for _, u := range unexpected {
		b.WriteString("\n  + unexpected " + u)
	}
	t.Errorf("%s differ:%s", what, b.String())
}

func TestAC_RD_1_FixturesMatchExactly(t *testing.T) {
	for _, fixture := range fixtureNames(t) {
		t.Run(fixture, func(t *testing.T) {
			want, got := expected(t, fixture), analyze(t, filepath.Join(fixtures, fixture))
			var wantFacts, gotFacts, wantGaps, gotGaps, operations []string
			for _, f := range want.Facts {
				wantFacts = append(wantFacts, factLine(f.ID, f.Origin, f.Path, f.Line))
			}
			for _, f := range got.Facts {
				ref := at(f)
				gotFacts = append(gotFacts, factLine(f.ID, string(f.Origin()), ref.Path, ref.StartLine))
				if f.Kind == knowledge.KindOperation {
					operations = append(operations, f.Operation)
				}
			}
			for _, g := range want.Gaps {
				wantGaps = append(wantGaps, g.Reason+" "+g.Symbol+" "+g.Path)
			}
			for _, g := range got.Gaps {
				symbol := g.Symbol
				if g.Reason == knowledge.GapParseError {
					symbol = ""
				}
				gotGaps = append(gotGaps, string(g.Reason)+" "+symbol+" "+g.Source.Path)
			}
			compare(t, "facts", wantFacts, gotFacts)
			compare(t, "gaps", wantGaps, gotGaps)
			compare(t, "operations", want.Operations, operations)
		})
	}
}

func TestAC_RD_2_RecallAndPrecision(t *testing.T) {
	var want, got, matched int
	for _, fixture := range fixtureNames(t) {
		var expectedOps, found []string
		expectedOps = expected(t, fixture).Operations
		for _, f := range analyze(t, filepath.Join(fixtures, fixture)).Facts {
			if f.Kind == knowledge.KindOperation {
				found = append(found, f.Operation)
			}
		}
		missing, _ := diff(expectedOps, found)
		want += len(expectedOps)
		got += len(found)
		matched += len(expectedOps) - len(missing)
	}
	recall, precision := float64(matched)/float64(want), float64(matched)/float64(got)
	t.Logf("supported operations: recall %.1f%% (%d/%d), precision %.1f%% (%d/%d)",
		100*recall, matched, want, 100*precision, matched, got)
	if recall < 0.95 || precision < 0.95 {
		t.Errorf("recall and precision must reach 95%%")
	}
}

func TestAC_RD_4_TwoRunsAreIdentical(t *testing.T) {
	for _, fixture := range fixtureNames(t) {
		dir := filepath.Join(fixtures, fixture)
		first, err := json.Marshal(analyze(t, dir))
		if err != nil {
			t.Fatal(err)
		}
		second, err := json.Marshal(analyze(t, dir))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(first, second) {
			t.Errorf("%s: two analyses differ", fixture)
		}
	}
}
