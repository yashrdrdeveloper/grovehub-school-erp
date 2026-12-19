#!/usr/bin/env bash
set -Eeuo pipefail

ENV_LIB_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1 && pwd)"

# shellcheck source=env/common.sh
source "${ENV_LIB_DIR}/env/common.sh"
# shellcheck source=env/backend.sh
source "${ENV_LIB_DIR}/env/backend.sh"
# shellcheck source=env/edge_gateway.sh
source "${ENV_LIB_DIR}/env/edge_gateway.sh"
