#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1 && pwd)"

source "${SCRIPT_DIR}/../../lib/paths.sh"
source "${SCRIPT_DIR}/../../lib/common.sh"
source "${SCRIPT_DIR}/../../lib/env.sh"
source "${SCRIPT_DIR}/../../lib/toolchain.sh"
# shellcheck source=helpers/migrations.sh
source "${SCRIPT_DIR}/helpers/entrypoint.sh"

run_migration_command "${1:-init}" "${2:-all}"
