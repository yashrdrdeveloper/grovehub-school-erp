#!/usr/bin/env bash

wait_for_backend_readiness() {
  local backend_pid health_path
  backend_pid="$(cat "${PID_FILE}")"
  for health_path in "${BACKEND_HEALTH_ENDPOINTS[@]}"; do
    if ! wait_for_http "${BACKEND_BASE_URL}${health_path}" "Backend health" 30; then
      log_error "Backend failed readiness check: ${health_path}"
      tail -n 50 "${LOG_FILE}" >&2 || true
      if pid_is_running "${backend_pid}"; then
        kill -TERM "${backend_pid}" >/dev/null 2>&1 || true
      fi
      rm -f -- "${PID_FILE}"
      die "Backend failed readiness check"
    fi
  done
}
