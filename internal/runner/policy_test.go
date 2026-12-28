package runner

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"sync/atomic"
	"testing"
)

var hosts = map[string][]string{
	"remote.test":  {"192.0.2.10"},
	"mixed.test":   {"127.0.0.1", "192.0.2.10"},
	"local.test":   {"127.0.0.1"},
	"mapped.test":  {"::ffff:192.0.2.10"},
	"unspec.test":  {"0.0.0.0"},
	"loop6.test":   {"::1"},
	"mapped4.test": {"::ffff:127.0.0.1"},
}

func TestAC_RN_2_AddressPolicy(t *testing.T) {
	tests := []struct {
		address string
		allow   bool
		blocked bool
	}{
		{address: "http://remote.test", blocked: true},
		{address: "http://mixed.test", blocked: true},
		{address: "http://mapped.test", blocked: true},
		{address: "http://unspec.test", blocked: true},
		{address: "http://unspec.test", allow: true, blocked: true},
		{address: "http://[::ffff:10.0.0.1]:8080", blocked: true},
		{address: "http://169.254.169.254", blocked: true},
		{address: "ftp://local.test", blocked: true},
		{address: "file:///etc/hosts", blocked: true},
		{address: "http://someone@local.test", blocked: true},
		{address: "http://local.test:8080"},
		{address: "https://loop6.test"},
		{address: "http://mapped4.test"},
		{address: "http://127.0.0.2"},
		{address: "http://[::1]:9"},
		{address: "http://remote.test", allow: true},
	}
	for _, tt := range tests {
		address, err := url.Parse(tt.address)
		if err != nil {
			t.Fatal(err)
		}
		policy := Policy{AllowNonLoopback: tt.allow, Lookup: fakeHosts(hosts)}
		_, err = policy.Check(context.Background(), address)
		if errors.Is(err, ErrBlocked) != tt.blocked || (!tt.blocked && err != nil) {
			t.Errorf("%s allow=%v: %v", tt.address, tt.allow, err)
		}
	}
}

func TestAC_RN_2_ARunIsBlockedBeforeDialling(t *testing.T) {
	var dials atomic.Int32
	options := Options{Lookup: fakeHosts(hosts), Dial: func(context.Context, string, string) (net.Conn, error) {
		dials.Add(1)
		return nil, errors.New("no network in tests")
	}}
	got := run(t, options, input(t, "http://remote.test", `[{"id":"a","operation":"GET /x"}]`))
	if got.Steps[0].State != StateBlocked || dials.Load() != 0 {
		t.Fatalf("state = %s, dials = %d", got.Steps[0].State, dials.Load())
	}
}

func TestAC_RN_2_TheDialIsPinnedToTheCheckedAddress(t *testing.T) {
	api := server(t, func(w http.ResponseWriter, r *http.Request) { respond(w, 200, `{}`) })
	t.Setenv("HTTP_PROXY", "http://proxy.test:3128")
	_, port, err := net.SplitHostPort(api.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	got := run(t, Options{Lookup: fakeHosts(hosts)},
		input(t, "http://local.test:"+port, `[{"id":"a","operation":"GET /x","assert":[{"status":200}]}]`))
	if got.State != RunPassed {
		t.Fatalf("got %+v", got.Steps[0])
	}
}

func TestAC_RN_2_RedirectOutsideIsBlocked(t *testing.T) {
	api := server(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://remote.test/x", http.StatusFound)
	})
	for _, follow := range []bool{false, true} {
		in := input(t, api.URL, `[{"id":"a","operation":"GET /x"}]`)
		in.Environment.FollowRedirects = follow
		got := run(t, Options{Lookup: fakeHosts(hosts)}, in).Steps[0]
		want := map[bool]StepState{false: StatePassed, true: StateBlocked}[follow]
		if got.State != want {
			t.Errorf("follow=%v: state = %s (%s)", follow, got.State, got.Message)
		}
	}
}

func TestRedirectsDropCredentialsAcrossOrigins(t *testing.T) {
	const token = "fake-token-000111"
	var received atomic.Value
	other := server(t, func(w http.ResponseWriter, r *http.Request) {
		received.Store(r.Header.Get("Authorization") + r.Header.Get("X-Trace") + r.URL.RawQuery)
		respond(w, 200, `{}`)
	})
	var same atomic.Value
	api := server(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/same":
			http.Redirect(w, r, "/away", http.StatusTemporaryRedirect)
		case "/away":
			same.Store(r.Header.Get("Authorization"))
			status := http.StatusFound
			if r.Method == http.MethodPost {
				status = http.StatusPermanentRedirect
			}
			http.Redirect(w, r, other.URL+"/x?api_key="+token+"&page=2", status)
		}
	})
	secrets := func(name string) (string, bool) { return token, name == "TOKEN" }
	for _, method := range []string{"GET", "POST"} {
		received.Store("")
		same.Store("")
		in := input(t, api.URL, `[{"id":"a","operation":"`+method+` /same",
			"request":{"headers":{"X-Trace":"t"},"body":{"a":1}}}]`)
		in.Environment.FollowRedirects = true
		in.Environment.Auth.Type, in.Environment.Auth.Token = "bearer", "env:TOKEN"
		in.Secrets = envSecrets(secrets)
		got := run(t, Options{}, in).Steps[0]
		if same.Load() != "Bearer "+token {
			t.Errorf("%s: the same origin got %q", method, same.Load())
		}
		want, state := "page=2", StatePassed
		if method == "POST" {
			want, state = "", StateBlocked
		}
		if received.Load() != want || got.State != state {
			t.Errorf("%s: other origin got %q, state %s (%s)", method, received.Load(), got.State, got.Message)
		}
	}
}

func TestTheNextCheckedAddressIsTried(t *testing.T) {
	api := server(t, func(w http.ResponseWriter, _ *http.Request) { respond(w, 200, `{}`) })
	_, port, err := net.SplitHostPort(api.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	// The server listens on 127.0.0.1 only, and ::1 comes first.
	options := Options{Lookup: fakeHosts(map[string][]string{"both.test": {"::1", "127.0.0.1"}})}
	got := run(t, options, input(t, "http://both.test:"+port, `[{"id":"a","operation":"GET /x"}]`))
	if got.State != RunPassed {
		t.Fatalf("got %+v", got.Steps[0])
	}
}
