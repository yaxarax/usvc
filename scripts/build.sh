#!/usr/bin/env bash
set -euo pipefail

mkdir -p bin
go build -trimpath -o ./bin/usvc ./cmd/usvc
echo "Built ./bin/usvc"
