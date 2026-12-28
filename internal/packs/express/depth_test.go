package express

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// deepCalls has a handler that reaches x() through seven calls, and then, when
// direct says so, by itself. The function x calls, after two more, throws.
func deepCalls(direct bool) string {
	var code strings.Builder
	code.WriteString("const express = require('express');\nconst app = express();\n" +
		"class Missing extends Error { constructor() { super(); this.status = 404; } }\n")
	for i := 1; i < 7; i++ {
		fmt.Fprintf(&code, "function a%d() { a%d(); }\n", i, i+1)
	}
	second := ""
	if direct {
		second = "x();"
	}
	code.WriteString("function a7() { x(); }\nfunction x() { y(); }\nfunction y() { z(); }\n" +
		"function z() { throw new Missing(); }\n" +
		"app.get('/x', (req, res) => { a1(); " + second + " res.json({}); });\n")
	return code.String()
}

func TestAC_RD_12_ADepthLimitIsNeverSilent(t *testing.T) {
	for _, direct := range []bool{false, true} {
		out := analyse(t, write(t, map[string]string{"package.json": manifest4, "index.js": deepCalls(direct)}))
		ids, gaps := summary(out)
		found := slices.Contains(ids, "outcome:GET /x:exception:Missing:404")
		limited := slices.ContainsFunc(gaps, func(g string) bool { return strings.HasPrefix(g, "limit_reached ") })
		if found != direct || limited == direct {
			t.Errorf("called directly too: %v; outcome %v, limit gap %v", direct, found, limited)
		}
	}
}
