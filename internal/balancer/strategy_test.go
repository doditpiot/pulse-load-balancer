package balancer

import (
	"testing"

	"pulse/internal/backend"
)

func newTestPool(t *testing.T, urls ...string) []*backend.Backend {
	t.Helper()
	pool, err := backend.NewPool(urls)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	return pool.Backends()
}

func TestRoundRobinCycles(t *testing.T) {
	bs := newTestPool(t, "http://a:1", "http://b:2", "http://c:3")
	rr := &RoundRobin{}

	got := make([]string, 0, 6)
	for i := 0; i < 6; i++ {
		got = append(got, rr.Pick(bs).URL.Host)
	}

	want := []string{"a:1", "b:2", "c:3", "a:1", "b:2", "c:3"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("pick %d: got %s, want %s (sequence %v)", i, got[i], want[i], got)
		}
	}
}

func TestRoundRobinSkipsDead(t *testing.T) {
	bs := newTestPool(t, "http://a:1", "http://b:2", "http://c:3")
	bs[1].SetAlive(false) // b is down

	rr := &RoundRobin{}
	for i := 0; i < 9; i++ {
		if got := rr.Pick(bs); got.URL.Host == "b:2" {
			t.Fatalf("picked a dead backend on iteration %d", i)
		}
	}
}

func TestRoundRobinAllDead(t *testing.T) {
	bs := newTestPool(t, "http://a:1", "http://b:2")
	for _, b := range bs {
		b.SetAlive(false)
	}
	if got := (&RoundRobin{}).Pick(bs); got != nil {
		t.Fatalf("expected nil when every backend is down, got %s", got.URL.Host)
	}
}

func TestLeastConnPicksFewest(t *testing.T) {
	bs := newTestPool(t, "http://a:1", "http://b:2")
	bs[0].IncConns()
	bs[0].IncConns() // a has 2 in-flight
	bs[1].IncConns() // b has 1 in-flight

	if got := (&LeastConn{}).Pick(bs); got.URL.Host != "b:2" {
		t.Fatalf("expected least loaded backend b:2, got %s", got.URL.Host)
	}
}

func TestLeastConnIgnoresDead(t *testing.T) {
	bs := newTestPool(t, "http://a:1", "http://b:2")
	bs[1].SetAlive(false) // b is idle but down
	bs[0].IncConns()      // a is alive but busier

	if got := (&LeastConn{}).Pick(bs); got.URL.Host != "a:1" {
		t.Fatalf("expected the only healthy backend a:1, got %s", got.URL.Host)
	}
}

func TestNewStrategyUnknown(t *testing.T) {
	if _, err := NewStrategy("magic"); err == nil {
		t.Fatal("expected an error for an unknown strategy")
	}
}
