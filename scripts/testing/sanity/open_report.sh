#!/usr/bin/env bash

open_report() {
  local file="$1"

  case "$(uname -s)" in
    Darwin)
      open "${file}" >/dev/null 2>&1 || log_warn "Unable to open sanity report automatically"
      ;;
    Linux)
      if command -v xdg-open >/dev/null 2>&1; then
        xdg-open "${file}" >/dev/null 2>&1 || log_warn "Unable to open sanity report automatically"
      elif command -v wslview >/dev/null 2>&1; then
        wslview "${file}" >/dev/null 2>&1 || log_warn "Unable to open sanity report automatically"
      else
        log_warn "No supported browser opener found; open ${file} manually"
      fi
      ;;
    MINGW*|MSYS*|CYGWIN*)
      if command -v cmd.exe >/dev/null 2>&1; then
        cmd.exe /C start "" "$(cygpath -w "${file}")" >/dev/null 2>&1 || log_warn "Unable to open sanity report automatically"
      else
        log_warn "No supported browser opener found; open ${file} manually"
      fi
      ;;
    *)
      log_warn "Unsupported host for automatic browser open; open ${file} manually"
      ;;
  esac
}
