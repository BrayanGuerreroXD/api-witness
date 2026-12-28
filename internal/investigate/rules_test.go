package investigate

import (
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

func TestOperationsOfASharedGap(t *testing.T) {
	ix := ambiguous(t)
	shared := knowledge.Gap{ID: "gap-1", Symbol: "OrderService.create", Blocks: []string{orderGap.Operation, "PUT /api/orders"}}
	call := func(operation string) Trace {
		return Trace{
			GapID: shared.ID,
			Conclusion: Conclusion{Kind: "call", Operation: operation,
				From: "OrderService.create", To: "StandardOrderService.create"},
			Steps: []Step{orderTrace(t, ix).Steps[0]},
		}
	}
	outcome := func(operation string) Trace {
		tr := orderTrace(t, ix)
		tr.Conclusion.Operation = operation
		return tr
	}
	own := orderGap
	own.Blocks = []string{"PUT /api/orders"}
	tests := []struct {
		name  string
		gap   knowledge.Gap
		trace Trace
		want  string
	}{
		{"outcome of a blocked operation", shared, outcome("PUT /api/orders"), ""},
		{"outcome of a blocked operation beside its own", own, outcome("PUT /api/orders"), ""},
		{"outcome of another operation", shared, outcome("GET /x"), CheckChain},
		{"outcome without operation", shared, outcome(""), CheckSchema},
		{"outcome for a gap that names none", knowledge.Gap{ID: "gap-1", Symbol: "OrderService.create"},
			outcome(orderGap.Operation), CheckChain},
		{"call without operation", shared, call(""), ""},
		{"call of a blocked operation", shared, call("PUT /api/orders"), ""},
		{"call of another operation", shared, call("GET /x"), CheckChain},
		{"call without the operation the gap has", orderGap, call(""), CheckChain},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := Check(tt.trace, tt.gap, ix)
			expect(t, r, tt.want)
			if r.Accepted && r.Fact.Kind == knowledge.KindOutcome && r.Fact.Operation != tt.trace.Conclusion.Operation {
				t.Errorf("fact of %q", r.Fact.Operation)
			}
		})
	}
}

func TestCatchAllHandlers(t *testing.T) {
	advice := func(caught string) string {
		return "package a;\nimport org.springframework.http.HttpStatus;\n@ControllerAdvice\npublic class Errors {\n" +
			"    @ExceptionHandler(" + caught + ".class)\n    @ResponseStatus(HttpStatus.CONFLICT)\n    public void any() {}\n}\n"
	}
	const (
		plain  = "package a;\npublic class Full extends IllegalStateException {}\n"
		marked = "package a;\nimport org.springframework.http.HttpStatus;\n@ResponseStatus(HttpStatus.CONFLICT)\n" +
			"public class Full extends IllegalStateException {}\n"
		errors = "src/main/java/a/Errors.java"
		full   = "src/main/java/a/Full.java"
	)
	tests := []struct {
		name, caught, exception, to, path, quote string
		ok                                       bool
	}{
		{"takes every exception", "Exception", plain, "Errors.any", errors, "@ResponseStatus(HttpStatus.CONFLICT)", true},
		{"may not take it", "RuntimeException", plain, "Errors.any", errors, "@ResponseStatus(HttpStatus.CONFLICT)", false},
		{"beats the class annotation", "Exception", marked, "Full", full, "@ResponseStatus(HttpStatus.CONFLICT)\npublic class Full", false},
		{"might beat the class annotation", "RuntimeException", marked, "Full", full, "@ResponseStatus(HttpStatus.CONFLICT)\npublic class Full", false},
		{"annotation without a handler", "Other", marked, "Full", full, "@ResponseStatus(HttpStatus.CONFLICT)\npublic class Full", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ix := indexFiles(t, javaProject("        throw new Full();", full, tt.exception, errors, advice(tt.caught)), reader.Options{})
			r := Check(Trace{
				GapID:      "g",
				Conclusion: Conclusion{Kind: "outcome", Operation: "POST /x", Condition: "exception:Full", Status: 409},
				Steps: []Step{
					step("Orders.make", RelThrows, "Full", cite(t, ix, service, "throw new Full();")),
					step("Full", RelHandledBy, tt.to, cite(t, ix, tt.path, tt.quote)),
				},
			}, makeGap, ix)
			if r.Accepted != tt.ok {
				t.Fatalf("accepted=%v %+v", r.Accepted, r.Failures)
			}
		})
	}
}

func TestInheritedFields(t *testing.T) {
	const other = "package a;\npublic class Other {\n    public void get() {}\n}\n"
	tests := []struct {
		name, field string
		ok          bool
	}{
		{"of the target type", "Store", true},
		{"of another type", "Other", false},
		{"of a library type", "java.util.Map", false},
	}
	for _, tt := range tests {
		// The nested class has a field of the same name that must not be used.
		files := map[string]string{
			service: "package a;\npublic class Orders extends Base {\n    void make() {\n        store.get();\n    }\n" +
				"    static class Inner {\n        Store store;\n    }\n}\n",
			"src/main/java/a/Base.java":  "package a;\npublic class Base {\n    protected " + tt.field + " store;\n}\n",
			"src/main/java/a/Store.java": "package a;\npublic class Store {\n    public void get() {}\n}\n",
			"src/main/java/a/Other.java": other,
		}
		ix := indexFiles(t, files, reader.Options{})
		r := Check(Trace{
			GapID:      "g",
			Conclusion: Conclusion{Kind: "call", Operation: "POST /x", From: "Orders.make", To: "Store.get"},
			Steps:      []Step{step("Orders.make", RelCalls, "Store.get", cite(t, ix, service, "store.get();"))},
		}, makeGap, ix)
		if r.Accepted != tt.ok {
			t.Errorf("%s: accepted=%v %+v", tt.name, r.Accepted, r.Failures)
		}
	}
}

func TestStatusSetters(t *testing.T) {
	tests := []struct {
		name, body string
		ok         bool
	}{
		{"set on the response", "res.status(409).send();\n  return;", true},
		{"set as a property", "res.statusCode = 409;\n  return;", false},
		{"number given to another method", "res.send(409);\n  return;", false},
		{"two statuses", "res.status(409);\n  res.status(200).send();\n  return;", false},
		{"computed status", "res.status(code);\n  res.status(409).send();\n  return;", false},
		{"no return statement", "res.status(409).send();", false},
	}
	for _, tt := range tests {
		ix := indexFiles(t, map[string]string{
			"src/api.ts": "export function create(res: any, code: number) {\n  " + tt.body + "\n}\n",
		}, reader.Options{})
		r := Check(Trace{
			GapID:      "g",
			Conclusion: Conclusion{Kind: "outcome", Operation: "POST /x", Condition: "conflict", Status: 409},
			Steps:      []Step{step("create", RelReturns, "create", cite(t, ix, "src/api.ts", tt.body))},
		}, knowledge.Gap{ID: "g", Operation: "POST /x", Symbol: "create"}, ix)
		if r.Accepted != tt.ok {
			t.Errorf("%s: accepted=%v %+v", tt.name, r.Accepted, r.Failures)
		}
	}
}
