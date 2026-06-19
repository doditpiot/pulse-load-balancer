// Package backend contains the upstream server model used by Pulse.
//
// A backend wraps one target URL, its reverse proxy and the runtime state used
// by the balancer: health state, active connections and simple request/failure
// counters. Keeping this state in one small package makes the balancing code
// easier to read and keeps the admin endpoint independent from proxy details.
package backend

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync/atomic"
)

// Backend is a single upstream server behind the load balancer.
type Backend struct {
	URL   *url.URL
	Proxy *httputil.ReverseProxy

	alive          atomic.Bool
	conns          atomic.Int64
	totalRequests  atomic.Int64
	failedRequests atomic.Int64
	lastError      atomic.Value // stores a string
}

// SetAlive updates the backend health flag.
func (b *Backend) SetAlive(v bool) { b.alive.Store(v) }

// Alive reports whether this backend can currently receive traffic.
func (b *Backend) Alive() bool { return b.alive.Load() }

// IncConns increments the number of in-flight requests handled by this backend.
func (b *Backend) IncConns() { b.conns.Add(1) }

// DecConns decrements the number of in-flight requests handled by this backend.
func (b *Backend) DecConns() { b.conns.Add(-1) }

// Conns returns the number of in-flight requests.
func (b *Backend) Conns() int64 { return b.conns.Load() }

// RecordRequest increments the total request counter for admin statistics.
func (b *Backend) RecordRequest() { b.totalRequests.Add(1) }

// TotalRequests returns the number of requests routed to this backend.
func (b *Backend) TotalRequests() int64 { return b.totalRequests.Load() }

// RecordFailure increments the failure counter and stores the last error.
func (b *Backend) RecordFailure(reason string) {
	b.failedRequests.Add(1)
	b.lastError.Store(strings.TrimSpace(reason))
}

// FailedRequests returns the number of proxy or health failures observed.
func (b *Backend) FailedRequests() int64 { return b.failedRequests.Load() }

// LastError returns the last recorded error for this backend, if any.
func (b *Backend) LastError() string {
	if v := b.lastError.Load(); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// Pool is the set of backends the balancer chooses from.
type Pool struct {
	backends []*Backend
}

// NewPool builds a backend for each URL. Backends start alive; the health
// checker corrects that on its first pass if any are actually down.
func NewPool(rawURLs []string) (*Pool, error) {
	if len(rawURLs) == 0 {
		return nil, fmt.Errorf("no backends configured")
	}

	pool := &Pool{}
	for _, raw := range rawURLs {
		u, err := url.Parse(raw)
		if err != nil {
			return nil, fmt.Errorf("invalid backend %q: %w", raw, err)
		}
		if u.Scheme == "" || u.Host == "" {
			return nil, fmt.Errorf("backend %q needs a scheme and host", raw)
		}

		rp := httputil.NewSingleHostReverseProxy(u)
		b := &Backend{URL: u, Proxy: rp}

		// Keep the default reverse-proxy rewrite, then add the forwarding
		// headers a backend usually expects behind an HTTP proxy.
		base := rp.Director
		rp.Director = func(req *http.Request) {
			base(req)
			req.Header.Set("X-Forwarded-Host", req.Host)
			req.Header.Set("X-Forwarded-Proto", forwardedProto(req))
			appendForwardedFor(req)
		}

		// If the upstream connection breaks, remove the backend from rotation
		// right away instead of waiting for the next active health probe.
		rp.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
			b.RecordFailure(err.Error())
			b.SetAlive(false)
			http.Error(w, "backend unavailable", http.StatusBadGateway)
		}

		b.SetAlive(true)
		pool.backends = append(pool.backends, b)
	}
	return pool, nil
}

// Backends returns the live slice used by the balancer and admin endpoints.
func (p *Pool) Backends() []*Backend { return p.backends }

func forwardedProto(req *http.Request) string {
	if req.TLS == nil {
		return "http"
	}
	return "https"
}

func appendForwardedFor(req *http.Request) {
	host, _, err := net.SplitHostPort(req.RemoteAddr)
	if err != nil || host == "" {
		return
	}
	prior := req.Header.Get("X-Forwarded-For")
	if prior == "" {
		req.Header.Set("X-Forwarded-For", host)
		return
	}
	req.Header.Set("X-Forwarded-For", prior+", "+host)
}
