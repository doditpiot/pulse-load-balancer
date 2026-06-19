# Pulse

**Author:** HAMAILI Ahmed-Imad

Pulse is a small HTTP load balancer written in Go. It accepts traffic on one port, selects a healthy upstream backend, and forwards the request using Go's standard `httputil.ReverseProxy`.

The project was written as a compact way to understand how the basic parts of a reverse proxy fit together: backend pools, request distribution, health checks, passive failure detection, admin metrics and graceful shutdown.

![Pulse architecture](docs/figures/pulse-architecture.png)

## What Pulse does

- Proxies HTTP requests to a configured list of backend services.
- Supports two balancing strategies:
  - `round_robin`
  - `least_conn`
- Runs active health checks against each backend.
- Marks a backend down when a proxied request fails.
- Exposes a separate admin listener with `/healthz` and `/stats`.
- Tracks per-backend runtime counters:
  - health state
  - active connections
  - total routed requests
  - failed requests
  - last error
- Adds forwarding headers before sending traffic upstream.
- Shuts down cleanly on `CTRL+C` or `SIGTERM`.
- Uses only the Go standard library.

## Repository layout

```txt
cmd/pulse/              CLI entry point and HTTP server wiring
examples/backend/       Small demo backend used for local tests
internal/admin/         Admin HTTP endpoints: /healthz and /stats
internal/backend/       Backend model, reverse proxy setup and runtime counters
internal/balancer/      Load balancing handler and selection strategies
internal/config/        JSON configuration loading and validation
internal/health/        Background active health checker
docs/figures/           Architecture and strategy diagrams
docs/screenshots/       Demo run and admin endpoint captures
results/                Saved output from the local verification run
scripts/linux/          Build, test and demo scripts for Linux/macOS
scripts/windows/        Build, test and demo scripts for Windows
```

## Configuration

Pulse reads a JSON configuration file.

```json
{
  "port": 8080,
  "admin_port": 8081,
  "strategy": "round_robin",
  "health_check": {
    "interval_seconds": 10,
    "timeout_seconds": 2,
    "path": "/health"
  },
  "backends": [
    "http://localhost:9001",
    "http://localhost:9002",
    "http://localhost:9003"
  ]
}
```

| Field | Role |
| --- | --- |
| `port` | Public listener used by clients. |
| `admin_port` | Private/admin listener used for `/healthz` and `/stats`. |
| `strategy` | Backend selection strategy: `round_robin` or `least_conn`. |
| `health_check.interval_seconds` | Delay between health probes. |
| `health_check.timeout_seconds` | Timeout for one health probe. |
| `health_check.path` | HTTP path used to check backend health. |
| `backends` | List of upstream base URLs. |

If optional values are missing, the config loader applies safe defaults. At least one backend is required, and the public and admin ports must be different.

## How request routing works

A request goes through the following path:

```txt
Client
  -> Pulse public port
  -> balancing strategy chooses a healthy backend
  -> backend active connection counter is incremented
  -> reverse proxy forwards the HTTP request
  -> backend response is returned to the client
  -> active connection counter is decremented
```

The selected backend receives forwarding headers such as:

```txt
X-Forwarded-For
X-Forwarded-Host
X-Forwarded-Proto
```

These headers are useful when the backend needs to know the original client address or the original host used by the client.

## Load balancing strategies

![Balancing strategies](docs/figures/balancing-strategies.png)

### Round robin

`round_robin` sends requests to healthy backends in order. If a backend is down, it is skipped.

Example with three healthy backends:

```txt
api-1 -> api-2 -> api-3 -> api-1 -> api-2 -> api-3
```

This strategy is simple and predictable. It works well when the backend instances have similar capacity and similar request duration.

### Least connections

`least_conn` sends the next request to the healthy backend with the smallest number of active in-flight requests.

This is useful when requests do not all take the same amount of time. A backend that is already processing many slow requests receives less new traffic until its active count drops.

## Health checking

Pulse uses two failure signals.

### Active health checks

The health checker periodically sends an HTTP request to each backend at the configured health path.

```txt
GET backend_url + health_check.path
```

Responses in the `2xx` or `3xx` range are considered healthy. Any other response, timeout or connection error marks the backend as down.

### Passive failure detection

If the reverse proxy fails while handling a real client request, Pulse marks that backend down immediately. This avoids waiting for the next active health probe before removing it from rotation.

## Admin endpoints

The admin server runs on `admin_port`.

### Liveness check

```bash
curl http://localhost:8081/healthz
```

Expected response:

```txt
ok
```

### Runtime stats

```bash
curl http://localhost:8081/stats
```

Example response:

```json
{
  "service": "pulse",
  "time_utc": "2026-06-19T20:50:48Z",
  "backends": [
    {
      "url": "http://localhost:9001",
      "alive": true,
      "active_connections": 0,
      "total_requests": 3,
      "failed_requests": 0
    }
  ]
}
```

## Local demo

The repository includes a tiny demo backend. Each instance returns its own name so the balancing sequence is easy to see.

### Linux/macOS

```bash
scripts/linux/build.sh
scripts/linux/run-demo.sh
```

### Windows

Open three backend terminals:

```bat
scripts\windows\run-demo-backends.bat
```

Then start Pulse:

```bat
scripts\windows\run-pulse.bat
```

Send requests:

```bat
curl http://localhost:8080
curl http://localhost:8081/stats
```

The Linux demo uses `config.demo.json` and ports `18080` and `18081` to avoid conflicts with applications that often use port `8080`.

## Verified run

This is the local demo output after building and running three demo backends.

![Terminal demo](docs/screenshots/terminal-demo.png)

The admin endpoint shows the live backend state after the requests were distributed.

![Admin stats](docs/screenshots/admin-stats.png)

## Build and test

### With Make

```bash
make build
make test
make vet
```

### Without Make

```bash
go build -trimpath -o bin/pulse ./cmd/pulse
go test ./...
go vet ./...
```

The test suite checks:

- round-robin ordering
- skipping dead backends
- empty pool behaviour
- least-connections selection
- config defaults and validation
- admin health and stats endpoints

## Docker

Build the image:

```bash
make docker
```

Run it:

```bash
docker run -p 8080:8080 -p 8081:8081 pulse:latest
```

The image uses a multi-stage build: Go builds the binary, then the runtime image contains only the compiled binary and the configuration file.

## Notes and limits

Pulse is intentionally small. It focuses on the core mechanics of a load balancer instead of trying to replace nginx, HAProxy or Envoy.

Current limits:

- no TLS termination
- no weighted balancing yet
- no retries across different backends after a failed request
- HTTP health checks only
- no dynamic config reload

Those limits are useful extension points if the project is expanded later.

## Suggested GitHub description

```txt
Small Go HTTP load balancer with round-robin and least-connections strategies, active health checks, passive failure detection and admin runtime stats.
```

## License

MIT
