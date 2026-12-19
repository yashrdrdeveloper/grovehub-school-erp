#!/usr/bin/env bash

prepare_annotation_module_dependencies() {
  log_info "Preparing pinned Go modules for generated source and unit tests"
  (
    cd -- "${BACKEND_DIR}"
    go mod download
  )
  (
    cd -- "${CORE_DIR}"
    go mod download
    go mod download go.uber.org/mock github.com/DATA-DOG/go-sqlmock
  )
}
