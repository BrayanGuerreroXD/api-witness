package knowledge

import (
	"fmt"
	"testing"
)

func ref() SourceRef {
	return SourceRef{Path: "src/A.java", StartLine: 1, EndLine: 2, Symbol: "A.b", Hash: HashSnippet("x")}
}

func sourceRecord() Evidence { r := ref(); return Evidence{Type: EvidenceSource, Source: &r} }

func ruleRecord(versionRange, detected string) Evidence {
	return Evidence{Type: EvidenceRule, Rule: &RuleRef{
		ID: "r", Framework: "f", VersionRange: versionRange, DetectedVersion: detected, Trigger: ref(),
	}}
}

func contractRecord() Evidence {
	return Evidence{Type: EvidenceContract, Contract: &ContractRef{Path: "api.yaml", Pointer: "/paths", Hash: "h"}}
}

func traceRecord() Evidence {
	return Evidence{Type: EvidenceTrace, Trace: &TraceRef{ID: "t", Agent: "a", Model: "m", Citations: []SourceRef{ref()}}}
}

func TestAC_KM_1_OriginOfEveryEvidencePair(t *testing.T) {
	records := map[string]Evidence{
		"source":     sourceRecord(),
		"rule":       ruleRecord(">=1", "2.0"),
		"unversions": ruleRecord(">=1", ""),
		"contract":   contractRecord(),
		"trace":      traceRecord(),
	}
	singles := map[string]Origin{
		"source": OriginDeclared, "rule": OriginFrameworkRule, "unversions": OriginHypothesis,
		"contract": OriginDeclared, "trace": OriginAgentTraced,
	}
	pairs := map[[2]string]Origin{
		{"source", "source"}: OriginDerived, {"source", "rule"}: OriginDeclared,
		{"source", "unversions"}: OriginDeclared, {"source", "contract"}: OriginDeclared,
		{"source", "trace"}: OriginDeclared, {"rule", "rule"}: OriginFrameworkRule,
		{"rule", "unversions"}: OriginFrameworkRule, {"rule", "contract"}: OriginDeclared,
		{"rule", "trace"}: OriginFrameworkRule, {"unversions", "unversions"}: OriginHypothesis,
		{"unversions", "contract"}: OriginDeclared, {"unversions", "trace"}: OriginAgentTraced,
		{"contract", "contract"}: OriginDeclared, {"contract", "trace"}: OriginDeclared,
		{"trace", "trace"}: OriginAgentTraced,
	}
	if want := len(records) * (len(records) + 1) / 2; len(pairs) != want {
		t.Fatalf("table covers %d pairs, want %d", len(pairs), want)
	}
	for name, want := range singles {
		if got := (Fact{Evidence: []Evidence{records[name]}}).Origin(); got != want {
			t.Errorf("%s: got %s, want %s", name, got, want)
		}
	}
	for pair, want := range pairs {
		for _, order := range [][2]string{pair, {pair[1], pair[0]}} {
			f := Fact{Evidence: []Evidence{records[order[0]], records[order[1]]}}
			if got := f.Origin(); got != want {
				t.Errorf("%v: got %s, want %s", order, got, want)
			}
		}
	}
}

func TestOriginEdgeCases(t *testing.T) {
	withParts := sourceRecord()
	withParts.Parts = []SourceRef{ref()}
	tests := []struct {
		name     string
		evidence []Evidence
		origin   Origin
		label    Label
	}{
		{"nothing", nil, OriginHypothesis, LabelNeedsReview},
		{"parts stay declared", []Evidence{withParts}, OriginDeclared, LabelDeclared},
		{"derived", []Evidence{sourceRecord(), sourceRecord()}, OriginDerived, LabelDerived},
		{"version independent rule", []Evidence{ruleRecord("", "")}, OriginFrameworkRule, LabelFrameworkRule},
		{"trace", []Evidence{traceRecord()}, OriginAgentTraced, LabelAgentTraced},
		{"empty payload", []Evidence{{Type: EvidenceSource}}, OriginHypothesis, LabelNeedsReview},
	}
	for _, tt := range tests {
		f := Fact{Evidence: tt.evidence}
		if got := fmt.Sprint(f.Origin(), "/", f.Label()); got != fmt.Sprint(tt.origin, "/", tt.label) {
			t.Errorf("%s: got %s", tt.name, got)
		}
	}
}
