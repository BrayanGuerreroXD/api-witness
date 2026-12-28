package syntax

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
)

// languageCases gives each language a query for its function-like declarations
// and a source with a broken line between two good declarations.
var languageCases = []struct {
	lang   Language
	query  string
	broken string
	// brokenLine is the line of the syntax error in broken.
	brokenLine int
	source     string
}{
	{Java, `(method_declaration name: (identifier) @name)`,
		"class A {\n  void before() {}\n  int x = = ;\n  void after() {}\n}\n", 3, springSource},
	{Python, `(function_definition name: (identifier) @name)`,
		"def before():\n    pass\n\nx = = 1\n\ndef after():\n    pass\n", 4, fastAPISource},
	{TypeScript, `(function_declaration name: (identifier) @name)`,
		"function before() {}\nfoo(a b);\nfunction after() {}\n", 2, nestSource},
	{TSX, `(function_declaration name: (identifier) @name)`,
		"function before() {}\nfoo(a b);\nfunction after() {}\n", 2, tsxSource},
	{JavaScript, `(function_declaration name: (identifier) @name)`,
		"function before() {}\nfoo(a b);\nfunction after() {}\n", 2, expressSource},
}

func names(t *testing.T, lang Language, query string, tree *Tree) []string {
	t.Helper()
	var out []string
	for _, m := range mustCompile(t, lang, query).Matches(tree) {
		out = append(out, m.Capture("name").Text())
	}
	return out
}

func TestAC_RD_1_SyntaxErrorKeepsReadableParts(t *testing.T) {
	for _, tt := range languageCases {
		t.Run(string(tt.lang), func(t *testing.T) {
			tree := mustParse(t, tt.lang, tt.broken)
			if !tree.HasErrors() || len(tree.Errors()) == 0 {
				t.Fatalf("HasErrors = %v, Errors = %v", tree.HasErrors(), tree.Errors())
			}
			for _, r := range tree.Errors() {
				if r.StartLine != tt.brokenLine || r.EndLine != tt.brokenLine {
					t.Errorf("error range %+v, want line %d", r, tt.brokenLine)
				}
			}
			got := names(t, tt.lang, tt.query, tree)
			if want := []string{"before", "after"}; !slices.Equal(got, want) {
				t.Errorf("names = %q, want %q", got, want)
			}
		})
	}
}

// The parser may recover by joining what follows an error to the broken
// statement. The text stays readable, but a declaration can change its kind.
func TestRecoveryCanTurnADeclarationIntoAnExpression(t *testing.T) {
	src := "const x = = ;\nfunction after() {}\n"
	for _, lang := range []Language{TypeScript, TSX, JavaScript} {
		tree := mustParse(t, lang, src)
		got := mustCompile(t, lang, "(function_expression name: (identifier) @name)").Matches(tree)
		if !tree.HasErrors() || len(got) != 1 || got[0].Capture("name").Range().StartLine != 2 {
			t.Errorf("%s: HasErrors = %v, matches = %q", lang, tree.HasErrors(), describe(got))
		}
	}
}

func TestEmptyFile(t *testing.T) {
	for _, tt := range languageCases {
		t.Run(string(tt.lang), func(t *testing.T) {
			tree := mustParse(t, tt.lang, "")
			if tree.HasErrors() || tree.Errors() != nil {
				t.Errorf("errors on an empty file: %v", tree.Errors())
			}
			if got := mustCompile(t, tt.lang, tt.query).Matches(tree); got != nil {
				t.Errorf("matches = %v, want none", got)
			}
			if got := tree.Root().NamedChildren(); got != nil {
				t.Errorf("children = %v, want none", got)
			}
		})
	}
}

// lines lists the line span of every named node in document order.
func lines(n Node) [][3]any {
	r := n.Range()
	out := [][3]any{{n.Kind(), r.StartLine, r.EndLine}}
	for _, c := range n.NamedChildren() {
		out = append(out, lines(c)...)
	}
	return out
}

func TestAC_RD_4_CRLFGivesSameLinesAsLF(t *testing.T) {
	for _, tt := range languageCases {
		t.Run(string(tt.lang), func(t *testing.T) {
			lf := mustParse(t, tt.lang, tt.source)
			crlf := mustParse(t, tt.lang, strings.ReplaceAll(tt.source, "\n", "\r\n"))
			if crlf.HasErrors() {
				t.Fatalf("CRLF source has errors: %v", crlf.Errors())
			}
			if got, want := lines(crlf.Root()), lines(lf.Root()); !reflect.DeepEqual(got, want) {
				t.Errorf("lines differ:\n crlf %v\n   lf %v", got, want)
			}
		})
	}
}

