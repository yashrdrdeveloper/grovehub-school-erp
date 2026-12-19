#!/bin/sh

infra_local_wait_for_http() {
	url=$1
	label=$2
	max_attempts=${3:-10}
	delay_seconds=${4:-1}
	attempt=0

	while ! curl -fsS --max-time 2 "$url" >/dev/null 2>&1; do
		attempt=$((attempt + 1))
		if [ "$attempt" -ge "$max_attempts" ]; then
			printf '%s did not become ready.\n' "$label" >&2
			return 1
		fi
		sleep "$delay_seconds"
	done
}
