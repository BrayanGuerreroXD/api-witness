package spring

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/packs"
	"github.com/BrayanGuerreroXD/api-witness/internal/project"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

var fixtures = []string{"users-mvc", "orders-webflux", "ambiguous", "edge-cases", "custom-errors", "generated-api", "envelope", "test-code", "multi-app", "routes-mappers"}

func fixtureDir(name string) string {
	return filepath.Join("..", "..", "..", "testdata", "spring", name)
}

// analyse runs the pack over a folder, as the product does.
func analyse(t *testing.T, dir string) knowledge.Extraction {
	t.Helper()
	root, err := project.NewRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	idx, err := reader.Build(context.Background(), root, reader.Options{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	var registry packs.Registry
	if err := registry.Register(Pack{}); err != nil {
		t.Fatal(err)
	}
	out, err := registry.Analyze(context.Background(), idx)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

type expectation struct {
	Operations []string `json:"operations"`
	Facts      []struct {
		ID     string `json:"id"`
		Kind   string `json:"kind"`
		Origin string `json:"origin"`
		Path   string `json:"path"`
		Line   int    `json:"line"`
		Anchor string `json:"anchor"`
	} `json:"facts"`
	Gaps []struct {
		Reason string `json:"reason"`
		Symbol string `json:"symbol"`
		Path   string `json:"path"`
	} `json:"gaps"`
}

func expected(t *testing.T, fixture string) expectation {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(fixtureDir(fixture), "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	var e expectation
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		t.Fatalf("decode %s: %v", fixture, err)
	}
	return e
}

// place is where the first evidence of a fact points.
func place(f knowledge.Fact) (string, int) {
	for _, e := range f.Evidence {
		switch {
		case e.Source != nil:
			return e.Source.Path, e.Source.StartLine
		case e.Rule != nil:
			return e.Rule.Trigger.Path, e.Rule.Trigger.StartLine
		}
	}
	return "", 0
}

func factLines(out knowledge.Extraction) []string {
	var lines []string
	for _, f := range out.Facts {
		path, line := place(f)
		lines = append(lines, fmt.Sprintf("%s | %s | %s | %s:%d", f.ID, f.Kind, f.Origin(), path, line))
	}
	slices.Sort(lines)
	return lines
}

// diff lists what is in only one of two sorted lists.
func diff(want, got []string) (missing, extra []string) {
	rest := slices.Clone(got)
	for _, w := range want {
		if i := slices.Index(rest, w); i >= 0 {
			rest = slices.Delete(rest, i, i+1)
		} else {
			missing = append(missing, w)
		}
	}
	return missing, rest
}

func compare(t *testing.T, what string, want, got []string) {
	t.Helper()
	slices.Sort(want)
	slices.Sort(got)
	missing, extra := diff(want, got)
	for _, line := range missing {
		t.Errorf("missing %s: %s", what, line)
	}
	for _, line := range extra {
		t.Errorf("unexpected %s: %s", what, line)
	}
}

func TestAC_RD_1_FixturesMatchExactly(t *testing.T) {
	for _, fixture := range fixtures {
		t.Run(fixture, func(t *testing.T) {
			e := expected(t, fixture)
			out := analyse(t, fixtureDir(fixture))
			var facts, gaps, got []string
			for _, f := range e.Facts {
				facts = append(facts, fmt.Sprintf("%s | %s | %s | %s:%d", f.ID, f.Kind, f.Origin, f.Path, f.Line))
			}
			compare(t, "fact", facts, factLines(out))
			for _, g := range e.Gaps {
				gaps = append(gaps, g.Reason+" | "+g.Symbol+" | "+g.Path)
			}
			for _, g := range out.Gaps {
				got = append(got, string(g.Reason)+" | "+g.Symbol+" | "+g.Source.Path)
			}
			compare(t, "gap", gaps, got)
		})
	}
}

func operations(out knowledge.Extraction) []string {
	var ops []string
	for _, f := range out.Facts {
		if f.Kind == knowledge.KindOperation {
			ops = append(ops, knowledge.OperationID(f.Value.Method, f.Value.Path))
		}
	}
	return ops
}

func TestAC_RD_2_RecallAndPrecision(t *testing.T) {
	var found, wanted, correct int
	for _, fixture := range fixtures {
		want := expected(t, fixture).Operations
		got := operations(analyse(t, fixtureDir(fixture)))
		_, extra := diff(slices.Sorted(slices.Values(want)), slices.Sorted(slices.Values(got)))
		wanted += len(want)
		found += len(got)
		correct += len(got) - len(extra)
	}
	recall, precision := float64(correct)/float64(wanted), float64(correct)/float64(found)
	t.Logf("operations: %d expected, %d found, recall %.1f%%, precision %.1f%%", wanted, found, 100*recall, 100*precision)
	if recall < 0.95 || precision < 0.95 {
		t.Errorf("recall %.3f and precision %.3f must both reach 0.95", recall, precision)
	}
}
