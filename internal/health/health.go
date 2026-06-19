package health

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"pulse/internal/backend"
)

type Options struct {
	Interval time.Duration
	Timeout  time.Duration
	Path     string
}

// Checker probes every backend on a fixed interval and flips its alive flag.
type Checker struct {
	pool   *backend.Pool
	opts   Options
	client *http.Client
}

func New(pool *backend.Pool, opts Options) *Checker {
	if opts.Interval <= 0 {
		opts.Interval = 10 * time.Second
	}
	if opts.Timeout <= 0 {
		opts.Timeout = 2 * time.Second
	}
	if opts.Path == "" {
		opts.Path = "/"
	}
	return &Checker{
		pool:   pool,
		opts:   opts,
		client: &http.Client{Timeout: opts.Timeout},
	}
}

// Start runs the checker until ctx is cancelled. It probes once immediately so
// the pool reflects reality before the first request arrives.
func (c *Checker) Start(ctx context.Context) {
	go c.loop(ctx)
}

func (c *Checker) loop(ctx context.Context) {
	c.checkAll(ctx)

	ticker := time.NewTicker(c.opts.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.checkAll(ctx)
		}
	}
}

func (c *Checker) checkAll(ctx context.Context) {
	for _, b := range c.pool.Backends() {
		go c.check(ctx, b)
	}
}

func (c *Checker) check(ctx context.Context, b *backend.Backend) {
	target := strings.TrimRight(b.URL.String(), "/") + "/" + strings.TrimLeft(c.opts.Path, "/")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		c.markDown(b, err.Error())
		return
	}

	resp, err := c.client.Do(req)
	if err != nil {
		c.markDown(b, err.Error())
		return
	}
	resp.Body.Close()

	healthy := resp.StatusCode >= 200 && resp.StatusCode < 400
	if healthy {
		if !b.Alive() {
			log.Printf("health: %s is back up", b.URL)
		}
		b.SetAlive(true)
		return
	}
	c.markDown(b, http.StatusText(resp.StatusCode))
}

func (c *Checker) markDown(b *backend.Backend, reason string) {
	if b.Alive() {
		log.Printf("health: %s is down (%s)", b.URL, reason)
	}
	b.SetAlive(false)
}
