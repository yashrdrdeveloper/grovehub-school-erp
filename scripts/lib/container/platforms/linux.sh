#!/usr/bin/env bash

run_linux_privileged() {
  if [[ "$(id -u)" == "0" ]]; then
    "$@"
    return
  fi
  require_command sudo
  sudo "$@"
}

ensure_linux_curl() {
  if command -v curl >/dev/null 2>&1; then
    return 0
  fi

  log_info "curl is not installed; installing it"
  if command -v apt-get >/dev/null 2>&1; then
    run_linux_privileged apt-get update
    run_linux_privileged apt-get install -y curl ca-certificates
  elif command -v dnf >/dev/null 2>&1; then
    run_linux_privileged dnf install -y curl ca-certificates
  elif command -v yum >/dev/null 2>&1; then
    run_linux_privileged yum install -y curl ca-certificates
  elif command -v pacman >/dev/null 2>&1; then
    run_linux_privileged pacman -Sy --noconfirm curl ca-certificates
  else
    die "Unable to install curl automatically on this Linux distribution"
  fi
}

ensure_linux_container_runtime() {
  if ! command -v docker >/dev/null 2>&1; then
    ensure_linux_curl
    log_info "Docker Engine is not installed; installing it"
    local installer
    installer="$(mktemp)"
    curl -fsSL https://get.docker.com -o "${installer}"
    run_linux_privileged sh "${installer}"
    rm -f -- "${installer}"
  fi

  if docker info >/dev/null 2>&1; then
    return 0
  fi

  log_info "Starting Docker Engine"
  if command -v systemctl >/dev/null 2>&1; then
    run_linux_privileged systemctl start docker
  elif command -v service >/dev/null 2>&1; then
    run_linux_privileged service docker start
  fi
}
