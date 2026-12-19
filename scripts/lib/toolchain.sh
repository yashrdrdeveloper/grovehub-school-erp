#!/usr/bin/env bash
set -Eeuo pipefail

TOOLCHAIN_LIB_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1 && pwd)"
source "${TOOLCHAIN_LIB_DIR}/../config/toolchain.sh"

AIR_BIN="${TOOLS_BIN_DIR}/air"
GOOSE_BIN="${TOOLS_BIN_DIR}/goose"

# shellcheck source=toolchain/go_tool.sh
source "${TOOLCHAIN_LIB_DIR}/toolchain/go_tool.sh"
# shellcheck source=toolchain/air.sh
source "${TOOLCHAIN_LIB_DIR}/toolchain/air.sh"
# shellcheck source=toolchain/goose.sh
source "${TOOLCHAIN_LIB_DIR}/toolchain/goose.sh"
