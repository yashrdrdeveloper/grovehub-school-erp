#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1 && pwd)"
source "${SCRIPT_DIR}/../../../lib/paths.sh"
source "${SCRIPT_DIR}/../../../lib/common.sh"
source "${SCRIPT_DIR}/../../../lib/process.sh"
source "${SCRIPT_DIR}/../../../lib/env.sh"

require_command go
require_command curl
ensure_runtime_dirs
load_edge_gateway_runtime_env

PID_FILE="${RUNTIME_PID_DIR}/edge-gateway.pid"
LOG_FILE="${RUNTIME_LOG_DIR}/edge-gateway.log"
BINARY="${RUNTIME_BIN_DIR}/grovehub-edge-gateway"

if owned_pid_is_running "${PID_FILE}" "${BINARY}"; then
  log_info "Edge Gateway is already running (PID $(cat "${PID_FILE}"))"
  exit 0
fi

rm -f -- "${PID_FILE}"
(
  cd -- "${EDGE_GATEWAY_DIR}"
  go build -p=1 -o "${BINARY}" ./cmd
)

python3 "${REPO_ROOT}/scripts/lib/process/launch.py" "${LOG_FILE}" "${PID_FILE}" "${BINARY}"
if ! wait_for_http "http://${EDGE_HTTP_ADDR:-127.0.0.1:8000}/health" "Edge Gateway health" 30; then
  tail -n 50 "${LOG_FILE}" >&2 || true
  stop_owned_process "${PID_FILE}" "${BINARY}" "Edge Gateway" || true
  exit 1
fi
log_info "Edge Gateway started at http://${EDGE_HTTP_ADDR:-127.0.0.1:8000}"
