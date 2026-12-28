package investigate

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

const yamlTrace = `gap_id: gap-1
conclusion:
  kind: outcome
  operation: POST /api/orders
  condition: conflict
  status: 409
steps:
  - from: A.a
    to: B.b
    relation: calls
    cite: { path: A.java, lines: [1, 2], quote: "b();" }
`

func TestDecode(t *testing.T) {
	decoded, err := Decode([]byte(yamlTrace))
	if err != nil {
		t.Fatal(err)
	}
	asJSON, err := json.Marshal(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Decode(asJSON); err != nil {
		t.Fatal(err)
	}
	many := decoded
	many.Steps = nil
	for range MaxSteps + 1 {
		many.Steps = append(many.Steps, decoded.Steps[0])
	}
	tooMany, _ := json.Marshal(many)
	bad := map[string]string{
		"unknown key":       yamlTrace + "extra: 1\n",
		"repeated key":      yamlTrace + "gap_id: other\n",
		"repeated JSON key": strings.Replace(string(asJSON), `{"gap_id"`, `{"gap_id":"x","gap_id"`, 1),
		"trailing data":     string(asJSON) + "{}",
		"two documents":     yamlTrace + "---\n" + yamlTrace,
		"anchor and alias":  strings.Replace(yamlTrace, "gap-1", "&a gap-1\nassumptions: [*a]", 1),
		"too large":         yamlTrace + "# " + strings.Repeat("x", MaxTraceBytes),
		"too many steps":    string(tooMany),
		"not a trace":       "hello",
		"empty":             "",
	}
	for name, data := range bad {
		if _, err := Decode([]byte(data)); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestAttemptsAllowTwoCorrections(t *testing.T) {
	ix := ambiguous(t)
	var a Attempts
	for i, left := range []int{2, 1, 0} {
		r, got, err := a.Submit("s", []byte("nonsense"), orderGap, ix)
		if err != nil || r.Accepted || got != left {
			t.Fatalf("attempt %d: %v %d %v", i, r.Accepted, got, err)
		}
	}
	good, _ := json.Marshal(orderTrace(t, ix))
	if _, _, err := a.Submit("s", good, orderGap, ix); !errors.Is(err, ErrNoAttempts) {
		t.Fatalf("fourth attempt: %v", err)
	}
	r, left, err := a.Submit("another", good, orderGap, ix)
	if err != nil || !r.Accepted || left != 2 {
		t.Fatalf("new session: %v %d %v", r.Failures, left, err)
	}
}
