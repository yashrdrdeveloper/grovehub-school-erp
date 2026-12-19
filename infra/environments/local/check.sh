#!/bin/sh
set -eu

LOCAL_INFRA_ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
. "$LOCAL_INFRA_ROOT/environments/local/constants/local.sh"
. "$LOCAL_INFRA_ROOT/environments/local/helpers/stack.sh"
. "$LOCAL_INFRA_ROOT/environments/local/helpers/health.sh"
. "$LOCAL_INFRA_ROOT/environments/local/helpers/nats.sh"
. "$LOCAL_INFRA_ROOT/environments/local/helpers/postgresql.sh"
. "$LOCAL_INFRA_ROOT/environments/local/helpers/metrics.sh"

infra_local_require_env_files
infra_local_wait_for_http "http://127.0.0.1:$NATS_MONITOR_HOST_PORT/healthz" 'NATS monitoring endpoint'
infra_local_wait_for_http "http://127.0.0.1:$PROMETHEUS_HOST_PORT/-/ready" Prometheus
infra_local_wait_for_http "http://127.0.0.1:$GRAFANA_HOST_PORT/api/health" Grafana
infra_local_check_nats_authentication
infra_local_check_postgresql_application_role
infra_local_wait_for_exporters

printf 'Local PostgreSQL, NATS, exporters, Prometheus, and Grafana checks passed.\n'
