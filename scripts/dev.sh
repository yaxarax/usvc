#!/usr/bin/env bash
set -euo pipefail

exec air \
  --build.cmd "go build -o ./tmp/usvc ./cmd/usvc" \
  --build.entrypoint "./tmp/usvc"
