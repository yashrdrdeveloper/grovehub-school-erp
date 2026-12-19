#!/bin/sh
set -eu

LOCAL_INFRA_ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
. "$LOCAL_INFRA_ROOT/environments/local/constants/local.sh"
. "$LOCAL_INFRA_ROOT/environments/local/helpers/stack.sh"

infra_local_compose_down "$OBSERVABILITY_COMPOSE_FILE"
infra_local_compose_down "$NATS_COMPOSE_FILE"
infra_local_compose_down "$POSTGRES_COMPOSE_FILE"

