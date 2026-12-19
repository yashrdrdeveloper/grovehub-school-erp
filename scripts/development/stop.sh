#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(
  cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1
  pwd
)"

source "${SCRIPT_DIR}/../lib/container.sh"

REPO_ROOT="$(cd -- "${SCRIPT_DIR}/../.." >/dev/null 2>&1 && pwd)"
cd -- "${REPO_ROOT}"

python3 - <<'PY'
from scripts.local.helpers.services import stop_projects

stop_projects()
PY

failures=0
for command in \
  "bash scripts/frontend/runtime/stop.sh" \
  "bash scripts/swagger/runtime/stop.sh" \
  "bash scripts/backend/runtime/edge-gateway/stop.sh" \
  "bash scripts/backend/runtime/platform/stop.sh" \
  "sh infra/environments/local/stop.sh"; do
  if ! bash -c "${command}"; then
    printf 'Failed to stop: %s\n' "${command}" >&2
    failures=$((failures + 1))
  fi
done

COLLECTOR_NAME="grovehub-otel-collector"
prepare_existing_docker_cli
if configure_docker_access && docker info >/dev/null 2>&1; then
  if container_exists "${COLLECTOR_NAME}"; then
    docker rm --force "${COLLECTOR_NAME}" >/dev/null
  fi
fi

if [[ "${failures}" -gt 0 ]]; then
  exit 1
fi
printf 'All managed application and local infrastructure services are stopped. Persistent database and NATS volumes were preserved.\n'
