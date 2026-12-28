package scenario

import (
	"encoding/json"
	"testing"
)

func TestAssertionJSONKeepsEquals(t *testing.T) {
	tests := []struct {
		in        string
		hasEquals bool
	}{
		{`{"body":"a","equals":null}`, true},
		{`{"body":"a","equals":false}`, true},
		{`{"body":"a","equals":9007199254740993}`, true},
		{`{"body":"a","exists":false}`, false},
	}
	for _, tt := range tests {
		var a Assertion
		if err := json.Unmarshal([]byte(tt.in), &a); err != nil {
			t.Fatal(err)
		}
		out, err := json.Marshal(a)
		if err != nil {
			t.Fatal(err)
		}
		if a.HasEquals != tt.hasEquals || string(out) != tt.in {
			t.Errorf("%s became %s (has equals %v)", tt.in, out, a.HasEquals)
		}
	}
}

func TestAC_KM_2_AssertionJSONRejectsAnOrigin(t *testing.T) {
	var a Assertion
	if json.Unmarshal([]byte(`{"status":200,"origin":"declared"}`), &a) == nil {
		t.Error("accepted an origin")
	}
}
