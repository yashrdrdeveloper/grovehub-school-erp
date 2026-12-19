#!/usr/bin/env bash

ensure_windows_container_runtime() {
  prepare_existing_docker_cli

  if ! command -v docker >/dev/null 2>&1; then
    if command -v winget.exe >/dev/null 2>&1; then
      log_info "Docker Desktop is not installed; installing it with winget"
      winget.exe install --id Docker.DockerDesktop -e \
        --accept-package-agreements --accept-source-agreements
    elif command -v choco.exe >/dev/null 2>&1; then
      log_info "Docker Desktop is not installed; installing it with Chocolatey"
      choco.exe install docker-desktop -y
    else
      die "Docker Desktop is required on Windows and neither winget nor Chocolatey is available"
    fi
    prepare_existing_docker_cli
  fi

  require_command docker
  if docker info >/dev/null 2>&1; then
    return 0
  fi

  require_command powershell.exe
  log_info "Starting Docker Desktop"
  powershell.exe -NoProfile -Command \
    "Start-Process 'C:\Program Files\Docker\Docker\Docker Desktop.exe'" >/dev/null 2>&1 || true
}
