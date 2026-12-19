#!/usr/bin/env bash

validate_migration_command() {
  case "$1" in
    init|reset|status) ;;
    *) die "Unsupported database schema command: $1. Expected init, reset, or status." ;;
  esac
}

validate_migration_service() {
  case "$1" in
    all|registry|foundation|infrastructure|identity|integration|audit) ;;
    *) die "Unsupported database service: $1. Expected all, registry, foundation, infrastructure, identity, integration, or audit." ;;
  esac
}

schema_state_table() {
  case "$1" in
    registry) printf '%s\n' registry_schema_state ;;
    foundation) printf '%s\n' foundation_schema_state ;;
    identity) printf '%s\n' identity_schema_state ;;
    integration) printf '%s\n' integration_schema_state ;;
    infrastructure) printf '%s\n' infrastructure_schema_state ;;
    audit) printf '%s\n' audit_schema_state ;;
  esac
}

run_service_schema() {
  local service="$1"
  local action="$2"
  local schema_dir="${BACKEND_DIR}/services/${service}/migrations"
  case "${service}" in
    registry|foundation|infrastructure|integration|identity|audit)
      schema_dir="${BACKEND_DIR}/services/${service}/internal/resources/migrations"
      ;;
  esac

  local state_table
  state_table="$(schema_state_table "${service}")"
  if [[ ! -d "${schema_dir}" ]]; then
    log_info "Skipping ${service} database schema command (${action}): no migrations directory"
    return 0
  fi

  local -a migration_files=()
  shopt -s nullglob
  migration_files=("${schema_dir}"/*.sql)
  shopt -u nullglob
  if (( ${#migration_files[@]} == 0 )); then
    log_info "Skipping ${service} database schema command (${action}): no SQL migrations"
    return 0
  fi

  local dsn="${DATABASE_URL:-}"
  if [[ "${LOCAL_DB_MIGRATIONS_USE_ADMIN_URL:-0}" == 1 ]]; then
    dsn="${LOCAL_DB_MIGRATION_ADMIN_URL:-}"
    [[ -n "${dsn}" ]] || die "LOCAL_DB_MIGRATION_ADMIN_URL is required for local admin migrations."
  elif [[ "${service}" == audit ]]; then
    dsn="${AUDIT_DATABASE_URL:-${dsn}}"
  fi
  log_info "Running ${service} database schema command: ${action}"
  GOOSE_DRIVER=postgres \
  GOOSE_DBSTRING="${dsn}" \
  GOOSE_MIGRATION_DIR="${schema_dir}" \
  GOOSE_TABLE="${state_table}" \
    "${GOOSE_BIN}" -env=none "${action}"
}

init_service() {
  run_service_schema "$1" up
}

reset_service() {
  run_service_schema "$1" reset
  init_service "$1"
}

status_service() {
  run_service_schema "$1" status
}
