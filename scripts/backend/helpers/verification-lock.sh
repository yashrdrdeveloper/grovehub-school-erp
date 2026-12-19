#!/usr/bin/env bash

acquire_backend_verification_lock() {
  VERIFICATION_LOCK_DIR="${BACKEND_DIR}/.backend-verification.lock"
  until mkdir "${VERIFICATION_LOCK_DIR}" 2>/dev/null; do
    sleep 0.1
  done
  trap release_backend_verification_lock EXIT
  trap 'exit 130' INT
  trap 'exit 143' TERM
}

# Build and test hold this lock while the generated overlay is in use.
release_backend_verification_lock() {
  [[ -n "${VERIFICATION_LOCK_DIR:-}" ]] || return 0
  rmdir "${VERIFICATION_LOCK_DIR}" 2>/dev/null || true
}
