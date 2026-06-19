package balancer

import (
	"fmt"
	"sync/atomic"

	"pulse/internal/backend"
)

// Strategy decides which backend handles the next request. It only ever
// returns a healthy backend, or nil when none are available.
type Strategy interface {
	Pick(backends []*backend.Backend) *backend.Backend
	Name() string
}

func NewStrategy(name string) (Strategy, error) {
	switch name {
	case "round_robin", "":
		return &RoundRobin{}, nil
	case "least_conn", "least_connections":
		return &LeastConn{}, nil
	default:
		return nil, fmt.Errorf("unknown strategy %q (use round_robin or least_conn)", name)
	}
}

// RoundRobin hands out backends in order, skipping any that are down.
type RoundRobin struct {
	counter atomic.Uint64
}

func (r *RoundRobin) Name() string { return "round_robin" }

func (r *RoundRobin) Pick(backends []*backend.Backend) *backend.Backend {
	n := len(backends)
	if n == 0 {
		return nil
	}
	start := int(r.counter.Add(1) - 1)
	for i := 0; i < n; i++ {
		b := backends[(start+i)%n]
		if b.Alive() {
			return b
		}
	}
	return nil
}

// LeastConn sends the request to the healthy backend with the fewest
// in-flight connections.
type LeastConn struct{}

func (l *LeastConn) Name() string { return "least_conn" }

func (l *LeastConn) Pick(backends []*backend.Backend) *backend.Backend {
	var best *backend.Backend
	for _, b := range backends {
		if !b.Alive() {
			continue
		}
		if best == nil || b.Conns() < best.Conns() {
			best = b
		}
	}
	return best
}
