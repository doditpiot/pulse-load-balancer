package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"pulse/internal/backend"
)

func TestHealthz(t *testing.T) {
	pool, err := backend.NewPool([]string{"http://localhost:9001"})
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	Handler(pool).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.String() != "ok\n" {
		t.Fatalf("body = %q", rec.Body.String())
	}
}

func TestStatsContainsBackendState(t *testing.T) {
	pool, err := backend.NewPool([]string{"http://localhost:9001"})
	if err != nil {
		t.Fatal(err)
	}
	pool.Backends()[0].RecordRequest()

	req := httptest.NewRequest(http.MethodGet, "/stats", nil)
	rec := httptest.NewRecorder()

	Handler(pool).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body struct {
		Backends []struct {
			URL           string `json:"url"`
			TotalRequests int64  `json:"total_requests"`
		} `json:"backends"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(body.Backends) != 1 || body.Backends[0].URL != "http://localhost:9001" {
		t.Fatalf("unexpected stats body: %+v", body)
	}
	if body.Backends[0].TotalRequests != 1 {
		t.Fatalf("total_requests = %d, want 1", body.Backends[0].TotalRequests)
	}
}
