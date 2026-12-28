package runner

import (
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

func TestReferencedVariablesAreSentAndMasked(t *testing.T) {
	const secret = "quiet-value-1234"
	var received string
	target := server(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		received = r.URL.Query().Get("tenant") + " " + string(body)
		respond(w, 200, string(body))
	})
	in := input(t, target.URL, `[{"id":"a","operation":"POST /a","request":{
		"query":{"tenant":"{{env.tenant}}"},"body":{"note":"{{env.hidden}}"}}}]`)
	in.Environment.Vars = map[string]string{"tenant": "acme", "hidden": "env:HIDDEN", "unused": "env:UNUSED"}
	var asked []string
	in.Secrets = config.Secrets{LookupEnv: func(name string) (string, bool) {
		asked = append(asked, name)
		return secret, true
	}}
	values, err := Variables(in.Environment, in.Secrets, scenario.EnvNames(in.Scenario))
	if err != nil {
		t.Fatal(err)
	}
	in.Resolver = scenario.NewResolver(values, time.Now, rand.Reader)
	out := run(t, Options{}, in)

	if received != `acme {"note":"`+secret+`"}` {
		t.Errorf("sent %q", received)
	}
	stored, err := json.Marshal(out)
	if err != nil || strings.Contains(string(stored), secret) || !strings.Contains(string(stored), "acme") {
		t.Errorf("result: %s %v", stored, err)
	}
	for _, name := range asked {
		if name != "HIDDEN" {
			t.Errorf("read %s, which the scenario does not use", name)
		}
	}
}
