package contract

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// Every match and difference belongs to an operation both sides have.
func TestAC_OA_1_NothingOfAOneSidedOperationIsCompared(t *testing.T) {
	entries, err := os.ReadDir(testdata("spring"))
	if err != nil {
		t.Fatal(err)
	}
	contracts, err := filepath.Glob(testdata("openapi", "*.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	// A contract that shares no operation and requires authentication.
	alien := write(t, map[string]string{"alien.yaml": header + "security: [{k: []}]\n" +
		"paths: {'/nothing/{x}': {get: {parameters: [{name: x, in: path, schema: {type: string}}], responses: {'200': {description: d}}}}}\n"})
	contracts = append(contracts, filepath.Join(alien, "alien.yaml"))
	compared := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		code := analyse(t, testdata("spring", entry.Name()))
		for _, file := range contracts {
			c, err := LoadFile(context.Background(), file)
			if err != nil {
				t.Fatal(err)
			}
			r := Compare(code.Facts, c.Facts, code.Gaps)
			compared++
			both := map[string]bool{}
			for _, m := range r.Matched {
				if m.Code.Kind == knowledge.KindOperation {
					both[m.Contract.Operation] = true
				}
			}
			check := func(f knowledge.Fact) {
				if f.Operation != "" && f.Kind != knowledge.KindOperation && !both[f.Operation] {
					t.Errorf("%s with %s: %s belongs to no shared operation", entry.Name(), filepath.Base(file), f.ID)
				}
			}
			for _, m := range r.Matched {
				check(m.Code)
				check(m.Contract)
			}
			for _, d := range r.Different {
				check(d.Code)
				check(d.Contract)
			}
			for _, e := range append(r.OnlyInCode, r.OnlyInContract...) {
				check(e.Fact)
			}
			if r.Operations.Both != len(both) || len(both) == 0 && (len(r.Matched) > 0 || len(r.Different) > 0) {
				t.Errorf("%s with %s: %+v, %d matched", entry.Name(), filepath.Base(file), r.Operations, len(r.Matched))
			}
		}
	}
	if compared < 30 {
		t.Fatalf("only %d comparisons", compared)
	}
}

func TestBasePathHintAndRebase(t *testing.T) {
	ops := func(paths ...string) []knowledge.Fact {
		var out []knowledge.Fact
		for _, p := range paths {
			id := knowledge.OperationID("GET", p)
			out = append(out, knowledge.Fact{ID: id, Kind: knowledge.KindOperation, Operation: id,
				Value: knowledge.Value{Method: "GET", Path: p}})
		}
		return out
	}
	tests := []struct {
		name           string
		code, contract []knowledge.Fact
		add, strip     string
		shared         int
	}{
		{"missing in the contract", ops("/api/v1/{o}/a", "/api/v1/{o}/b", "/api/v1/c"),
			ops("/{org}/a", "/{org}/b", "/c"), "/api/v1", "", 3},
		{"extra in the contract", ops("/a", "/b"), ops("/api/a", "/api/b"), "", "/api", 2},
		{"already matching", ops("/a", "/b", "/x/a"), ops("/a", "/b"), "", "", 0},
		{"nothing in common", ops("/a"), ops("/b"), "", "", 0},
		{"only a few", ops("/api/a", "/b", "/c", "/d", "/e"), ops("/a", "/f", "/g", "/h", "/i"), "", "", 0},
		{"a parameter is no base path", ops("/{t}/a", "/{t}/b"), ops("/a", "/b"), "", "", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := Compare(tt.code, tt.contract, nil)
			h := before.Hint
			if h == nil {
				if tt.shared != 0 {
					t.Fatal("no hint")
				}
				return
			}
			if h.Add != tt.add || h.Strip != tt.strip || h.Shared != tt.shared {
				t.Fatalf("hint %+v", h)
			}
			after := Compare(tt.code, Rebase(tt.contract, h.Strip, h.Add), nil)
			if before.Operations.Both != 0 || after.Operations.Both != tt.shared || after.Hint != nil {
				t.Errorf("before %+v, after %+v", before.Operations, after.Operations)
			}
		})
	}
}

func TestServerURLsAreJoined(t *testing.T) {
	tests := []struct{ url, path string }{
		{"https://example.com/api/v1", "/api/v1/a"},
		{"/api/v1", "/api/v1/a"},
		{"api/v1", "/api/v1/a"},
		{"//example.com/api/v1/", "/api/v1/a"},
		{"{protocol}://{host}/api/v1", "/api/v1/a"},
		{"https://{tenant}.example.com/api", "/api/a"},
		{"{server}/api", "/api/a"},
		{"https://example.com/{base}", "/a"},
		{"https://example.com", "/a"},
	}
	for _, tt := range tests {
		dir := write(t, map[string]string{"api.yaml": header + "servers: [{url: '" + tt.url + "'}]\n" +
			"paths: {/a: {get: {responses: {}}}}\n"})
		c, err := LoadFile(context.Background(), filepath.Join(dir, "api.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		if got := c.Facts[0].Value.Path; got != tt.path {
			t.Errorf("%s: path %s, want %s", tt.url, got, tt.path)
		}
	}
}
