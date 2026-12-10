#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(
  cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1
  pwd
)"

source "${SCRIPT_DIR}/../lib/paths.sh"
source "${SCRIPT_DIR}/../lib/common.sh"
source "${SCRIPT_DIR}/../lib/go.sh"

require_command go
ensure_runtime_dirs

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

OUTPUT="${RUNTIME_BIN_DIR}/groovehub-platform"

sync_backend_go_modules
BACKEND_VERIFICATION_LOCK_HELD=1 bash "${SCRIPT_DIR}/generate-annotations.sh"

log_info "Building GroveHub backend"
(
  cd -- "${BACKEND_DIR}"
  go build -p=1 -overlay="${BACKEND_DIR}/.generated/overlay.json" -o "${OUTPUT}" ./cmd
)

log_info "Backend binary ready: ${OUTPUT}"
