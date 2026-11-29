#!/usr/bin/env bash
set -Eeuo pipefail

# Local-only broker credentials. Never print the password or commit this file.
load_local_nats_password() {
  local directory="${REPO_ROOT}/.state/nats"
  local file="${directory}/password"
  if [[ ! -s "${file}" ]]; then
    command -v openssl >/dev/null 2>&1 || {
      printf 'openssl is required to initialize local NATS credentials\n' >&2
      return 1
    }
    (umask 077; mkdir -p -- "${directory}")
    local temporary
    temporary="$(mktemp "${directory}/password.XXXXXX")"
    (umask 077; printf 'p%s\n' "$(openssl rand -hex 32)" > "${temporary}")
    if ! ln -- "${temporary}" "${file}" 2>/dev/null; then
      [[ -s "${file}" ]] || { rm -f -- "${temporary}"; return 1; }
    fi
    rm -f -- "${temporary}"
  fi
  chmod 600 -- "${file}"
  IFS= read -r GROVEHUB_LOCAL_NATS_PASSWORD < "${file}"
  [[ "${GROVEHUB_LOCAL_NATS_PASSWORD}" =~ ^p[0-9a-f]{64}$ ]] || {
    printf 'Invalid local NATS credential file\n' >&2
    return 1
  }
  export GROVEHUB_LOCAL_NATS_PASSWORD
}
