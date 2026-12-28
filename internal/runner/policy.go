package runner

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"time"
)

// HostLookup resolves a host name to its addresses.
type HostLookup func(ctx context.Context, host string) ([]netip.Addr, error)

// DialFunc opens a connection to an address.
type DialFunc func(ctx context.Context, network, address string) (net.Conn, error)

// ErrBlocked says that the address policy refused a target before anything was
// sent to it.
var ErrBlocked = errors.New("blocked by policy")

const (
	// maxResponseHeaders bounds the size of the response headers.
	maxResponseHeaders = 1 << 20
	// fallbackDelay is how long one address is waited for before the next.
	fallbackDelay = 250 * time.Millisecond
)

// Policy decides which addresses a run may connect to (RN-3 to RN-5).
type Policy struct {
	// AllowNonLoopback is the user's permission for this environment.
	AllowNonLoopback bool
	Lookup           HostLookup // nil uses the system resolver
	Dial             DialFunc   // nil uses the system dialer
}

// Target is a checked destination. Connections go to these addresses only.
type Target struct {
	addresses []netip.AddrPort
}

// Addresses returns the checked addresses.
func (t Target) Addresses() []netip.AddrPort { return t.addresses }

// Check resolves the host of an address and checks every result. Only http and
// https are allowed. A name with one refused address is refused as a whole.
func (p Policy) Check(ctx context.Context, address *url.URL) (Target, error) {
	if address.Scheme != "http" && address.Scheme != "https" {
		return Target{}, fmt.Errorf("%w: only http and https are allowed", ErrBlocked)
	}
	if address.User != nil {
		return Target{}, fmt.Errorf("%w: the address contains credentials", ErrBlocked)
	}
	host := address.Hostname()
	if host == "" {
		return Target{}, fmt.Errorf("%w: the address has no host", ErrBlocked)
	}
	port := uint64(80)
	if address.Scheme == "https" {
		port = 443
	}
	if text := address.Port(); text != "" {
		var err error
		if port, err = strconv.ParseUint(text, 10, 16); err != nil || port == 0 {
			return Target{}, fmt.Errorf("%w: invalid port", ErrBlocked)
		}
	}

	addresses, err := p.resolve(ctx, host)
	if err != nil {
		return Target{}, fmt.Errorf("resolve %q: %w", host, err)
	}
	var target Target
	for _, ip := range addresses {
		if err := p.allow(ip); err != nil {
			return Target{}, fmt.Errorf("%w: %q resolves to %s, %w", ErrBlocked, host, ip, err)
		}
		target.addresses = append(target.addresses, netip.AddrPortFrom(ip.Unmap(), uint16(port)))
	}
	return target, nil
}

func (p Policy) resolve(ctx context.Context, host string) ([]netip.Addr, error) {
	if ip, err := netip.ParseAddr(host); err == nil {
		return []netip.Addr{ip}, nil
	}
	lookup := p.Lookup
	if lookup == nil {
		lookup = func(ctx context.Context, host string) ([]netip.Addr, error) {
			return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		}
	}
	addresses, err := lookup(ctx, host)
	if err == nil && len(addresses) == 0 {
		err = errors.New("no address found")
	}
	return addresses, err
}

func (p Policy) allow(ip netip.Addr) error {
	// An IPv4-mapped IPv6 address is judged as the IPv4 address it reaches.
	plain := ip.Unmap()
	switch {
	case !plain.IsValid() || plain.Zone() != "" || plain.IsUnspecified() || plain.IsMulticast() ||
		plain == netip.AddrFrom4([4]byte{255, 255, 255, 255}):
		return errors.New("which is not a usable address")
	case !p.AllowNonLoopback && !plain.IsLoopback():
		return errors.New("which is not a loopback address and this environment does not allow it")
	}
	return nil
}

// transport returns a transport that connects to the checked addresses only,
// whatever name the request carries, ignores any proxy and keeps no
// connection for another request.
func (p Policy) transport(target Target) *http.Transport {
	dial := p.Dial
	if dial == nil {
		dial = (&net.Dialer{}).DialContext
	}
	return &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return dialFirst(ctx, dial, network, target.addresses)
		},
		DisableKeepAlives:      true,
		MaxResponseHeaderBytes: maxResponseHeaders,
	}
}

// dialFirst returns the first connection made to one of the checked addresses.
// The next address is tried when one fails or is slow, so that a server that
// listens on one family of localhost does not delay every request.
func dialFirst(ctx context.Context, dial DialFunc, network string, addresses []netip.AddrPort) (net.Conn, error) {
	if len(addresses) == 0 {
		return nil, fmt.Errorf("%w: no checked address", ErrBlocked)
	}
	type attempt struct {
		conn net.Conn
		err  error
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make(chan attempt)
	done := make(chan struct{})
	defer close(done)

	next, pending := 0, 0
	start := func() {
		address := addresses[next].String()
		next++
		pending++
		go func() {
			conn, err := dial(ctx, network, address)
			select {
			case results <- attempt{conn, err}:
			case <-done:
				if conn != nil {
					_ = conn.Close() // another address won
				}
			}
		}()
	}

	var failures []error
	start()
	for pending > 0 {
		var delay <-chan time.Time
		if next < len(addresses) {
			delay = time.After(fallbackDelay)
		}
		select {
		case <-delay:
			start()
		case result := <-results:
			pending--
			if result.err == nil {
				return result.conn, nil
			}
			failures = append(failures, result.err)
			if next < len(addresses) {
				start()
			}
		}
	}
	return nil, errors.Join(failures...)
}
