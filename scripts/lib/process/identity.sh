#!/usr/bin/env bash

pid_is_running() {
  local pid="$1"
  kill -0 "${pid}" >/dev/null 2>&1
}

process_command() {
  local pid="$1"
  ps -p "${pid}" -o command= 2>/dev/null || true
}

command_matches_any() {
  local command_line="$1"
  shift

  local fragment
  for fragment in "$@"; do
    if [[ "${command_line}" == *"${fragment}"* ]]; then
      return 0
    fi
  done

  return 1
}

owned_pid_is_running() {
  local pid_file="$1"
  local command_fragment="$2"

  [[ -f "${pid_file}" ]] || return 1

  local pid
  pid="$(cat "${pid_file}")"
  [[ "${pid}" =~ ^[0-9]+$ ]] || return 1
  pid_is_running "${pid}" || return 1

  local command_line
  command_line="$(process_command "${pid}")"
  [[ "${command_line}" == *"${command_fragment}"* ]]
}

owned_pid_is_running_any() {
  local pid_file="$1"
  shift

  [[ -f "${pid_file}" ]] || return 1

  local pid
  pid="$(cat "${pid_file}")"
  [[ "${pid}" =~ ^[0-9]+$ ]] || return 1
  pid_is_running "${pid}" || return 1

  command_matches_any "$(process_command "${pid}")" "$@"
}
