# Verification notes

Author: HAMAILI Ahmed-Imad

The project was checked with the Go toolchain before packaging.

```txt
go test ./...     OK
go vet ./...      OK
go build ./cmd/pulse     OK
scripts/linux/run-demo.sh OK
```

The demo run starts three small backend servers, launches Pulse, sends requests through the public listener and then reads the admin statistics endpoint.

The captured output is saved in:

```txt
results/demo-output.txt
docs/screenshots/terminal-demo.png
docs/screenshots/admin-stats.png
```
