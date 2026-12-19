#!/bin/sh
set -eu

LOCAL_INFRA_ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
. "$LOCAL_INFRA_ROOT/environments/local/constants/local.sh"
. "$LOCAL_INFRA_ROOT/environments/local/helpers/stack.sh"

infra_local_require_env_files
infra_local_compose --env-file "$POSTGRES_ENV_FILE" -f "$POSTGRES_COMPOSE_FILE" \
	exec -T postgres sh -s < "$LOCAL_INFRA_ROOT/tests/helpers/postgres-backup-restore.sh"
