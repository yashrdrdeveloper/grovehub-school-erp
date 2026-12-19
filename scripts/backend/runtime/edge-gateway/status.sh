#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1 && pwd)"
source "${SCRIPT_DIR}/../../../lib/paths.sh"
source "${SCRIPT_DIR}/../../../lib/common.sh"
source "${SCRIPT_DIR}/../../../lib/process.sh"
source "${SCRIPT_DIR}/../../../lib/env.sh"

load_edge_gateway_runtime_env

PID_FILE="${RUNTIME_PID_DIR}/edge-gateway.pid"
BINARY="${RUNTIME_BIN_DIR}/grovehub-edge-gateway"
if owned_pid_is_running "${PID_FILE}" "${BINARY}"; then
  log_info "Edge Gateway process: UP (PID $(cat "${PID_FILE}"))"
else
  log_warn "Edge Gateway process: DOWN"
fi
if curl --fail --silent --max-time 2 "http://${EDGE_HTTP_ADDR:-127.0.0.1:8000}/health" >/dev/null 2>&1; then
  log_info "Edge Gateway health: UP"
else
  log_warn "Edge Gateway health: DOWN"
fi
