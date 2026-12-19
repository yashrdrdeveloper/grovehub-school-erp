#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(
  cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1
  pwd
)"

source "${SCRIPT_DIR}/../../lib/paths.sh"
source "${SCRIPT_DIR}/../../lib/common.sh"
source "${SCRIPT_DIR}/../../lib/go.sh"
source "${SCRIPT_DIR}/../helpers/verification-lock.sh"

require_command go
ensure_runtime_dirs

# Keep annotation outputs stable from generation through compilation. The
# generator's own lock protects publication; this outer lock prevents a
# concurrent standard build/test command from replacing the overlay while Go
# is consuming it.
acquire_backend_verification_lock

OUTPUT="${RUNTIME_BIN_DIR}/groovehub-platform"

sync_backend_go_modules
BACKEND_VERIFICATION_LOCK_HELD=1 bash "${SCRIPT_DIR}/../generation/annotations.sh"

log_info "Building GroveHub backend"
(
  cd -- "${BACKEND_DIR}"
  go build -p=1 -overlay="${BACKEND_DIR}/.generated/overlay.json" -o "${OUTPUT}" ./cmd
)

log_info "Backend binary ready: ${OUTPUT}"

EDGE_OUTPUT="${RUNTIME_BIN_DIR}/grovehub-edge-gateway"
(
  cd -- "${EDGE_GATEWAY_DIR}"
  go build -p=1 -o "${EDGE_OUTPUT}" ./cmd
)
log_info "Edge Gateway binary ready: ${EDGE_OUTPUT}"
