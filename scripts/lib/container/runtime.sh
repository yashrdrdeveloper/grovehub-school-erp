#!/usr/bin/env bash

configure_docker_access() {
  DOCKER_BINARY="$(type -P docker || true)"
  [[ -n "${DOCKER_BINARY}" ]] || return 1

  if "${DOCKER_BINARY}" info >/dev/null 2>&1; then
    return 0
  fi

  if [[ "$(uname -s)" == "Linux" ]] && command -v sudo >/dev/null 2>&1 \
    && sudo "${DOCKER_BINARY}" info >/dev/null 2>&1; then
    docker() {
      sudo "${DOCKER_BINARY}" "$@"
    }
    return 0
  fi

  return 1
}

wait_for_docker() {
  local attempt
  for ((attempt = 1; attempt <= 120; attempt++)); do
    if configure_docker_access && docker info >/dev/null 2>&1; then
      return 0
    fi
    sleep 1
  done
  return 1
}

require_docker() {
  prepare_existing_docker_cli

  case "$(uname -s)" in
    Darwin)
      ensure_macos_container_runtime
      ;;
    MINGW*|MSYS*|CYGWIN*)
      ensure_windows_container_runtime
      ;;
    Linux)
      ensure_linux_container_runtime
      ;;
    *)
      die "Unsupported development operating system: $(uname -s)"
      ;;
  esac

  if ! wait_for_docker; then
    die "Container runtime could not be started"
  fi
}
