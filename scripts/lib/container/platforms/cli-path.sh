#!/usr/bin/env bash

prepare_existing_docker_cli() {
  case "$(uname -s)" in
    Darwin)
      refresh_homebrew_path
      ;;
    MINGW*|MSYS*|CYGWIN*)
      local docker_desktop_bin="/c/Program Files/Docker/Docker/resources/bin"
      if [[ -d "${docker_desktop_bin}" ]]; then
        export PATH="${PATH}:${docker_desktop_bin}"
      fi
      ;;
  esac
}
