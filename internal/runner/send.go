package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/redact"
)

const maxRedirects = 10

// crossOriginHeaders are the only headers sent to another origin: any other
// may carry a credential.
var crossOriginHeaders = []string{"Accept", "Accept-Language", "Content-Type", "User-Agent"}

// failure is why a step got no readable answer.
type failure struct {
	state   StepState
	message string
}

// reply is a response as read from the network.
type reply struct {
	status    int
	header    http.Header
	body      []byte
	truncated bool
	encoded   bool // the body is compressed in a way that cannot be read
}

// sender sends one step, following redirects when the environment allows it.
type sender struct {
	policy          Policy
	followRedirects bool
	maxBody         int64
	redactor        *redact.Redactor
}

// send performs the exchange. parent is the context the user cancels; ctx adds
// the time limit of the step.
func (s sender) send(parent, ctx context.Context, out *outgoing) (*reply, *failure) {
	method, address, header, body := out.method, out.url, out.header.Clone(), out.body
	crossed := false
	for hop := 0; ; hop++ {
		target, problem := s.check(parent, ctx, out.url, address)
		if problem != nil {
			return nil, problem
		}
		response, connected, err := s.roundTrip(ctx, target, method, address, header, body)
		if err != nil {
			return nil, classify(parent, ctx, err, connected)
		}

		learnHeaders(s.redactor, response.Header)
		location := response.Header.Get("Location")
		if !s.followRedirects || location == "" || !isRedirect(response.StatusCode) {
			return s.read(parent, ctx, response)
		}
		_ = response.Body.Close() // the body of a redirect is not used
		if hop == maxRedirects {
			return nil, &failure{StateInvalidResponse, fmt.Sprintf("more than %d redirects", maxRedirects)}
		}
		next, err := address.Parse(location)
		if err != nil {
			return nil, &failure{StateInvalidResponse, "the redirect address cannot be read"}
		}
		next.Fragment, next.RawFragment = "", ""

		status := response.StatusCode
		if status != http.StatusTemporaryRedirect && status != http.StatusPermanentRedirect && method != http.MethodHead {
			method, body = http.MethodGet, nil
			header.Del("Content-Type")
		}
		if crossed || !sameOrigin(out.url, next) {
			crossed = true
			if len(body) > 0 {
				return nil, &failure{StateBlocked, "the redirect would send the request body to another origin"}
			}
			header = s.keepSafe(header)
			if next, err = s.stripCredentials(next, out.secretQuery); err != nil {
				return nil, &failure{StateBlocked, err.Error()}
			}
		}
		address = next
	}
}

// check applies the address policy to the next hop. The permission of the
// environment for addresses outside loopback covers its own host only: a
// redirect to any other host must lead to loopback.
func (s sender) check(parent, ctx context.Context, base, address *url.URL) (Target, *failure) {
	policy := s.policy
	elsewhere := !strings.EqualFold(address.Hostname(), base.Hostname())
	if elsewhere {
		policy.AllowNonLoopback = false
	}
	target, err := policy.Check(ctx, address)
	switch {
	case err == nil:
		return target, nil
	case elsewhere && ctx.Err() == nil:
		return Target{}, &failure{StateBlocked, fmt.Sprintf(
			"the redirect to %q is not allowed: only the host of this environment and loopback addresses are",
			address.Hostname())}
	}
	return Target{}, classify(parent, ctx, err, false)
}

func (s sender) roundTrip(ctx context.Context, target Target, method string, address *url.URL,
	header http.Header, body []byte) (*http.Response, bool, error) {
	connected := false
	// GotConn runs once the connection, and its TLS handshake, succeeded.
	ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		GotConn: func(httptrace.GotConnInfo) { connected = true },
	})
	var reader io.Reader
	if len(body) > 0 {
		reader = bytes.NewReader(body)
	}
	request, err := http.NewRequestWithContext(ctx, method, address.String(), reader)
	if err != nil {
		return nil, false, fmt.Errorf("%w: the request cannot be built", ErrBlocked)
	}
	request.Header = header.Clone()
	// RoundTrip follows no redirect, holds no cookie and retries nothing on a
	// new connection.
	response, err := s.policy.transport(target).RoundTrip(request)
	return response, connected, err
}

func (s sender) read(parent, ctx context.Context, response *http.Response) (*reply, *failure) {
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(response.Body, s.maxBody+1))
	if err != nil {
		return nil, classify(parent, ctx, fmt.Errorf("read the response body: %w", err), true)
	}
	out := &reply{status: response.StatusCode, header: response.Header, body: body}
	if int64(len(body)) > s.maxBody {
		out.body, out.truncated = body[:s.maxBody], true
	}
	encoding := strings.ToLower(response.Header.Get("Content-Encoding"))
	out.encoded = !response.Uncompressed && encoding != "" && encoding != "identity" && len(body) > 0
	return out, nil
}

// stripCredentials removes credentials from the address of another origin.
func (s sender) stripCredentials(address *url.URL, secretQuery string) (*url.URL, error) {
	out := *address
	out.User = nil
	query := out.Query()
	for name, values := range query {
		if name == secretQuery || s.redactor.Sensitive(name) || slices.ContainsFunc(values, s.redactor.Holds) {
			query.Del(name)
		}
	}
	out.RawQuery = query.Encode()
	if s.redactor.Holds(out.String()) || s.redactor.Holds(out.Path) {
		return nil, errors.New("the redirect would send a secret to another origin")
	}
	return &out, nil
}

// keepSafe keeps the headers that may follow a redirect to another origin.
func (s sender) keepSafe(header http.Header) http.Header {
	out := http.Header{}
	for _, name := range crossOriginHeaders {
		if values := header.Values(name); len(values) > 0 && !slices.ContainsFunc(values, s.redactor.Holds) {
			out[name] = slices.Clone(values)
		}
	}
	return out
}

func isRedirect(status int) bool {
	switch status {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
		http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return true
	}
	return false
}

// sameOrigin compares scheme, host and port.
func sameOrigin(a, b *url.URL) bool {
	port := func(u *url.URL) string {
		if p := u.Port(); p != "" {
			return p
		}
		if u.Scheme == "https" {
			return "443"
		}
		return "80"
	}
	return a.Scheme == b.Scheme && strings.EqualFold(a.Hostname(), b.Hostname()) && port(a) == port(b)
}

// classify names the state of a step whose exchange failed.
func classify(parent, ctx context.Context, err error, connected bool) *failure {
	var network net.Error
	switch {
	case parent.Err() != nil:
		return &failure{StateCancelled, "the run was cancelled"}
	case errors.Is(ctx.Err(), context.DeadlineExceeded) || (errors.As(err, &network) && network.Timeout()):
		return &failure{StateTimeout, "no complete answer in time"}
	case errors.Is(err, ErrBlocked):
		return &failure{StateBlocked, err.Error()}
	case connected:
		return &failure{StateInvalidResponse, "the response could not be read: " + err.Error()}
	default:
		return &failure{StateUnreachable, "the API could not be reached: " + err.Error()}
	}
}
