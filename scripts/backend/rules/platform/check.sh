#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../../../.." && pwd)"
cd "$ROOT"
GO111MODULE=off go run scripts/backend/rules/platform/check-platform-architecture*.go
