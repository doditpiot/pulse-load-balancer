#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."

mkdir -p bin logs

go build -o bin/pulse ./cmd/pulse
go build -o bin/demo-backend ./examples/backend

./bin/demo-backend -addr :9001 -name api-1 > logs/api-1.log 2>&1 &
P1=$!
./bin/demo-backend -addr :9002 -name api-2 > logs/api-2.log 2>&1 &
P2=$!
./bin/demo-backend -addr :9003 -name api-3 > logs/api-3.log 2>&1 &
P3=$!
./bin/pulse -config config.demo.json > logs/pulse.log 2>&1 &
LB=$!

cleanup() {
  kill "$LB" "$P1" "$P2" "$P3" >/dev/null 2>&1 || true
}
trap cleanup EXIT

sleep 2

echo "Requests through Pulse:"
for i in $(seq 1 9); do
  curl -s http://localhost:18080
 done

echo
echo "Admin stats:"
curl -s http://localhost:18081/stats
