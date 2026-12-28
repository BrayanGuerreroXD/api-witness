package testapi

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

var testdataDir = filepath.Join("..", "..", "testdata")

// fixtureDirs returns every fixture that has an expected.json, as
// "framework/name".
func fixtureDirs(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(testdataDir, "*", "*", "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	dirs := make([]string, 0, len(files))
	for _, file := range files {
		relative, err := filepath.Rel(testdataDir, filepath.Dir(file))
		if err != nil {
			t.Fatal(err)
		}
		dirs = append(dirs, filepath.ToSlash(relative))
	}
	return dirs
}

func fixturePath(fixture, path string) string {
	return filepath.Join(testdataDir, filepath.FromSlash(fixture), filepath.FromSlash(path))
}

type expectedFact struct {
	ID     string             `json:"id"`
	Kind   knowledge.FactKind `json:"kind"`
	Origin knowledge.Origin   `json:"origin"`
	Path   string             `json:"path"`
	Line   int                `json:"line"`
	Anchor string             `json:"anchor"`
	// ProposedBy marks a hypothesis, which cites no line.
	ProposedBy string `json:"proposed_by"`
}

type expectation struct {
	Operations []string       `json:"operations"`
	Facts      []expectedFact `json:"facts"`
	Gaps       []struct {
		Reason knowledge.GapReason `json:"reason"`
		Symbol string              `json:"symbol"`
		Path   string              `json:"path"`
	} `json:"gaps"`
}

func loadExpectation(t *testing.T, fixture string) expectation {
	t.Helper()
	data, err := os.ReadFile(fixturePath(fixture, "expected.json"))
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

func fileLines(t *testing.T, fixture, path string) []string {
	t.Helper()
	data, err := os.ReadFile(fixturePath(fixture, path))
	if err != nil {
		t.Fatalf("%s: cited file: %v", fixture, err)
	}
	return strings.Split(string(data), "\n")
}

func TestAC_RD_1_ExpectationsCiteTheFixtures(t *testing.T) {
	origins := []knowledge.Origin{
		knowledge.OriginDeclared, knowledge.OriginDerived,
		knowledge.OriginFrameworkRule, knowledge.OriginHypothesis,
	}
	fixtures := fixtureDirs(t)
	// A moved or renamed fixture must not silently drop out of the check.
	for _, known := range []string{
		"fastapi/edge-cases", "fastapi/orders-api", "fastapi/users-api",
		"spring/ambiguous", "spring/edge-cases", "spring/orders-webflux", "spring/users-mvc",
	} {
		if !slices.Contains(fixtures, known) {
			t.Errorf("fixture %s has no expected.json", known)
		}
	}
	for _, fixture := range fixtures {
		t.Run(fixture, func(t *testing.T) {
			e := loadExpectation(t, fixture)
			seen := map[string]bool{}
			var operations []string
			for _, f := range e.Facts {
				if seen[f.ID] {
					t.Errorf("duplicate id %s", f.ID)
				}
				seen[f.ID] = true
				if !f.Kind.Valid() || !strings.HasPrefix(f.ID, string(f.Kind)+":") {
					t.Errorf("%s: id does not match kind %q", f.ID, f.Kind)
				}
				if !slices.Contains(origins, f.Origin) {
					t.Errorf("%s: unexpected origin %q", f.ID, f.Origin)
				}
				if f.Kind == knowledge.KindOperation {
					operations = append(operations, strings.TrimPrefix(f.ID, "operation:"))
				}
				if f.ProposedBy != "" && f.Path == "" && f.Origin == knowledge.OriginHypothesis {
					continue
				}
				lines := fileLines(t, fixture, f.Path)
				if f.Anchor == "" || f.Line < 1 || f.Line > len(lines) || !strings.Contains(lines[f.Line-1], f.Anchor) {
					t.Errorf("%s: %s:%d does not contain %q", f.ID, f.Path, f.Line, f.Anchor)
				}
			}
			slices.Sort(operations)
			listed := slices.Sorted(slices.Values(e.Operations))
			if !slices.Equal(operations, listed) {
				t.Errorf("operations %v differ from operation facts %v", listed, operations)
			}
			for _, g := range e.Gaps {
				if !g.Reason.Valid() {
					t.Errorf("unknown gap reason %q", g.Reason)
				}
				// The symbol of a module is a folder of the cited file.
				if strings.Contains("/"+g.Path, "/"+g.Symbol+"/") {
					continue
				}
				content := strings.Join(fileLines(t, fixture, g.Path), "\n")
				// A setting may be defined away from where it is used.
				if g.Reason == knowledge.GapDynamicRoute && definedIn(t, fixture, g.Symbol) {
					continue
				}
				// A dotted symbol need not appear whole: each part must. A
				// property key is nested in YAML, so parts are enough there too.
				for _, part := range strings.Split(g.Symbol, ".") {
					if !strings.Contains(content, part) {
						t.Errorf("gap %s: %s does not mention %q", g.Reason, g.Path, part)
					}
				}
			}
		})
	}
}

// definedIn reports whether some file of a fixture, other than its
// expectations, names a setting.
func definedIn(t *testing.T, fixture, name string) bool {
	t.Helper()
	found := false
	files := os.DirFS(filepath.Join(testdataDir, filepath.FromSlash(fixture)))
	err := fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || path == "expected.json" {
			return err
		}
		data, err := fs.ReadFile(files, path)
		found = found || bytes.Contains(data, []byte(name))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// matches reports whether a scenario assertion agrees with the fact it cites.
func matches(a map[string]any, operation, condition string, fact expectedFact) bool {
	if status, ok := a["status"]; ok {
		n, _ := status.(float64)
		return fact.ID == "outcome:"+operation+":"+condition+":"+strconv.Itoa(int(n))
	}
	if _, ok := a["in"]; ok {
		return fact.Kind == knowledge.KindConstraint && strings.HasSuffix(fact.ID, ":enum")
	}
	return fact.ID == "response_schema:"+operation+":"+condition
}
