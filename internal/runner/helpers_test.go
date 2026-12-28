package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"regexp"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

// testResolver is a small stand-in for the variable resolver.
type testResolver map[string]any

var reference = regexp.MustCompile(`\{\{([^}]+)\}\}`)

func (r testResolver) Resolve(value any) (any, error) {
	s, ok := value.(string)
	if !ok {
		return value, nil
	}
	if m := reference.FindStringSubmatch(s); m != nil && m[0] == s {
		v, found := r[m[1]]
		if !found {
			return nil, fmt.Errorf("undefined variable %q", m[1])
		}
		return v, nil
	}
	var missing error
	out := reference.ReplaceAllStringFunc(s, func(match string) string {
		name := match[2 : len(match)-2]
		v, found := r[name]
		if !found {
			missing = fmt.Errorf("undefined variable %q", name)
		}
		return fmt.Sprint(v)
	})
	return out, missing
}

func (r testResolver) Set(name string, value any) { r[name] = value }

type fixedAnnotator struct{ label knowledge.Label }

func (a fixedAnnotator) Annotate(scenario.Step, int) (knowledge.Label, []knowledge.Evidence) {
	source := knowledge.SourceRef{Path: "src/Users.java", StartLine: 10, EndLine: 12}
	return a.label, []knowledge.Evidence{{Type: knowledge.EvidenceSource, Source: &source}}
}

func server(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(handler)
	t.Cleanup(s.Close)
	return s
}

func respond(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

// steps decodes the steps of a scenario written as JSON.
func steps(t *testing.T, text string) scenario.Scenario {
	t.Helper()
	var list []scenario.Step
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	if err := decoder.Decode(&list); err != nil {
		t.Fatal(err)
	}
	return scenario.Scenario{Schema: scenario.SchemaV1, ID: "s", Name: "s", Steps: list}
}

func input(t *testing.T, baseURL, stepList string) Input {
	t.Helper()
	return Input{
		Scenario: steps(t, stepList), ScenarioHash: "hash", EnvironmentName: "local",
		Environment: config.Environment{BaseURL: baseURL}, Resolver: testResolver{},
	}
}

func run(t *testing.T, options Options, in Input) Run {
	t.Helper()
	out, err := New(options).Run(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// fakeHosts resolves names without any network.
func fakeHosts(hosts map[string][]string) HostLookup {
	return func(_ context.Context, host string) ([]netip.Addr, error) {
		var out []netip.Addr
		for _, address := range hosts[host] {
			out = append(out, netip.MustParseAddr(address))
		}
		if out == nil {
			return nil, fmt.Errorf("no such host %q", host)
		}
		return out, nil
	}
}
