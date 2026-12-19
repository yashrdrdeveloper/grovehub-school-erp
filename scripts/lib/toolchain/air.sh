#!/usr/bin/env bash

ensure_air() {
  ensure_go_tool air Air "${AIR_VERSION}" "${AIR_PACKAGE}"
}
