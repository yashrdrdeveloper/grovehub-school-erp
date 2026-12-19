#!/usr/bin/env bash

MIGRATION_SERVICES=(registry foundation infrastructure identity integration audit)
MIGRATION_HELPERS_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1 && pwd)"

source "${MIGRATION_HELPERS_DIR}/schema.sh"
source "${MIGRATION_HELPERS_DIR}/commands.sh"
