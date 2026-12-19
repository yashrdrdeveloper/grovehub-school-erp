#!/bin/sh

infra_local_wait_for_exporters() {
	attempt=0
	while [ "$attempt" -lt 20 ]; do
		if curl -fsS --get --data-urlencode 'query=up{job=~"postgresql|nats"}' \
			"http://127.0.0.1:$PROMETHEUS_HOST_PORT/api/v1/query" | \
			python3 "$LOCAL_INFRA_ROOT/environments/local/helpers/validate_exporter_targets.py"; then
			return 0
		fi
		attempt=$((attempt + 1))
		sleep 3
	done
	printf 'Prometheus did not report both PostgreSQL and NATS exporters as healthy.\n' >&2
	return 1
}
