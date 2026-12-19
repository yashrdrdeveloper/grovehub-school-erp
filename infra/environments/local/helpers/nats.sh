#!/bin/sh

infra_local_check_nats_authentication() {
	python3 "$LOCAL_INFRA_ROOT/environments/local/helpers/validate_nats_auth.py" \
		"$NATS_ENV_FILE" "$NATS_CLIENT_HOST_PORT"
}
