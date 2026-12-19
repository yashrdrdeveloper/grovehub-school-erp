#!/usr/bin/env bash

launch_backend_process() {
  if [[ "${HOT_RELOAD}" == 1 ]]; then
    bash "${REPO_ROOT}/scripts/backend/setup/tools.sh"
    log_info "Starting GroveHub backend with Air hot reload"
    python3 "${REPO_ROOT}/scripts/lib/process/launch.py" "${LOG_FILE}" "${PID_FILE}" \
      "${AIR_BIN}" -c backend/projects/platform/.air.toml
    return
  fi

  bash "${REPO_ROOT}/scripts/backend/build/platform.sh"
  log_info "Starting GroveHub backend"
  python3 "${REPO_ROOT}/scripts/lib/process/launch.py" "${LOG_FILE}" "${PID_FILE}" "${BINARY}"
}

report_backend_started() {
  local backend_pid
  backend_pid="$(cat "${PID_FILE}")"
  if [[ "${HOT_RELOAD}" == 1 ]]; then
    log_info "Backend started with Air hot reload (PID ${backend_pid})"
  else
    log_info "Backend started (PID ${backend_pid})"
  fi
  log_info "Backend URL: ${BACKEND_BASE_URL}"
  log_info "Backend log: ${LOG_FILE}"
}
