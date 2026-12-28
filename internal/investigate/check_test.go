package investigate

import (
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

func TestAC_IN_1_EachCheckAlone(t *testing.T) {
	ix := ambiguous(t)
	excluded := indexDir(t, "../../testdata/spring/ambiguous", reader.Options{Exclude: []string{"ApiErrors.java"}})
	tests := []struct {
		name, want string
		change     func(*Trace)
		index      *reader.Index
	}{
		{"IN-1 to IN-6 valid", "", func(*Trace) {}, ix},
		{"IN-1 schema", CheckSchema, func(tr *Trace) { tr.Steps[0].Cite.Lines = []int{14} }, ix},
		{"IN-2 excluded file", CheckFile, func(*Trace) {}, excluded},
		{"IN-3 other quote", CheckQuote, func(tr *Trace) { tr.Steps[1].Cite.Quote = "throw new OutOfStockException();" }, ix},
		{"IN-4 first step elsewhere", CheckChain, func(tr *Trace) {
			tr.Steps[0] = step("OrderController.create", RelCalls, "OrderService.create",
				cite(t, ix, controller, "orderService.create(request);"))
			tr.Steps = append([]Step{tr.Steps[0], tr0(t, ix)}, tr.Steps[1:]...)
		}, ix},
		{"IN-5 unknown symbol", CheckSymbols, func(tr *Trace) { tr.Steps[2].To = "ApiErrors.nothing" }, ix},
		{"IN-6 other status", CheckStatus, func(tr *Trace) { tr.Conclusion.Status = 409 }, ix},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trace := orderTrace(t, ix)
			tt.change(&trace)
			expect(t, Check(trace, orderGap, tt.index), tt.want)
		})
	}
}

func tr0(t *testing.T, ix *reader.Index) Step { return orderTrace(t, ix).Steps[0] }

func TestAC_IN_2_Rejections(t *testing.T) {
	ix := ambiguous(t)
	tests := []struct {
		name, want, says string
		change           func(*Trace)
	}{
		{"invented line", CheckQuote, "not in lines", func(tr *Trace) {
			tr.Steps[1].Cite.Quote = "throw new CreditLimitException(\"made up\");"
		}},
		{"lines beyond the file", CheckQuote, "has no lines", func(tr *Trace) { tr.Steps[1].Cite.Lines = []int{500, 501} }},
		{"real line without the target", CheckSymbols, "that throws", func(tr *Trace) {
			tr.Steps[1].Cite = cite(t, ix, standard, "return new OrderResponse(1L, request.item(), request.quantity());")
		}},
		{"skipped step", CheckChain, "add the missing step", func(tr *Trace) {
			tr.Steps = []Step{tr.Steps[0], tr.Steps[2]}
		}},
		{"file outside the project", CheckFile, "not a file", func(tr *Trace) { tr.Steps[1].Cite.Path = "../../secrets.java" }},
		{"absolute path", CheckFile, "not a file", func(tr *Trace) { tr.Steps[1].Cite.Path = "C:/Windows/win.ini" }},
		{"braces only", CheckQuote, "no code", func(tr *Trace) { tr.Steps[1].Cite = cite(t, ix, standard, "}") }},
		{"import only", CheckQuote, "no code", func(tr *Trace) {
			tr.Steps[1].Cite = cite(t, ix, standard, "import org.springframework.stereotype.Service;")
		}},
		{"another gap", CheckChain, "names gap", func(tr *Trace) { tr.GapID = "gap-2" }},
		{"another operation", CheckChain, "operation of the gap", func(tr *Trace) { tr.Conclusion.Operation = "GET /x" }},
		{"the other implementation throws nothing", CheckSymbols, "that throws", func(tr *Trace) {
			premium := shop + "PremiumOrderService.java"
			tr.Steps[0] = step("OrderService.create", RelImplements, "PremiumOrderService.create",
				cite(t, ix, premium, "public class PremiumOrderService implements OrderService"))
			tr.Steps[1] = step("PremiumOrderService.create", RelThrows, "CreditLimitException",
				cite(t, ix, premium, "return new OrderResponse"))
		}},
		{"handler of another exception", CheckSymbols, "does not handle", func(tr *Trace) {
			tr.Conclusion.Status = 409
			tr.Steps[2] = step("CreditLimitException", RelHandledBy, "ApiErrors.inventory",
				cite(t, ix, apiErrors, "return ResponseEntity.status(HttpStatus.CONFLICT).build();"))
		}},
		{"condition without its exception", CheckChain, "condition", func(tr *Trace) {
			tr.Conclusion.Condition = "exception:OutOfStockException"
		}},
		{"exception without a handler", CheckChain, "handled_by", func(tr *Trace) {
			tr.Steps = tr.Steps[:2]
		}},
		{"success through an exception", CheckStatus, "2xx", func(tr *Trace) { tr.Conclusion.Condition = "success" }},
		{"unverifiable kind", CheckSchema, "cannot show", func(tr *Trace) {
			tr.Conclusion = Conclusion{Kind: "auth", Operation: orderGap.Operation}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trace := orderTrace(t, ix)
			tt.change(&trace)
			r := Check(trace, orderGap, ix)
			if r.Accepted || !checks(r)[tt.want] {
				t.Fatalf("want %s, got accepted=%v %+v", tt.want, r.Accepted, r.Failures)
			}
			var all strings.Builder
			for _, f := range r.Failures {
				all.WriteString(f.Message + "\n")
			}
			if !strings.Contains(all.String(), tt.says) {
				t.Fatalf("want a message with %q, got %s", tt.says, all.String())
			}
		})
	}
}

