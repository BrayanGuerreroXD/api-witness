package knowledge

import (
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	outcome := func(e ...Evidence) Fact {
		return Fact{
			ID: "outcome:POST /a:success:201", Kind: KindOutcome, Operation: "POST /a",
			Value: Value{Condition: ConditionSuccess, Status: 201}, Evidence: e,
		}
	}
	noTrigger := ruleRecord(">=1", "")
	noTrigger.Rule.Trigger = SourceRef{}
	noFile := sourceRecord()
	noFile.Source.Path = ""
	escaping := sourceRecord()
	escaping.Source.Path = "../secret"
	twoPayloads := sourceRecord()
	twoPayloads.Contract = contractRecord().Contract
	noModel := traceRecord()
	noModel.Trace.Model = ""

	hypothesis := outcome()
	hypothesis.ProposedBy = "agent:x"
	badType := outcome(sourceRecord())
	badType.Value.Type = "String"
	noStatus := outcome(sourceRecord())
	noStatus.Value.Status = 0

	tests := []struct {
		name string
		fact Fact
		want string // part of the error; empty means valid
	}{
		{"source", outcome(sourceRecord()), ""},
		{"rule without a file", outcome(noTrigger), ""},
		{"contract", outcome(contractRecord()), ""},
		{"trace", outcome(traceRecord()), ""},
		{"hypothesis", hypothesis, ""},
		{"no evidence", outcome(), "evidence is required"},
		{"source without a file", outcome(noFile), "source path"},
		{"path escapes", outcome(escaping), "source path"},
		{"two payloads", outcome(twoPayloads), "no other payload"},
		{"unknown record type", outcome(Evidence{Type: "run"}), "unknown type"},
		{"trace without model", outcome(noModel), "trace requires"},
		{"bad neutral type", badType, "unknown type"},
		{"outcome without status", noStatus, "outcome requires"},
	}
	for _, tt := range tests {
		err := tt.fact.Validate()
		switch {
		case tt.want == "" && err != nil:
			t.Errorf("%s: %v", tt.name, err)
		case tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)):
			t.Errorf("%s: got %v, want %q", tt.name, err, tt.want)
		}
	}
}
