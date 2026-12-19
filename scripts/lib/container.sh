#!/usr/bin/env bash
set -Eeuo pipefail

CONTAINER_LIB_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1 && pwd)"
CONTAINER_PLATFORM_DIR="${CONTAINER_LIB_DIR}/container"
DOCKER_BINARY=""

# shellcheck source=common.sh
source "${CONTAINER_LIB_DIR}/common.sh"
# shellcheck source=container/platforms/macos.sh
source "${CONTAINER_PLATFORM_DIR}/platforms/macos.sh"
# shellcheck source=container/platforms/cli-path.sh
source "${CONTAINER_PLATFORM_DIR}/platforms/cli-path.sh"
# shellcheck source=container/platforms/windows.sh
source "${CONTAINER_PLATFORM_DIR}/platforms/windows.sh"
# shellcheck source=container/platforms/linux.sh
source "${CONTAINER_PLATFORM_DIR}/platforms/linux.sh"
# shellcheck source=container/runtime.sh
source "${CONTAINER_PLATFORM_DIR}/runtime.sh"
# shellcheck source=container/compose.sh
source "${CONTAINER_PLATFORM_DIR}/compose.sh"
