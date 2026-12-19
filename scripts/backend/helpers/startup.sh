#!/usr/bin/env bash

BACKEND_STARTUP_HELPERS="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/startup" >/dev/null 2>&1 && pwd)"
source "${BACKEND_STARTUP_HELPERS}/managed.sh"
source "${BACKEND_STARTUP_HELPERS}/availability.sh"
source "${BACKEND_STARTUP_HELPERS}/launch.sh"
source "${BACKEND_STARTUP_HELPERS}/readiness.sh"
