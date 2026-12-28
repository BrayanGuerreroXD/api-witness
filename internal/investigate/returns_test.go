package investigate

import (
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

const menuService = "package x;\nimport java.util.List;\nclass Menus {\n" +
	"    MenuNode node(Menu menu) {\n" +
	"        MenuNode node = new MenuNode();\n" +
	"        node.copy(menu);\n" +
	"        return node;\n" +
	"    }\n" +
	"    List<MenuNode> all(List<Menu> menus) {\n" +
	"        return menus.stream().map(this::node).toList();\n" +
	"    }\n" +
	"    Object hidden() {\n" +
	"        Object found = new MenuNode();\n" +
	"        return found;\n" +
	"    }\n" +
	"    Object made() {\n" +
	"        return new MenuNode();\n" +
	"    }\n" +
	"    MenuNode never() {\n" +
	"        throw new IllegalStateException();\n" +
	"    }\n" +
	"}\n"

// A message must say what to quote so that a true claim then passes, and a
// false claim must stay rejected whatever is quoted.
func TestReturnsIsShownByTheQuoteTheMessageAsksFor(t *testing.T) {
	const file = "src/main/java/x/Menus.java"
	ix := indexFiles(t, map[string]string{
		file:                            menuService,
		"src/main/java/x/Menu.java":     "package x;\nclass Menu {}\n",
		"src/main/java/x/MenuNode.java": "package x;\nclass MenuNode { void copy(Menu menu) {} }\n",
		"src/main/java/x/Other.java":    "package x;\nclass Other {}\n",
	}, reader.Options{})
	check := func(method, to, quote string) Result {
		gap := knowledge.Gap{ID: "g", Operation: "GET /m", Symbol: "Menus." + method}
		return Check(Trace{
			GapID:      "g",
			Conclusion: Conclusion{Kind: "response_schema", Operation: "GET /m", Condition: "success", Schema: to},
			Steps:      []Step{step("Menus."+method, RelReturns, to, cite(t, ix, file, quote))},
		}, gap, ix)
	}
	messages := func(r Result) string {
		var out []string
		for _, f := range r.Failures {
			out = append(out, f.Message)
		}
		return strings.Join(out, "\n")
	}
	tests := []struct {
		name, method, to string
		wrong            string // rejected, with a message that leads to right
		says             string
		right            string // accepted; empty when nothing shows the claim
	}{
		{"declared type, a variable returned", "node", "MenuNode", "return node;", "quote its declaration line",
			"MenuNode node(Menu menu) {"},
		{"declaration to return", "node", "MenuNode", "node.copy(menu);\n        return node;", "quote its declaration line",
			"MenuNode node(Menu menu) {\n        MenuNode node = new MenuNode();\n        node.copy(menu);\n        return node;"},
		{"a generic declared type", "all", "MenuNode", "return menus.stream()", "quote its declaration line",
			"List<MenuNode> all(List<Menu> menus)"},
		{"named by the return", "made", "MenuNode", "Object made()", "quote the return statement",
			"return new MenuNode();"},
		{"not the declared type", "node", "Other", "MenuNode node(Menu menu) {", "neither", ""},
		{"a variable hides the type", "hidden", "MenuNode", "return found;", "neither", ""},
		{"nothing is returned", "never", "MenuNode", "MenuNode never()", "returns a value", ""},
		{"the parameter is not returned", "node", "Menu", "MenuNode node(Menu menu) {", "neither", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := check(tt.method, tt.to, tt.wrong)
			if r.Accepted || !strings.Contains(messages(r), tt.says) {
				t.Fatalf("accepted=%v %q lacks %q", r.Accepted, messages(r), tt.says)
			}
			if tt.right == "" {
				return
			}
			if r := check(tt.method, tt.to, tt.right); !r.Accepted {
				t.Fatalf("the advised quote was rejected: %q", messages(r))
			}
		})
	}
}

func TestADeclarationLineStatesNoStatus(t *testing.T) {
	ix := indexFiles(t, javaProject("        return ResponseEntity.status(409).build();"), reader.Options{})
	r := returns409(t, ix, "make(")
	if r.Accepted || !checks(r)[CheckStatus] && !checks(r)[CheckSymbols] {
		t.Fatalf("accepted=%v %+v", r.Accepted, r.Failures)
	}
}
