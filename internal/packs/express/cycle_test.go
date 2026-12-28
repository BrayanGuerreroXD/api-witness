package express

import (
	"slices"
	"testing"
)

// The first call is caught, so what the second one of two functions that call
// each other throws is all that reaches the client.
func TestAC_RD_12_MutualRecursionLosesNoError(t *testing.T) {
	for _, order := range [][2]string{{"ping", "pong"}, {"pong", "ping"}} {
		out := analyse(t, write(t, map[string]string{
			"package.json": manifest4,
			"index.js": `const express = require('express');
const app = express();
class Missing extends Error { constructor() { super(); this.status = 404; } }
class Taken extends Error { constructor() { super(); this.status = 409; } }
function ping() { pong(); throw new Missing(); }
function pong() { ping(); throw new Taken(); }
app.get('/x', (req, res) => {
  try { ` + order[0] + `(); } catch (e) {}
  ` + order[1] + `();
  res.json({});
});
`,
		}))
		ids, _ := summary(out)
		for _, want := range []string{"outcome:GET /x:exception:Missing:404", "outcome:GET /x:exception:Taken:409"} {
			if !slices.Contains(ids, want) {
				t.Errorf("%s caught, then %s: no %s in %v", order[0], order[1], want, ids)
			}
		}
	}
}
