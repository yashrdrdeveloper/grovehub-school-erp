#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(
  cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1
  pwd
)"

source "${SCRIPT_DIR}/../../../lib/paths.sh"
source "${SCRIPT_DIR}/../../../lib/common.sh"
source "${SCRIPT_DIR}/../../../lib/process.sh"
source "${SCRIPT_DIR}/../../../lib/toolchain.sh"
source "${SCRIPT_DIR}/../../../config/services.sh"

PID_FILE="${RUNTIME_PID_DIR}/backend.pid"
BINARY="${RUNTIME_BIN_DIR}/groovehub-platform"

stop_owned_process_any \
  "${PID_FILE}" \
  "GroveHub backend" \
  "${BINARY}" \
  "${AIR_BIN}"

# Air can leave its built child behind if the supervisor exits unexpectedly.
# Recover only this checkout's exact generated binary when it owns the backend
# listener; never signal an arbitrary process occupying the port.
DEV_BINARY="${RUNTIME_BIN_DIR}/groovehub-dev"
for listener_pid in $(listening_tcp_pids "${BACKEND_PORT}"); do
  [[ "${listener_pid}" =~ ^[0-9]+$ ]] || continue
  command_line="$(process_command "${listener_pid}")"
  if [[ "${command_line}" != "${DEV_BINARY}" && "${command_line}" != "${DEV_BINARY} "* ]]; then
    continue
  fi
  log_info "Stopping orphaned Air backend child (PID ${listener_pid})"
  kill -TERM "${listener_pid}" 2>/dev/null || true
  for attempt in {1..10}; do
    pid_is_running "${listener_pid}" || break
    sleep 1
  done
  if pid_is_running "${listener_pid}" && [[ "$(process_command "${listener_pid}")" == "${DEV_BINARY}"* ]]; then
    kill -KILL "${listener_pid}" 2>/dev/null || true
  fi
done
