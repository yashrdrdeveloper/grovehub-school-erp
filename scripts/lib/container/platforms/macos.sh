#!/usr/bin/env bash

refresh_homebrew_path() {
  if [[ -x /opt/homebrew/bin/brew ]]; then
    eval "$(/opt/homebrew/bin/brew shellenv)"
  elif [[ -x /usr/local/bin/brew ]]; then
    eval "$(/usr/local/bin/brew shellenv)"
  fi
}

ensure_homebrew() {
  refresh_homebrew_path
  if command -v brew >/dev/null 2>&1; then
    return 0
  fi

  require_command curl
  log_info "Homebrew is not installed; installing it for the GroveHub development toolchain"
  NONINTERACTIVE=1 /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
  refresh_homebrew_path
  require_command brew
}

ensure_macos_container_runtime() {
  ensure_homebrew

  local formula
  for formula in colima docker docker-compose; do
    if ! brew list --formula "${formula}" >/dev/null 2>&1; then
      log_info "Installing ${formula}"
      brew install "${formula}"
    fi
  done

  if ! colima status >/dev/null 2>&1; then
    log_info "Starting Colima"
    colima start \
      --cpu "${COLIMA_CPU:-2}" \
      --memory "${COLIMA_MEMORY_GB:-4}" \
      --disk "${COLIMA_DISK_GB:-20}"
  fi
}
