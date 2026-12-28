package core

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

const shop = "src/main/java/shop/"

// shopTrace resolves the gap of the ambiguous fixture to the primary
// implementation, whose credit limit gives 402.
func shopTrace(gap string) string {
	cite := func(file string, start, end int, quote string) map[string]any {
		return map[string]any{"path": shop + file, "lines": []int{start, end}, "quote": quote}
	}
	step := func(from, to, relation string, c map[string]any) map[string]any {
		return map[string]any{"from": from, "to": to, "relation": relation, "cite": c}
	}
	data, _ := json.Marshal(map[string]any{
		"gap_id": gap,
		"conclusion": map[string]any{
			"kind": "outcome", "operation": "POST /api/orders",
			"condition": "exception:CreditLimitException", "status": 402,
		},
		"steps": []any{
			step("OrderService.create", "StandardOrderService.create", "implements",
				cite("StandardOrderService.java", 8, 8,
					"public class StandardOrderService implements OrderService {")),
			step("StandardOrderService.create", "CreditLimitException", "throws",
				cite("StandardOrderService.java", 13, 13, "throw new CreditLimitException();")),
			step("CreditLimitException", "ApiErrors.creditLimit", "handled_by",
				cite("ApiErrors.java", 17, 19, "@ExceptionHandler(CreditLimitException.class) "+
					"@ResponseStatus(HttpStatus.PAYMENT_REQUIRED) public void creditLimit()")),
		},
		"assumptions": []string{"The premium profile is off."},
	})
	return string(data)
}

type shopFixture struct {
	*Service
	id, root, gap string
}

// newShop analyses a copy of the ambiguous fixture with the shipped packs.
func newShop(t *testing.T, options Options) shopFixture {
	t.Helper()
	t.Setenv(config.HomeEnv, t.TempDir())
	paths, err := config.DefaultPaths()
	if err != nil {
		t.Fatal(err)
	}
	options.Paths = paths
	root := filepath.Join(t.TempDir(), "shop")
	if err := os.CopyFS(root, os.DirFS(filepath.Join("..", "..", "..", "testdata", "spring", "ambiguous"))); err != nil {
		t.Fatal(err)
	}
	f := shopFixture{Service: newService(t, options), root: root}
	view, err := f.Analyze(context.Background(), app.AnalyzeRequest{Path: root}, nil)
	if err != nil {
		t.Fatal(err)
	}
	f.id = view.ID
	gaps, err := f.ListGaps(context.Background(), app.ListGapsRequest{ProjectID: f.id})
	if err != nil || len(gaps.Items) != 1 {
		t.Fatalf("gaps: %+v %v", gaps, err)
	}
	f.gap = gaps.Items[0].ID
	return f
}

func (f shopFixture) submit(t *testing.T, trace string) (app.TraceResult, error) {
	t.Helper()
	return f.SubmitTrace(context.Background(), app.SubmitTraceRequest{
		ProjectID: f.id, Trace: json.RawMessage(trace), Agent: "claude", Model: "m1",
	})
}

func (f shopFixture) traced(t *testing.T) []app.FactView {
	t.Helper()
	view, err := f.GetOperation(context.Background(),
		app.OperationRequest{ProjectID: f.id, Operation: "POST /api/orders"})
	if err != nil {
		t.Fatal(err)
	}
	var out []app.FactView
	for _, fact := range view.Outcomes {
		if fact.Label == knowledge.LabelAgentTraced {
			out = append(out, fact)
		}
	}
	return out
}

func TestAC_IN_3_AnAcceptedTraceIsTracedByAgent(t *testing.T) {
	f := newShop(t, Options{})
	ctx := context.Background()
	result, err := f.submit(t, shopTrace(f.gap))
	if err != nil || !result.Accepted || len(result.FactIDs) != 1 {
		t.Fatalf("submit: %+v %v", result, err)
	}
	facts := f.traced(t)
	if len(facts) != 1 || facts[0].Value.Status != 402 || facts[0].Origin != knowledge.OriginAgentTraced {
		t.Fatalf("facts: %+v", facts)
	}
	proof := facts[0].Evidence[0].Trace
	if proof.Agent != "claude" || proof.Model != "m1" || len(proof.Citations) != 3 || len(proof.Assumptions) != 1 {
		t.Errorf("evidence: %+v", proof)
	}
	trace, err := f.GetTrace(ctx, app.TraceRequest{ProjectID: f.id, TraceID: result.TraceID})
	if err != nil || trace.Agent != "claude" || !strings.Contains(string(trace.Trace), `"steps"`) {
		t.Errorf("trace: %+v %v", trace, err)
	}
	gaps, err := f.ListGaps(ctx, app.ListGapsRequest{ProjectID: f.id})
	if err != nil || len(gaps.Items[0].TraceIDs) != 1 {
		t.Errorf("gaps: %+v %v", gaps, err)
	}

	// A changed cited snippet makes the fact stale (IN-19).
	file := filepath.Join(f.root, filepath.FromSlash(shop+"StandardOrderService.java"))
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	write(t, file, strings.Replace(string(data), "throw new CreditLimitException();", "return null;", 1))
	if facts := f.traced(t); len(facts) != 1 || !facts[0].Stale {
		t.Errorf("after the change: %+v", facts)
	}
}

func TestARejectedTraceMayBeCorrectedTwice(t *testing.T) {
	f := newShop(t, Options{})
	wrong := strings.Replace(shopTrace(f.gap), `"status":402`, `"status":409`, 1)
	for i, left := range []int{2, 1, 0} {
		result, err := f.submit(t, wrong)
		if err != nil || result.Accepted || result.AttemptsLeft != left || len(result.Failures) == 0 ||
			result.Failures[0].Check == "" {
			t.Fatalf("attempt %d: %+v %v", i+1, result, err)
		}
	}
	_, err := f.submit(t, shopTrace(f.gap))
	wantCode(t, err, app.CodeBlockedByPolicy)
	if len(f.traced(t)) != 0 {
		t.Error("a rejected trace stored a fact")
	}
	_, err = f.submit(t, `{"gap_id":"gap-none"}`)
	wantCode(t, err, app.CodeNotFound)
	_, err = f.submit(t, `[]`)
	wantCode(t, err, app.CodeInvalidInput)
}
