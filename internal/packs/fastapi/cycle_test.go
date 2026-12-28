package fastapi

import (
	"slices"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// cycleApp calls two functions that call each other: the first call is caught,
// so what the second one raises is all that reaches the client.
func cycleApp(caught, then string) string {
	return `from fastapi import FastAPI, HTTPException

app = FastAPI()

def ping(n):
    pong(n)
    raise HTTPException(status_code=404)

def pong(n):
    ping(n)
    raise HTTPException(status_code=409)

@app.get("/x")
def read(n: int):
    try:
        ` + caught + `(n)
    except HTTPException:
        pass
    ` + then + `(n)
`
}

func TestAC_RD_12_MutualRecursionLosesNoException(t *testing.T) {
	for _, order := range [][2]string{{"ping", "pong"}, {"pong", "ping"}} {
		out := projectOf(t, map[string]string{
			"requirements.txt": "fastapi==0.115.0\n",
			"main.py":          cycleApp(order[0], order[1]),
		})
		var statuses []int
		for _, f := range out.Facts {
			if f.Kind == knowledge.KindOutcome {
				statuses = append(statuses, f.Value.Status)
			}
		}
		for _, want := range []int{404, 409} {
			if !slices.Contains(statuses, want) {
				t.Errorf("%s caught, then %s: no outcome %d in %v", order[0], order[1], want, statuses)
			}
		}
	}
}
