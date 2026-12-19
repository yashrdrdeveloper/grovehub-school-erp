#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1 && pwd)"
source "${SCRIPT_DIR}/../../lib/paths.sh"
source "${SCRIPT_DIR}/../../lib/common.sh"
source "${SCRIPT_DIR}/../../lib/container.sh"
source "${SCRIPT_DIR}/../../config/services.sh"
source "${SCRIPT_DIR}/../helpers/startup.sh"
source "${SCRIPT_DIR}/../helpers/readiness.sh"

require_docker
require_command curl
prepare_swagger_startup
if [[ "${SWAGGER_ALREADY_READY}" == 1 ]]; then
  exit 0
fi

start_swagger_container
wait_for_swagger_ui
verify_swagger_specs
log_info "Swagger UI is ready: ${SWAGGER_BASE_URL}"
log_info "Swagger UI: ${SWAGGER_BASE_URL}"
