#!/usr/bin/env bash
set -Eeuo pipefail

PROCESS_LIB_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1 && pwd)"
PROCESS_HELPER_DIR="${PROCESS_LIB_DIR}/process"

# shellcheck source=process/identity.sh
source "${PROCESS_HELPER_DIR}/identity.sh"
# shellcheck source=process/lifecycle.sh
source "${PROCESS_HELPER_DIR}/lifecycle.sh"
# shellcheck source=process/listeners.sh
source "${PROCESS_HELPER_DIR}/listeners.sh"
