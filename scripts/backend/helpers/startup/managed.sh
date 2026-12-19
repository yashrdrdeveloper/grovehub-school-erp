#!/usr/bin/env bash

backend_process_is_already_managed() {
  if owned_pid_is_running "${PID_FILE}" "${AIR_BIN}"; then
    log_info "Backend is already running with Air hot reload (PID $(cat "${PID_FILE}"))"
    return 0
  fi

  if ! owned_pid_is_running "${PID_FILE}" "${BINARY}"; then
    return 1
  fi
  if [[ "${HOT_RELOAD}" == 1 ]]; then
    log_info "Switching GroveHub backend from one-time binary to Air hot reload"
    stop_owned_process "${PID_FILE}" "${BINARY}" "GroveHub backend"
    return 1
  fi

  log_info "Backend is already running (PID $(cat "${PID_FILE}"))"
  return 0
}

recover_managed_hot_reload_backend() {
  [[ "${HOT_RELOAD}" == 1 ]] || return 1

  local listener_pid supervisor_pid listener_pids
  listener_pids="$(listening_tcp_pids "${BACKEND_PORT}")"
  [[ -n "${listener_pids}" ]] || return 1

  for listener_pid in ${listener_pids}; do
    supervisor_pid="$(repo_air_supervisor_for_listener "${listener_pid}" "${AIR_BIN}" "${REPO_ROOT}" || true)"
    if [[ -n "${supervisor_pid}" ]]; then
      printf '%s\n' "${supervisor_pid}" >"${PID_FILE}"
      log_info "Recovered this repository's existing Air backend (PID ${supervisor_pid}); skipping duplicate startup"
      return 0
    fi
  done
  return 1
}
