#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1 && pwd)"
source "${SCRIPT_DIR}/../../lib/paths.sh"
source "${SCRIPT_DIR}/../../lib/common.sh"
source "${SCRIPT_DIR}/../helpers/verification-lock.sh"
source "${SCRIPT_DIR}/../helpers/annotations/environment.sh"
source "${SCRIPT_DIR}/../helpers/annotations/cleanup.sh"
source "${SCRIPT_DIR}/../helpers/annotations/generate.sh"

require_command go
BACKEND_DIR="${1:-${BACKEND_DIR}}"
CORE_DIR="${2:-${CORE_DIR}}"
BACKEND_DIR="$(cd -- "${BACKEND_DIR}" && pwd)"
CORE_DIR="$(cd -- "${CORE_DIR}" && pwd)"

if [[ "${BACKEND_VERIFICATION_LOCK_HELD:-0}" != 1 ]]; then
  acquire_backend_verification_lock
fi

# Keep standalone generation and every build/test reader on one overlay snapshot.
LOCK_DIR="${BACKEND_DIR}/.annotation-generation.lock"
until mkdir "${LOCK_DIR}" 2>/dev/null; do
  sleep 0.1
done

cleanup_annotation_generation() {
  rmdir "${LOCK_DIR}" 2>/dev/null || true
  if [[ "${BACKEND_VERIFICATION_LOCK_HELD:-0}" != 1 ]]; then
    release_backend_verification_lock
  fi
}
trap cleanup_annotation_generation EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

prepare_annotation_module_dependencies
clean_annotation_outputs
generate_annotated_sources
log_info "Annotation source overlay ready: ${BACKEND_DIR}/.generated/overlay.json"