func TestByteOffsetsAfterNonASCIIText(t *testing.T) {
	for _, tt := range []struct {
		lang   Language
		prefix string
		decl   string
	}{
		{Java, "// ñandú 日本語 🚀\n", "class Target {}"},
		{Python, "# ñandú 日本語 🚀\n", "class Target:\n    pass"},
		{TypeScript, "// ñandú 日本語 🚀\n", "class Target {}"},
		{TSX, "// ñandú 日本語 🚀\n", "class Target {}"},
		{JavaScript, "// ñandú 日本語 🚀\n", "class Target {}"},
	} {
		t.Run(string(tt.lang), func(t *testing.T) {
			src := tt.prefix + tt.decl + "\n"
			children := mustParse(t, tt.lang, src).Root().NamedChildren()
			if len(children) != 2 {
				t.Fatalf("children = %d, want comment and class", len(children))
			}
			r := children[1].Range()
			if r.StartByte != len(tt.prefix) || r.StartLine != 2 || src[r.StartByte:r.EndByte] != tt.decl {
				t.Errorf("range = %+v, text %q", r, src[r.StartByte:r.EndByte])
			}
			if got := children[1].Field("name").Text(); got != "Target" {
				t.Errorf("name = %q", got)
			}
		})
	}
}

// snapshot captures everything observable about one parse and query.
func snapshot(tt Language, src string, q *Query) ([][3]any, []string, error) {
	tree, err := Parse(context.Background(), tt, []byte(src))
	if err != nil {
		return nil, nil, err
	}
	defer tree.Close()
	return lines(tree.Root()), describe(q.Matches(tree)), nil
}

func TestAC_RD_6_RepeatedAndConcurrentParsesAreIdentical(t *testing.T) {
	for _, tt := range languageCases {
		t.Run(string(tt.lang), func(t *testing.T) {
			q := mustCompile(t, tt.lang, `(identifier) @id`)
			wantLines, wantMatches, err := snapshot(tt.lang, tt.source, q)
			if err != nil || len(wantMatches) == 0 {
				t.Fatalf("baseline: %d matches, error %v", len(wantMatches), err)
			}
			var wg sync.WaitGroup
			for range 50 {
				wg.Go(func() {
					gotLines, gotMatches, err := snapshot(tt.lang, tt.source, q)
					if err != nil {
						t.Error(err)
						return
					}
					if !reflect.DeepEqual(gotLines, wantLines) || !slices.Equal(gotMatches, wantMatches) {
						t.Error("output differs from the first parse")
					}
				})
			}
			wg.Wait()
		})
	}
}

func TestAC_RD_7_CancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	tree, err := Parse(ctx, Java, []byte(springSource))
	if !errors.Is(err, context.Canceled) || tree != nil {
		t.Errorf("Parse = %v, %v; want context.Canceled", tree, err)
	}
}

func TestUnsupportedLanguage(t *testing.T) {
	if _, err := Parse(context.Background(), "cobol", nil); err == nil {
		t.Error("Parse accepted an unsupported language")
	}
	if _, err := Compile("cobol", "(x) @x"); err == nil {
		t.Error("Compile accepted an unsupported language")
	}
	if _, err := Compile(Java, "(no_such_node) @x"); err == nil {
		t.Error("Compile accepted an unknown node kind")
	}
}

func TestZeroValuesAreSafe(t *testing.T) {
	closed := mustParse(t, Java, "class A {}")
	stale := closed.Root()
	closed.Close()
	closed.Close()
	var missing *Tree
	missing.Close()

	for name, n := range map[string]Node{
		"zero": {}, "nil tree": missing.Root(), "closed": closed.Root(), "stale": stale,
	} {
		t.Run(name, func(t *testing.T) {
			if !n.IsZero() || n.Kind() != "" || n.Text() != "" || n.Range() != (Range{}) {
				t.Errorf("node is not zero: %+v", n)
			}
			if !n.Field("name").IsZero() || !n.Parent().IsZero() || n.Children() != nil || n.NamedChildren() != nil {
				t.Error("navigation from a zero node returned something")
			}
		})
	}
	if closed.HasErrors() || missing.Errors() != nil {
		t.Error("closed or nil tree reports errors")
	}
	q := mustCompile(t, Java, "(class_declaration) @c")
	if q.Matches(closed) != nil || q.Matches(nil) != nil {
		t.Error("query matched a closed or nil tree")
	}
	if !(Match{}).Capture("c").IsZero() {
		t.Error("missing capture is not zero")
	}
}

func TestNavigation(t *testing.T) {
	root := mustParse(t, Java, "class A {\n  int x;\n}\n").Root()
	if root.Kind() != "program" || !root.Parent().IsZero() {
		t.Fatalf("root = %q", root.Kind())
	}
	class := root.NamedChildren()[0]
	body := class.Field("body")
	if body.Kind() != "class_body" || body.Parent().Kind() != "class_declaration" {
		t.Errorf("body = %q", body.Kind())
	}
	if len(body.Children()) <= len(body.NamedChildren()) {
		t.Error("Children should include the braces")
	}
	if got, want := class.Range(), (Range{StartLine: 1, EndLine: 3, StartByte: 0, EndByte: 20}); got != want {
		t.Errorf("Range = %+v, want %+v", got, want)
	}
	if got := root.Range().EndLine; got != 3 {
		t.Errorf("root EndLine = %d, want 3", got)
	}
}

func TestQueryOfAnotherLanguageDoesNotMatch(t *testing.T) {
	q := mustCompile(t, TypeScript, "(identifier) @id")
	if got := q.Matches(mustParse(t, JavaScript, "const a = 1;")); got != nil {
		t.Errorf("matches = %v", got)
	}
}
