package security_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/brayanguerrero/apiwitness/internal/app"
	"github.com/brayanguerrero/apiwitness/internal/investigate"
	"github.com/brayanguerrero/apiwitness/internal/scenario"
)

// depth is deep enough to break a recursive or quadratic reader, and small
// enough to parse in little memory.
const depth = 20000

func nest(open, core, close string) string {
	return strings.Repeat(open, depth) + core + strings.Repeat(close, depth)
}

func TestHostileRepositoryIsAnalysedInBoundedTime(t *testing.T) {
	files := map[string]string{
		"deep/A.java":  "class A { Object a = " + nest("(", "1", ")") + "; }",
		"deep/a.py":    "x = " + nest("[", "", "]") + "\n",
		"deep/a.ts":    "const x = " + nest("{a:", "1", "}"),
		"deep/a.js":    nest("f(", "", ")"),
		"deep/a.tsx":   "const x = " + nest("<a>", "", "</a>"),
		"deep/long.py": "x = '" + strings.Repeat("a", 900_000) + "'\n",
		// Parsing this as written would need gigabytes of memory.
		"src/main/resources/application.yml": "a: " + strings.Repeat("[", 200_000),
		"odd/--help.java":                    "class Flag {}",
		"odd/a\u202egpj.java":                "class Bidi {}",
	}
	for i := range 1500 {
		files[fmt.Sprintf("many/C%d.java", i)] = fmt.Sprintf("class C%d {}", i)
	}
	service, _ := newService(t)
	root := project(t, "hostile", files)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	view, err := service.Analyze(ctx, app.AnalyzeRequest{Path: root}, nil)
	if err != nil {
		t.Fatal(err)
	}
	// The hostile files did not cost the project its operations.
	page, err := service.ListOperations(ctx, app.ListOperationsRequest{ProjectID: view.ID})
	if err != nil || len(page.Items) == 0 {
		t.Fatalf("operations: %d, %v", len(page.Items), err)
	}
}

func TestHostileDocumentsAreRefused(t *testing.T) {
	head := "schema: apiwitness.scenario/v1\nid: a\nname: a\nsteps: "
	bombs := map[string]string{
		"deep flow":  head + strings.Repeat("[", 200_000),
		"deep block": strings.Repeat("- ", 100_000) + "x",
		"aliases":    "a: &a [x, x, x]\nb: &b [*a, *a, *a]\nc: [*b, *b, *b]\n",
		"too large":  head + strings.Repeat("a", scenario.MaxFileSize),
	}
	for name, text := range bombs {
		if _, err := scenario.Decode("a.scenario.yaml", []byte(text)); err == nil {
			t.Errorf("scenario %s was read", name)
		}
		if _, err := investigate.Decode([]byte(text)); err == nil {
			t.Errorf("trace %s was read", name)
		}
	}
}
