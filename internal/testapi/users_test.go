package testapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const validBody = `{"name":"Example User","email":"a@example.test","role":"MEMBER"}`

func call(h http.Handler, method, path, body string, header ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if len(header) == 2 {
		r.Header.Set(header[0], header[1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestAC_SC_7_UsersBehaveLikeFixture(t *testing.T) {
	h := New(Options{})
	second := strings.Replace(validBody, "a@", "b@", 1)
	tests := []struct {
		name, method, path, body string
		status                   int
	}{
		{"create", "POST", basePath, validBody, 201},
		{"duplicate email in another case", "POST", basePath, strings.Replace(validBody, "a@", "A@", 1), 409},
		{"blank name", "POST", basePath, strings.Replace(second, "Example User", "  ", 1), 400},
		{"short name", "POST", basePath, strings.Replace(second, "Example User", "x", 1), 400},
		{"bad email", "POST", basePath, strings.Replace(second, "b@example.test", "nope", 1), 400},
		{"missing role", "POST", basePath, `{"name":"Example","email":"c@example.test"}`, 400},
		{"unknown role", "POST", basePath, strings.Replace(second, "MEMBER", "ROOT", 1), 400},
		{"blank city", "POST", basePath, strings.Replace(second, "}", `,"address":{"street":"a","city":""}}`, 1), 400},
		{"malformed", "POST", basePath, "{", 400},
		{"create second", "POST", basePath, second, 201},
		{"list", "GET", basePath, "", 200},
		{"huge page", "GET", basePath + "?page=9223372036854775807&size=9223372036854775807", "", 200},
		{"bad page", "GET", basePath + "?page=x", "", 400},
		{"get", "GET", basePath + "/1", "", 200},
		{"unknown id", "GET", basePath + "/99", "", 404},
		{"bad id", "GET", basePath + "/x", "", 400},
		{"update own email", "PUT", basePath + "/1", validBody, 200},
		{"update to taken email", "PUT", basePath + "/1", second, 409},
		{"update unknown", "PUT", basePath + "/99", validBody, 404},
		{"invalid update of unknown", "PUT", basePath + "/99", "{}", 400},
		{"delete", "DELETE", basePath + "/1", "", 204},
		{"delete again", "DELETE", basePath + "/1", "", 404},
		{"email is free again", "POST", basePath, validBody, 201},
	}
	for _, tt := range tests {
		if got := call(h, tt.method, tt.path, tt.body); got.Code != tt.status {
			t.Errorf("%s: status %d, want %d (%s)", tt.name, got.Code, tt.status, got.Body)
		}
	}
}

func TestSwitches(t *testing.T) {
	tests := []struct {
		name    string
		options Options
		body    string
		header  []string
		status  int
		check   func(*httptest.ResponseRecorder) bool
	}{
		{"no token", Options{Token: "test-token"}, validBody, nil, 401, nil},
		{"token", Options{Token: "test-token"}, validBody, []string{"Authorization", "Bearer test-token"}, 201, nil},
		{"wrong validation status", Options{WrongValidationStatus: true}, "{}", nil, 422, nil},
		{"redirect", Options{RedirectTo: "http://other.test/x"}, validBody, nil, 307,
			func(w *httptest.ResponseRecorder) bool { return w.Header().Get("Location") == "http://other.test/x" }},
		{"huge body", Options{HugeBody: true}, validBody, nil, 201,
			func(w *httptest.ResponseRecorder) bool {
				return w.Body.Len() > HugeBodySize && json.Valid(w.Body.Bytes())
			}},
		{"invalid json", Options{InvalidJSON: true}, validBody, nil, 201,
			func(w *httptest.ResponseRecorder) bool { return !json.Valid(w.Body.Bytes()) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := call(New(tt.options), "POST", basePath, tt.body, tt.header...)
			if w.Code != tt.status {
				t.Fatalf("status %d, want %d", w.Code, tt.status)
			}
			if tt.check != nil && !tt.check(w) {
				t.Error("response does not show the switch")
			}
		})
	}
}

func TestSlowStopsWhenRequestIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	r := httptest.NewRequestWithContext(ctx, "GET", basePath, nil)
	done := make(chan struct{})
	go func() {
		New(Options{Slow: time.Hour}).ServeHTTP(httptest.NewRecorder(), r)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("handler kept waiting after cancellation")
	}
}
