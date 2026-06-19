// Package balancer contains the HTTP handler and backend selection logic.
package balancer

import (
	"net/http"

	"pulse/internal/backend"
)

// Balancer is the http.Handler that fronts the backend pool.
type Balancer struct {
	pool     *backend.Pool
	strategy Strategy
}

// New wires one backend pool with one selection strategy.
func New(pool *backend.Pool, s Strategy) *Balancer {
	return &Balancer{pool: pool, strategy: s}
}

// ServeHTTP selects a healthy backend, tracks the active request and delegates
// the actual HTTP forwarding to the reverse proxy attached to the backend.
func (lb *Balancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b := lb.strategy.Pick(lb.pool.Backends())
	if b == nil {
		http.Error(w, "no healthy backend", http.StatusServiceUnavailable)
		return
	}

	b.RecordRequest()
	b.IncConns()
	defer b.DecConns()

	b.Proxy.ServeHTTP(w, r)
}
