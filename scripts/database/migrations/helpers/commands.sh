#!/usr/bin/env bash

run_all_service_schemas() {
  local action="$1"
  local service
  for service in "${MIGRATION_SERVICES[@]}"; do
    "${action}_service" "${service}"
  done
}

run_all_schema_resets() {
  local service
  for service in integration identity infrastructure foundation; do
    run_service_schema "${service}" reset
  done
  for service in foundation identity integration; do
    init_service "${service}"
  done
}

run_migration_command() {
  local command_name="$1"
  local service_name="$2"
  validate_migration_command "${command_name}"
  validate_migration_service "${service_name}"

  load_backend_runtime_env
  if [[ "${command_name}" == reset && ( "${service_name}" == all || "${service_name}" == audit || "${service_name}" == registry ) ]]; then
    die "Audit history and registry state cannot be reset. Use an explicit development-only business service reset or a fresh disposable database."
  fi
  if [[ "${service_name}" == audit ]]; then
    [[ -n "${AUDIT_DATABASE_URL:-${DATABASE_URL:-}}" || "${LOCAL_DB_MIGRATIONS_USE_ADMIN_URL:-0}" == 1 ]] || die "AUDIT_DATABASE_URL or DATABASE_URL is required."
  else
    [[ -n "${DATABASE_URL:-}" ]] || die "DATABASE_URL is required."
  fi

  ensure_goose
  if [[ "${service_name}" != all ]]; then
    "${command_name}_service" "${service_name}"
    return 0
  fi

  case "${command_name}" in
    init) run_all_service_schemas init ;;
    reset) run_all_schema_resets ;;
    status) run_all_service_schemas status ;;
  esac
}
