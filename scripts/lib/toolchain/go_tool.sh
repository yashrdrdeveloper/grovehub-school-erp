#!/usr/bin/env bash

ensure_go_tool() {
  local tool_name="$1"
  local display_name="$2"
  local version="$3"
  local package="$4"
  local binary="${TOOLS_BIN_DIR}/${tool_name}"
  local version_file="${STATE_DIR}/${tool_name}.version"
  local installed_version=""

  require_command go
  ensure_tool_dirs
  if [[ -f "${version_file}" ]]; then
    installed_version="$(cat "${version_file}")"
  fi
  if [[ -x "${binary}" && "${installed_version}" == "${version}" ]]; then
    return 0
  fi

  log_info "Installing ${display_name} ${version} into ${TOOLS_BIN_DIR}"
  GOBIN="${TOOLS_BIN_DIR}" go install "${package}@${version}"
  printf '%s\n' "${version}" >"${version_file}"
}
