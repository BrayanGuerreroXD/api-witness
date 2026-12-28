package runner

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

func TestAssertions(t *testing.T) {
	got := newAnswer(&reply{
		status: 200,
		header: http.Header{"X-Id": {"7"}},
		body: []byte(`{"big":9007199254740993,"f":0.1,"items":[{"name":"a"}],"none":null,
			"when":"2026-12-27T10:00:00Z","map":{"a":1}}`),
	}, 20*time.Millisecond)
	tests := []struct {
		assertion string
		passed    bool
	}{
		{`{"body":"big","equals":9007199254740993}`, true},
		{`{"body":"big","equals":9007199254740992}`, false},
		{`{"body":"f","equals":0.10}`, true},
		{`{"body":"f","in":[1,0.1]}`, true},
		{`{"body":"f","equals":"0.1"}`, false},
		{`{"body":"items[0].name","equals":"a"}`, true},
		{`{"body":"items[1].name","exists":false}`, true},
		{`{"body":"none","equals":null}`, true},
		{`{"body":"missing","equals":null}`, false},
		{`{"body":"none","exists":true}`, true},
		{`{"body":"big","type":"integer"}`, true},
		{`{"body":"f","type":"integer"}`, false},
		{`{"body":"when","type":"datetime"}`, true},
		{`{"body":"items","type":"array<ref:Item>"}`, true},
		{`{"body":"map","type":"map<string>"}`, false},
		{`{"body":"items","equals":[{"name":"a"}]}`, true},
		{`{"body":"a..b","exists":false}`, false},
		{`{"header":"x-id","equals":"7"}`, true},
		{`{"header":"x-none","exists":true}`, false},
		{`{"max_ms":10}`, false},
		{`{"max_ms":100}`, true},
	}
	for _, tt := range tests {
		var a scenario.Assertion
		if err := json.Unmarshal([]byte(tt.assertion), &a); err != nil {
			t.Fatal(err)
		}
		if result := evaluate(a, got); result.passed != tt.passed {
			t.Errorf("%s: passed = %v (%+v)", tt.assertion, result.passed, result)
		}
	}
}
