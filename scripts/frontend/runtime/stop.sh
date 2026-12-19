#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
source "${SCRIPT_DIR}/../../lib/paths.sh"
source "${SCRIPT_DIR}/../../lib/common.sh"
source "${SCRIPT_DIR}/../../lib/process.sh"
source "${SCRIPT_DIR}/tunnel.sh"

stop_frontend_tunnel
rm -f -- "${RUNTIME_PID_DIR}/frontend-tunnel-vite.url"

if [[ -d "${REPO_ROOT}/frontend/projects/school" ]]; then
  stop_owned_process_any "${RUNTIME_PID_DIR}/frontend.pid" "GrooveHub frontend" "${REPO_ROOT}/frontend/projects/school/node_modules/vite/bin/vite.js"
else
  log_info "Frontend project is absent; leaving any unrelated frontend PID untouched"
fi
