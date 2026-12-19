#!/bin/sh
set -eu

LOCAL_INFRA_ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
. "$LOCAL_INFRA_ROOT/environments/local/constants/local.sh"
. "$LOCAL_INFRA_ROOT/environments/local/helpers/stack.sh"

infra_local_require_env_files

infra_local_ensure_network

infra_local_compose_up "$POSTGRES_COMPOSE_FILE" "$POSTGRES_ENV_FILE"
infra_local_compose_up "$NATS_COMPOSE_FILE" "$NATS_ENV_FILE"
infra_local_compose_up "$OBSERVABILITY_COMPOSE_FILE" "$OBSERVABILITY_ENV_FILE"

printf 'Local infrastructure started. PostgreSQL=127.0.0.1:%s NATS=127.0.0.1:%s Prometheus=http://127.0.0.1:%s Grafana=http://127.0.0.1:%s\n' \
	"$POSTGRES_HOST_PORT" "$NATS_CLIENT_HOST_PORT" "$PROMETHEUS_HOST_PORT" "$GRAFANA_HOST_PORT"

