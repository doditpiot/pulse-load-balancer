// Package admin exposes small operator endpoints for Pulse.
//
// The admin server is intentionally separated from the proxy listener. That
// makes it possible to keep monitoring endpoints reachable only from a private
// interface or from localhost while the public listener handles user traffic.
package admin

import (
	"encoding/json"
	"net/http"
	"time"

	"pulse/internal/backend"
)

type backendStat struct {
	URL               string `json:"url"`
	Alive             bool   `json:"alive"`
	ActiveConnections int64  `json:"active_connections"`
	TotalRequests     int64  `json:"total_requests"`
	FailedRequests    int64  `json:"failed_requests"`
	LastError         string `json:"last_error,omitempty"`
}

type statsResponse struct {
	Service  string        `json:"service"`
	TimeUTC  string        `json:"time_utc"`
	Backends []backendStat `json:"backends"`
}

// Handler serves the operator-facing endpoints on the admin port.
func Handler(pool *backend.Pool) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})

	mux.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		stats := make([]backendStat, 0, len(pool.Backends()))
		for _, b := range pool.Backends() {
			stats = append(stats, backendStat{
				URL:               b.URL.String(),
				Alive:             b.Alive(),
				ActiveConnections: b.Conns(),
				TotalRequests:     b.TotalRequests(),
				FailedRequests:    b.FailedRequests(),
				LastError:         b.LastError(),
			})
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(statsResponse{
			Service:  "pulse",
			TimeUTC:  time.Now().UTC().Format(time.RFC3339),
			Backends: stats,
		})
	})

	return mux
}
