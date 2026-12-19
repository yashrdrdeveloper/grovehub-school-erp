#!/bin/sh

infra_local_require_env_files() {
	for file in "$POSTGRES_ENV_FILE" "$NATS_ENV_FILE" "$OBSERVABILITY_ENV_FILE"; do
		if [ ! -f "$file" ]; then
			printf 'Missing %s; copy the matching .env.example and set local-only credentials.\n' "$file" >&2
			return 1
		fi
	done
}

infra_local_compose() {
	docker compose --project-name "$LOCAL_COMPOSE_PROJECT" "$@"
}

infra_local_compose_up() {
	infra_local_compose --env-file "$2" -f "$1" up -d
}

infra_local_compose_down() {
	infra_local_compose -f "$1" down
}

infra_local_ensure_network() {
	if ! docker network inspect "$LOCAL_NETWORK_NAME" >/dev/null 2>&1; then
		docker network create "$LOCAL_NETWORK_NAME" >/dev/null
	fi
}
