#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1 && pwd)"
source "${SCRIPT_DIR}/../../../lib/paths.sh"
source "${SCRIPT_DIR}/../../../lib/common.sh"
source "${SCRIPT_DIR}/../../../lib/process.sh"
source "${SCRIPT_DIR}/../../../lib/toolchain.sh"

stop_owned_process_any "${RUNTIME_PID_DIR}/edge-gateway.pid" "Edge Gateway" "${RUNTIME_BIN_DIR}/grovehub-edge-gateway"
