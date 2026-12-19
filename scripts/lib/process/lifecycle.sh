#!/usr/bin/env bash

stop_owned_process() {
  local pid_file="$1"
  local command_fragment="$2"
  local label="$3"

  stop_owned_process_any "${pid_file}" "${label}" "${command_fragment}"
}

stop_owned_process_any() {
  local pid_file="$1"
  local label="$2"
  shift 2

  if [[ ! -f "${pid_file}" ]]; then
    log_info "${label} is already stopped"
    return 0
  fi

  local pid
  pid="$(cat "${pid_file}")"

  if [[ ! "${pid}" =~ ^[0-9]+$ ]] || ! pid_is_running "${pid}"; then
    rm -f -- "${pid_file}"
    log_info "${label} is already stopped"
    return 0
  fi

  local command_line
  command_line="$(process_command "${pid}")"
  if ! command_matches_any "${command_line}" "$@"; then
    die "Refusing to stop PID ${pid}; it is not the managed ${label} process"
  fi

  log_info "Stopping ${label} (PID ${pid})"
  kill -TERM "${pid}"

  local attempt
  for ((attempt = 1; attempt <= 10; attempt++)); do
    if ! pid_is_running "${pid}"; then
      rm -f -- "${pid_file}"
      log_info "${label} stopped"
      return 0
    fi
    sleep 1
  done

  log_warn "${label} did not stop after 10 seconds; forcing termination"
  kill -KILL "${pid}"
  rm -f -- "${pid_file}"
}
