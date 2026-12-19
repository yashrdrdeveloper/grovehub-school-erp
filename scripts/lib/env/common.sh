#!/usr/bin/env bash

load_repository_env_file() {
  local env_file="${REPO_ROOT}/.env"
  if [[ -f "${env_file}" ]]; then
    set +u
    # shellcheck disable=SC1090
    source "${env_file}"
    set -u
  fi
}

export_defined_environment() {
  local name
  for name in "$@"; do
    if [[ -n "${!name+x}" ]]; then
      export "${name}"
    fi
  done
}
