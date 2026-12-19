#!/usr/bin/env bash

clean_annotation_outputs() {
  log_info "Cleaning stale generated annotation outputs"
  local owner generated
  for owner in "${BACKEND_DIR}"/services/* "${BACKEND_DIR}"/launcher "${BACKEND_DIR}"/cmd "${CORE_DIR}"; do
    [[ -d "${owner}" ]] || continue
    generated="${owner}/.generated"
    [[ ! -L "${generated}" ]] || die "Refusing to clean symlinked generated directory: ${generated}"
    [[ ! -d "${generated}" ]] || rm -rf -- "${generated}"
  done
  rm -f -- "${BACKEND_DIR}/.generated/overlay.json"
}
