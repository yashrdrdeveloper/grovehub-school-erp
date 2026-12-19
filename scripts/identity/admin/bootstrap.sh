#!/usr/bin/env bash
set -Eeuo pipefail
set +x

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
source "${SCRIPT_DIR}/../../lib/paths.sh"
source "${SCRIPT_DIR}/../../lib/env.sh"

if [[ "$#" -ne 4 ]]; then
  printf 'Usage: bash scripts/identity/admin/bootstrap.sh EMAIL FIRST_NAME LAST_NAME TENANT_ID [PERSON_GID]\n' >&2
  exit 2
fi

load_backend_runtime_env
if [[ -z "${IDENTITY_DATABASE_URL:-}" ]]; then
  printf 'IDENTITY_DATABASE_URL must be configured in the repository .env\n' >&2
  exit 1
fi
if [[ ! -t 0 ]]; then
  printf 'Bootstrap requires an interactive terminal; refusing piped invocation\n' >&2
  exit 1
fi

if [[ -z "$2" && -z "$3" ]]; then
  printf 'Adding project access for existing Identity account. Existing password will be preserved.\n'
  bash "${SCRIPT_DIR}/../../backend/generation/annotations.sh"
  (
    cd -- "${BACKEND_DIR}"
    export DATABASE_URL="${IDENTITY_DATABASE_URL}"
    go run -overlay="${BACKEND_DIR}/.generated/overlay.json" ./cmd identity-bootstrap-admin --attach-existing --email "$1" --tenant-id "$4"
  )
  exit $?
fi
if [[ -z "$2" || -z "$3" ]]; then
  printf 'Provide both first and last name for a new Identity account.\n' >&2
  exit 2
fi

printf 'Creating the first Identity account for this tenant. Email: %s | Tenant: %s\n' "$1" "$4"
printf 'New password (12-256 characters, hidden): '
IFS= read -r -s PASSWORD
printf '\n'
printf 'Confirm password (hidden): '
IFS= read -r -s CONFIRM_PASSWORD
printf '\n'
if [[ "${PASSWORD}" != "${CONFIRM_PASSWORD}" ]]; then
  printf 'Passwords do not match\n' >&2
  exit 1
fi

bash "${SCRIPT_DIR}/../../backend/generation/annotations.sh"

args=(--confirm-bootstrap --password-stdin --email "$1" --first-name "$2" --last-name "$3" --tenant-id "$4")
(
  cd -- "${BACKEND_DIR}"
  export DATABASE_URL="${IDENTITY_DATABASE_URL}"
  printf '%s\n' "${PASSWORD}" | go run -overlay="${BACKEND_DIR}/.generated/overlay.json" ./cmd identity-bootstrap-admin "${args[@]}"
)
unset PASSWORD CONFIRM_PASSWORD
