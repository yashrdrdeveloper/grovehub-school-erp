#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1 && pwd)"
source "${SCRIPT_DIR}/../../../lib/paths.sh"
source "${SCRIPT_DIR}/../../../lib/common.sh"
source "${SCRIPT_DIR}/../../../lib/process.sh"
source "${SCRIPT_DIR}/../../../lib/toolchain.sh"
source "${SCRIPT_DIR}/../../../lib/env.sh"
source "${SCRIPT_DIR}/../../../config/services.sh"
source "${SCRIPT_DIR}/../../helpers/startup.sh"

ensure_runtime_dirs
require_command curl
load_backend_runtime_env

export MAIL_INFRASTRUCTURE_DKIM_STATE_DIR="${MAIL_INFRASTRUCTURE_DKIM_STATE_DIR:-${STATE_DIR}/infrastructure/dkim}"

PID_FILE="${RUNTIME_PID_DIR}/backend.pid"
LOG_FILE="${RUNTIME_LOG_DIR}/backend.log"
BINARY="${RUNTIME_BIN_DIR}/groovehub-platform"
HOT_RELOAD="${BACKEND_HOT_RELOAD:-0}"

if backend_process_is_already_managed; then
  exit 0
fi
if recover_managed_hot_reload_backend; then
  exit 0
fi

assert_backend_port_is_available
launch_backend_process
wait_for_backend_readiness
report_backend_started
