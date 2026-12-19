#!/usr/bin/env bash

assert_backend_port_is_available() {
  rm -f -- "${PID_FILE}"
  local health_path
  for health_path in "${BACKEND_HEALTH_ENDPOINTS[@]}"; do
    if curl --fail --silent --max-time 1 "${BACKEND_BASE_URL}${health_path}" >/dev/null 2>&1; then
      log_error "Backend endpoint is reachable but no managed GroveHub process could be verified: ${BACKEND_BASE_URL}${health_path}"
      if command -v lsof >/dev/null 2>&1; then
        log_error "Port ${BACKEND_PORT} listeners (inspect before stopping anything):"
        lsof -nP -iTCP:"${BACKEND_PORT}" -sTCP:LISTEN >&2 || true
      fi
      die "Port ${BACKEND_PORT} is occupied. Inspect the listener, stop only the confirmed old process, and rerun make dev-start."
    fi
  done
}
