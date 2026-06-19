#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."

mkdir -p bin
go build -trimpath -o bin/pulse ./cmd/pulse
echo "Built bin/pulse"