func TestInheritedExceptionUsesTheNearestHandler(t *testing.T) {
	ix := ambiguous(t)
	gap := knowledge.Gap{ID: "g", Operation: "POST /api/orders", Symbol: "OrderController.create"}
	inventory := shop + "InventoryService.java"
	trace := Trace{
		GapID:      "g",
		Conclusion: Conclusion{Kind: "outcome", Operation: gap.Operation, Condition: "exception:OutOfStockException", Status: 409},
		Steps: []Step{
			step("OrderController.create", RelCalls, "InventoryService.reserve",
				cite(t, ix, controller, "inventoryService.reserve(request.item(), request.quantity());")),
			step("InventoryService.reserve", RelThrows, "OutOfStockException",
				cite(t, ix, inventory, "throw new OutOfStockException(item);")),
			step("OutOfStockException", RelHandledBy, "ApiErrors.inventory",
				cite(t, ix, apiErrors, "return ResponseEntity.status(HttpStatus.CONFLICT).build();")),
		},
	}
	expect(t, Check(trace, gap, ix), "")
}

func TestStatusOfAnExceptionClass(t *testing.T) {
	ix := ambiguous(t)
	gap := knowledge.Gap{ID: "g", Operation: "GET /api/orders/{id}", Symbol: "OrderController.get"}
	archive, notFound := shop+"OrderArchive.java", shop+"OrderNotFoundException.java"
	trace := Trace{
		GapID:      "g",
		Conclusion: Conclusion{Kind: "outcome", Operation: gap.Operation, Condition: "not_found", Status: 404},
		Steps: []Step{
			step("OrderController.get", RelCalls, "OrderArchive.require",
				cite(t, ix, controller, "orderArchive.require(orderId);")),
			step("OrderArchive.require", RelThrows, "OrderNotFoundException",
				cite(t, ix, archive, "throw new OrderNotFoundException();")),
			step("OrderNotFoundException", RelHandledBy, "OrderNotFoundException",
				cite(t, ix, notFound, "@ResponseStatus(HttpStatus.NOT_FOUND)\npublic class OrderNotFoundException")),
		},
	}
	expect(t, Check(trace, gap, ix), "")
}

func TestCallAndResponseSchemaConclusions(t *testing.T) {
	ix := ambiguous(t)
	gap := knowledge.Gap{ID: "g", Operation: "POST /api/orders", Symbol: "OrderController.create"}
	call := Trace{
		GapID: "g",
		Conclusion: Conclusion{Kind: "call", Operation: gap.Operation,
			From: "OrderController.create", To: "StandardOrderService.create"},
		Steps: []Step{
			step("OrderController.create", RelCalls, "OrderService.create",
				cite(t, ix, controller, "orderService.create(request);")),
			tr0(t, ix),
		},
	}
	r := Check(call, gap, ix)
	expect(t, r, "")
	if r.Fact.Operation != "" || r.Fact.Value.To != "StandardOrderService.create" {
		t.Fatalf("fact: %+v", r.Fact)
	}
	// A call cannot skip from the interface to an implementation.
	call.Steps = []Step{step("OrderController.create", RelCalls, "PremiumOrderService.create",
		cite(t, ix, controller, "orderService.create(request);"))}
	call.Conclusion.To = "PremiumOrderService.create"
	expect(t, Check(call, gap, ix), CheckSymbols)

	schema := Trace{
		GapID:      "g",
		Conclusion: Conclusion{Kind: "response_schema", Operation: gap.Operation, Condition: "success", Schema: "OrderResponse"},
		Steps: []Step{step("OrderController.create", RelReturns, "OrderResponse", cite(t, ix, controller,
			"OrderResponse created = orderService.create(request);\n        return ResponseEntity.status(HttpStatus.CREATED).body(created);"))},
	}
	r = Check(schema, gap, ix)
	if r.Accepted {
		t.Fatal("the return statement does not name the schema")
	}
	schema.Steps[0].Cite = cite(t, ix, controller, `public ResponseEntity<OrderResponse> create(
            @Validated @RequestBody CreateOrderRequest request) {
        inventoryService.reserve(request.item(), request.quantity());
        OrderResponse created = orderService.create(request);
        return ResponseEntity.status(HttpStatus.CREATED).body(created);`)
	expect(t, Check(schema, gap, ix), "")
}

func TestAcceptedTraceBecomesATracedFact(t *testing.T) {
	ix := ambiguous(t)
	r := Check(orderTrace(t, ix), orderGap, ix)
	expect(t, r, "")
	fact, err := Attribute(r, "trace-1", "claude-code", "some-model")
	if err != nil {
		t.Fatal(err)
	}
	if fact.Origin() != knowledge.OriginAgentTraced || fact.Label() != knowledge.LabelAgentTraced {
		t.Errorf("origin %s", fact.Origin())
	}
	if fact.ID != "outcome:POST /api/orders:exception:CreditLimitException:402" {
		t.Errorf("id %s", fact.ID)
	}
	proof := fact.Evidence[0].Trace
	if len(proof.Citations) != 3 || proof.Agent != "claude-code" || len(proof.Assumptions) != 1 ||
		proof.Citations[1].Symbol != "shop.StandardOrderService.create" {
		t.Errorf("proof %+v", proof)
	}
	for _, ref := range proof.Citations {
		snippet, _ := ix.Snippet(ref.Path, ref.StartLine, ref.EndLine)
		if ref.Hash != knowledge.HashSnippet(snippet) {
			t.Errorf("hash of %s", ref.Path)
		}
	}
	if _, err := Attribute(Result{}, "t", "a", "m"); err == nil {
		t.Error("a rejected result was attributed")
	}
}
