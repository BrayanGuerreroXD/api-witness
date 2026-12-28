package core

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAC_SE_3_AKeptTraceIsMasked(t *testing.T) {
	value := strings.Join([]string{"Zq9", "trace", "Xv7"}, "")
	trace := json.RawMessage(`{"gap_id":"g","steps":[{"line":9007199254740993,` +
		`"quote":"private String password = \"` + value + `\";"}],"assumptions":["the password=` + value + `"]}`)
	kept, err := maskDocument(trace, maskSource)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(kept), value) || !strings.Contains(string(kept), "9007199254740993") {
		t.Fatalf("kept %s", kept)
	}
}
