#!/bin/sh

infra_local_check_postgresql_application_role() {
	actual_role=$(infra_local_compose --env-file "$POSTGRES_ENV_FILE" \
		-f "$POSTGRES_COMPOSE_FILE" exec -T postgres sh -c \
		'PGPASSWORD="$APP_DB_PASSWORD" psql -h 127.0.0.1 -U "$APP_DB_USER" -d "$APP_DB_NAME" -tAc "SELECT current_user"')
	expected_role=$(sed -n 's/^APP_DB_USER=//p' "$POSTGRES_ENV_FILE")
	if [ "$actual_role" != "$expected_role" ]; then
		printf 'Unexpected local PostgreSQL application role: %s\n' "$actual_role" >&2
		return 1
	fi
}
