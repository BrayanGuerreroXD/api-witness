//go:build newman

package newman_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
)

const generators = `schema: apiwitness.scenario/v1
id: generators
name: Generators
vars:
  owner: "{{$randomEmail}}"
steps:
  - id: send
    operation: POST /things
    request:
      query: { to: "{{$randomEmail}}", n: "{{$randomInt}}" }
      headers: { X-Mail: "{{$randomEmail}}" }
      body: { email: "{{$randomEmail}}", owner: "{{owner}}", text: "cc {{$randomEmail}}", n: "{{$randomInt}}" }
    assert:
      - status: 200
`

// Every mail address, from either runner, is one that cannot reach anybody.
func TestGeneratedMailStaysUnderExampleDotCom(t *testing.T) {
	var mu sync.Mutex
	var received []string
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		defer mu.Unlock()
		received = append(received, strings.Join([]string{string(body), r.URL.Query().Get("to"),
			r.Header.Get("X-Mail"), "n=" + r.URL.Query().Get("n")}, " "))
	}))
	defer server.Close()
	compare(t, decode(t, generators), func(*testing.T) target {
		return target{baseURL: server.URL, token: token}
	})

	mail := regexp.MustCompile(`[A-Za-z0-9._-]+@[A-Za-z0-9.-]+`)
	if len(received) != 2 {
		t.Fatalf("received %q", received)
	}
	for _, request := range received {
		addresses := mail.FindAllString(request, -1)
		if len(addresses) != 5 || slices.ContainsFunc(addresses, func(a string) bool {
			return !strings.HasSuffix(a, "@example.com")
		}) {
			t.Errorf("addresses = %q in %s", addresses, request)
		}
		if strings.Contains(request, "{{") || !regexp.MustCompile(` n=[1-9][0-9]*$`).MatchString(request) {
			t.Errorf("request = %s", request)
		}
	}
}
