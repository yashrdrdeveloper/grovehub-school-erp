#!/usr/bin/env bash

ensure_goose() {
  ensure_go_tool goose Goose "${GOOSE_VERSION}" "${GOOSE_PACKAGE}"
}
