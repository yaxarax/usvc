#!/usr/bin/env bash
set -euo pipefail

go install -trimpath ./cmd/usvc
echo "Installed usvc to $(go env GOPATH)/bin (or GOBIN)"
