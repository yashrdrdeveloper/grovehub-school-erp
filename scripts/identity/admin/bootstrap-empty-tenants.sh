#!/usr/bin/env bash
set -Eeuo pipefail
set +x

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
source "${SCRIPT_DIR}/../../lib/paths.sh"
source "${SCRIPT_DIR}/../../lib/env.sh"

if [[ ! -t 0 ]]; then
  printf 'Identity bootstrap requires an interactive terminal; refusing piped invocation\n' >&2
  exit 1
fi

load_backend_runtime_env
if [[ -z "${REGISTRY_DATABASE_URL:-}" || -z "${IDENTITY_DATABASE_URL:-}" ]]; then
  printf 'REGISTRY_DATABASE_URL and IDENTITY_DATABASE_URL must be configured in the repository .env\n' >&2
  exit 1
fi

bash "${SCRIPT_DIR}/../../backend/generation/annotations.sh"

registry_tenants="$(cd -- "${BACKEND_DIR}" && DATABASE_URL="${REGISTRY_DATABASE_URL}" go run -overlay="${BACKEND_DIR}/.generated/overlay.json" ./cmd registry-list-tenants)"
if [[ -z "${registry_tenants}" ]]; then
  printf 'Registry has no tenant records yet. Create the required tenant records under the registered projects, then rerun make identity-bootstrap.\n'
  exit 0
fi

eligible_count=0
ready_count=0
email=""
while IFS= read -r tenant_row <&3; do
  IFS=$'\t' read -r tenant_id project_id external_reference status <<< "${tenant_row}"
  [[ -n "${tenant_id}" ]] || continue
  check_output="$(cd -- "${BACKEND_DIR}" && DATABASE_URL="${IDENTITY_DATABASE_URL}" go run -overlay="${BACKEND_DIR}/.generated/overlay.json" ./cmd identity-bootstrap-admin --check-only --tenant-id "${tenant_id}")"
  if [[ "${check_output}" != "eligible" ]]; then
    printf '[skip] tenant=%s project=%s reference=%s status=%s (Identity already has accounts or provisioning state)\n' \
      "${tenant_id}" "${project_id}" "${external_reference}" "${status}"
    continue
  fi

  eligible_count=$((eligible_count + 1))
  printf '\nTenant %s | project %s | reference %s | Registry status %s\n' \
    "${tenant_id}" "${project_id}" "${external_reference}" "${status}"
  if [[ -z "${email}" ]]; then
    read -r -p 'Identity email for local project access: ' email || { printf 'Could not read Identity email from the terminal.\n' >&2; exit 1; }
  fi
  access_output="$(cd -- "${BACKEND_DIR}" && DATABASE_URL="${IDENTITY_DATABASE_URL}" go run -overlay="${BACKEND_DIR}/.generated/overlay.json" ./cmd identity-bootstrap-admin --check-only --tenant-id "${tenant_id}" --email "${email}")"
  access_state="$(printf '%s\n' "${access_output}" | tail -n 1)"
  case "${access_state}" in
    already-access)
      printf '[ready] This Identity account already has access to tenant %s.\n' "${tenant_id}"
      ready_count=$((ready_count + 1))
      ;;
    attach-existing)
      bash "${SCRIPT_DIR}/bootstrap.sh" "${email}" "" "" "${tenant_id}"
      ready_count=$((ready_count + 1))
      ;;
    new-account)
      read -r -p 'First name: ' first_name || { printf 'Could not read first name from the terminal.\n' >&2; exit 1; }
      read -r -p 'Last name: ' last_name || { printf 'Could not read last name from the terminal.\n' >&2; exit 1; }
      bash "${SCRIPT_DIR}/bootstrap.sh" "${email}" "${first_name}" "${last_name}" "${tenant_id}"
      ready_count=$((ready_count + 1))
      ;;
    *)
      printf 'Identity access check failed for tenant %s: %s\n' "${tenant_id}" "${access_state}" >&2
      exit 1
      ;;
  esac
done 3<<< "${registry_tenants}"

if (( eligible_count == 0 )); then
  printf 'No Registry tenants need local Identity access setup.\n'
else
  printf '\nIdentity access is ready for %s of %s eligible tenant(s).\n' "${ready_count}" "${eligible_count}"
fi
