#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1 && pwd)"
source "${SCRIPT_DIR}/../lib/paths.sh"
source "${SCRIPT_DIR}/../lib/common.sh"
source "${SCRIPT_DIR}/../lib/go.sh"

require_command go

# Keep annotation outputs stable from generation through compilation. The
# generator's own lock protects publication; this outer lock prevents a
# concurrent standard build/test command from replacing the overlay while Go
# is consuming it.
VERIFICATION_LOCK_DIR="${BACKEND_DIR}/.backend-verification.lock"
until mkdir "${VERIFICATION_LOCK_DIR}" 2>/dev/null; do sleep 0.1; done
cleanup_verification_lock() { rmdir "${VERIFICATION_LOCK_DIR}" 2>/dev/null || true; }
trap cleanup_verification_lock EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

sync_backend_go_modules
BACKEND_VERIFICATION_LOCK_HELD=1 bash "${SCRIPT_DIR}/generate-annotations.sh"

# go vet cannot read virtual source paths that are present only in a Go overlay.
# Run compiled generated-code tests with -vet=off, and vet ordinary packages separately.
log_info "Running backend tests with the generated annotation overlay"
(
  cd -- "${BACKEND_DIR}"
  go test -p=1 -vet=off -overlay="${BACKEND_DIR}/.generated/overlay.json" "$@"
)
# The school module wildcard no longer includes the independent Core module.
(
  cd -- "${CORE_DIR}"
  go test -p=1 -vet=off -overlay="${BACKEND_DIR}/.generated/overlay.json" ./...
)

# The Platform-specific shared library is an independent Go module.
(
  cd -- "${PLATFORM_LIB_DIR}"
  GOWORK=off go test -p=1 ./...
)
