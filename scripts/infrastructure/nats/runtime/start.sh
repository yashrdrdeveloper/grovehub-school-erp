#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(
  cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1
  pwd
)"

source "${SCRIPT_DIR}/../helpers/runtime.sh"
source "${SCRIPT_DIR}/../../../lib/paths.sh"
source "${SCRIPT_DIR}/../../../lib/nats_credentials.sh"

load_local_nats_password

ensure_nats_runtime

if nats_container_running; then
  if [[ "$(docker inspect --format '{{ index .Config.Labels "grovehub.nats.auth" }}' "${NATS_CONTAINER_NAME}")" == "v1" ]]; then
    log_info "Authenticated NATS JetStream is already running: ${NATS_CONTAINER_NAME}"
    exit 0
  fi
  log_info "Replacing unauthenticated local NATS container (retaining data volume)"
fi

if nats_container_exists; then
  docker rm --force "${NATS_CONTAINER_NAME}" >/dev/null
fi

log_info "Starting NATS JetStream"
docker run --detach \
  --name "${NATS_CONTAINER_NAME}" \
  --pull missing \
  --restart unless-stopped \
  --publish "127.0.0.1:${NATS_CLIENT_PORT}:4222" \
  --publish "127.0.0.1:${NATS_MONITOR_PORT}:8222" \
  --volume "${NATS_DATA_VOLUME}:/data" \
  --volume "${SCRIPT_DIR}/../config/nats.conf:/etc/nats/grovehub.conf:ro" \
  --label "grovehub.nats.auth=v1" \
  --env GROVEHUB_LOCAL_NATS_PASSWORD \
  "${NATS_IMAGE}" \
  --config /etc/nats/grovehub.conf >/dev/null

if ! wait_for_http "${NATS_HEALTH_URL}" "NATS JetStream" 30; then
  docker logs "${NATS_CONTAINER_NAME}" >&2 || true
  docker rm --force "${NATS_CONTAINER_NAME}" >/dev/null 2>&1 || true
  die "NATS JetStream failed to start"
fi

log_info "NATS client endpoint: nats://127.0.0.1:${NATS_CLIENT_PORT}"
log_info "NATS monitoring endpoint: http://127.0.0.1:${NATS_MONITOR_PORT}"
log_info "NATS persistent volume: ${NATS_DATA_VOLUME}"
