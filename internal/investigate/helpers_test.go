package investigate

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/project"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

func indexDir(t *testing.T, dir string, opts reader.Options) *reader.Index {
	t.Helper()
	root, err := project.NewRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	ix, err := reader.Build(context.Background(), root, opts, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return ix
}

func indexFiles(t *testing.T, files map[string]string, opts reader.Options) *reader.Index {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return indexDir(t, dir, opts)
}

// cite quotes text, found at its first place in a file of the index.
func cite(t *testing.T, ix *reader.Index, path, quote string) Citation {
	t.Helper()
	text, ok := ix.TextFile(path)
	if !ok {
		t.Fatalf("no file %s", path)
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	at := strings.Index(text, quote)
	if at < 0 {
		t.Fatalf("%s does not hold %q", path, quote)
	}
	start := strings.Count(text[:at], "\n") + 1
	return Citation{Path: path, Lines: []int{start, start + strings.Count(quote, "\n")}, Quote: quote}
}

func step(from, relation, to string, c Citation) Step {
	return Step{From: from, To: to, Relation: relation, Cite: c}
}

const (
	shop       = "src/main/java/shop/"
	standard   = shop + "StandardOrderService.java"
	controller = shop + "OrderController.java"
	apiErrors  = shop + "ApiErrors.java"
)

func ambiguous(t *testing.T) *reader.Index {
	t.Helper()
	return indexDir(t, filepath.Join("..", "..", "testdata", "spring", "ambiguous"), reader.Options{})
}

var orderGap = knowledge.Gap{
	ID: "gap-1", Reason: knowledge.GapMultipleImplementations,
	Operation: "POST /api/orders", Symbol: "OrderService.create",
}

// orderTrace resolves OrderService.create to the primary service and its
// credit limit.
func orderTrace(t *testing.T, ix *reader.Index) Trace {
	t.Helper()
	return Trace{
		GapID: orderGap.ID,
		Conclusion: Conclusion{
			Kind: "outcome", Operation: orderGap.Operation,
			Condition: "exception:CreditLimitException", Status: 402,
		},
		Steps: []Step{
			step("OrderService.create", RelImplements, "StandardOrderService.create",
				cite(t, ix, standard, "@Primary\n@Service\npublic class StandardOrderService")),
			step("StandardOrderService.create", RelThrows, "CreditLimitException",
				cite(t, ix, standard, "throw new CreditLimitException();")),
			step("CreditLimitException", RelHandledBy, "ApiErrors.creditLimit",
				cite(t, ix, apiErrors, "@ExceptionHandler(CreditLimitException.class)\n    @ResponseStatus(HttpStatus.PAYMENT_REQUIRED)")),
		},
		Assumptions: []string{"The premium profile is off."},
	}
}

func checks(r Result) map[string]bool {
	out := map[string]bool{}
	for _, f := range r.Failures {
		out[f.Check] = true
	}
	return out
}

// expect requires acceptance when want is empty, else rejection by exactly that
// check.
func expect(t *testing.T, r Result, want string) {
	t.Helper()
	if want == "" {
		if !r.Accepted {
			t.Fatalf("rejected: %+v", r.Failures)
		}
		return
	}
	if r.Accepted || len(checks(r)) != 1 || !checks(r)[want] {
		t.Fatalf("want only %s, got accepted=%v %+v", want, r.Accepted, r.Failures)
	}
}
