package investigate

import (
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

func TestBindingsHideFields(t *testing.T) {
	tests := []struct {
		name, body string
	}{
		{"pattern variable", "Object o = map; if (o instanceof java.util.Map store) { store.get(); }"},
		{"catch parameter", "try { map.size(); } catch (Exception store) { store.get(); }"},
		{"var", "var store = map; store.get();"},
		{"method of a field", "store.items().get();"},
	}
	for _, tt := range tests {
		ix := indexFiles(t, javaProject("        "+tt.body), reader.Options{})
		r := Check(Trace{
			GapID:      "g",
			Conclusion: Conclusion{Kind: "call", Operation: "POST /x", From: "Orders.make", To: "Store.get"},
			Steps:      []Step{step("Orders.make", RelCalls, "Store.get", cite(t, ix, service, tt.body))},
		}, makeGap, ix)
		if r.Accepted {
			t.Errorf("%s was accepted", tt.name)
		}
	}
}

func TestStatusThatMayDifferIsRejected(t *testing.T) {
	const failure = "package a;\npublic class Full extends RuntimeException {}\n"
	advice := func(body string) string {
		return "package a;\nimport org.springframework.http.HttpStatus;\n@ControllerAdvice\npublic class Errors {\n" +
			"    @ExceptionHandler(Full.class)\n    public Object any(Full e) {\n        " + body + "\n    }\n}\n"
	}
	const quoted = "return ResponseEntity.status(HttpStatus.CONFLICT).build();"
	tests := []struct {
		name, thrown, body string
		ok                 bool
	}{
		{"one status", "throw new Full();", quoted, true},
		{"another constant", "throw new Full();", "if (e == null) return ResponseEntity.status(HttpStatus.GONE).build();\n" + quoted, false},
		{"a factory", "throw new Full();", "if (e == null) return ResponseEntity.ok().build();\n" + quoted, false},
		{"a computed status", "throw new Full();", "if (e != null) return ResponseEntity.status(e.code()).build();\n" + quoted, false},
		{"a computed response", "throw new Full();", "if (e != null) return new ResponseEntity<>(e.code());\n" + quoted, false},
		{"thrown through a factory", "throw wrap(new Full());", quoted, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ix := indexFiles(t, javaProject("        "+tt.thrown,
				"src/main/java/a/Full.java", failure, "src/main/java/a/Errors.java", advice(tt.body)), reader.Options{})
			r := Check(Trace{
				GapID:      "g",
				Conclusion: Conclusion{Kind: "outcome", Operation: "POST /x", Condition: "exception:Full", Status: 409},
				Steps: []Step{
					step("Orders.make", RelThrows, "Full", cite(t, ix, service, tt.thrown)),
					step("Full", RelHandledBy, "Errors.any", cite(t, ix, "src/main/java/a/Errors.java", quoted)),
				},
			}, makeGap, ix)
			if r.Accepted != tt.ok {
				t.Fatalf("accepted=%v %+v", r.Accepted, r.Failures)
			}
		})
	}
}

func TestCodeThatDoesNotRunIsNoProof(t *testing.T) {
	tests := []struct {
		name, api, quote string
		ok               bool
	}{
		{"body", "def create():\n    users.add()\n", "users.add()", true},
		{"decorator", "@hook(users.add())\ndef create():\n    pass\n", "users.add()", false},
		{"nested function", "def create():\n    def later():\n        users.add()\n", "users.add()", false},
		{"shadowed", "def create():\n    users = {}\n    users.add()\n", "users.add()", false},
	}
	for _, tt := range tests {
		ix := indexFiles(t, map[string]string{
			"users.py": "def add():\n    pass\n",
			"api.py":   "import users\n\n" + tt.api,
		}, reader.Options{})
		r := Check(Trace{
			GapID:      "g",
			Conclusion: Conclusion{Kind: "call", Operation: "POST /x", From: "create", To: "add"},
			Steps:      []Step{step("create", RelCalls, "add", cite(t, ix, "api.py", tt.quote))},
		}, knowledge.Gap{ID: "g", Operation: "POST /x", Symbol: "create"}, ix)
		if r.Accepted != tt.ok {
			t.Errorf("%s: accepted=%v %+v", tt.name, r.Accepted, r.Failures)
		}
	}
}

func TestOverloadsCannotBeChecked(t *testing.T) {
	ix := indexFiles(t, javaProject("        store.get();",
		"src/main/java/a/Store.java", "package a;\npublic class Store {\n    public void get() {}\n    public void get(int i) {}\n}\n"),
		reader.Options{})
	r := Check(Trace{
		GapID:      "g",
		Conclusion: Conclusion{Kind: "call", Operation: "POST /x", From: "Orders.make", To: "Store.get"},
		Steps:      []Step{step("Orders.make", RelCalls, "Store.get", cite(t, ix, service, "store.get();"))},
	}, makeGap, ix)
	expect(t, r, CheckSymbols)
}
