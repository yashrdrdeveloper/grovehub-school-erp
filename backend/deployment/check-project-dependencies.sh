#!/usr/bin/env bash
set -euo pipefail

export GOWORK=off
module="$(go list -m)"
root="github.com/yashrdrdeveloper/grovehub-school-erp"
core="grovehub/libs/core"
platform="grovehub/libs/platform"

case "$module" in
  "$root/backend/projects/school"|"$root/backend/projects/internal-tool"|"$root/backend/projects/edge-gateway"|grovehub|"$core"|"$platform") ;;
  *) echo "Unexpected project/library module: $module" >&2; exit 1 ;;
esac

allowed() {
  local dep="$1"
  case "$dep" in
    ""|"$module") return 0 ;;
  esac
  # Project modules may consume Core and Platform libraries. School may also
  # consume the Platform module's published client contracts; its source-level
  # architecture check rejects all other Platform module packages.
  case "$module:$dep" in
    "$root/backend/projects/school:$core"|"$root/backend/projects/school:$platform"|"$root/backend/projects/school:grovehub"|\
    "$root/backend/projects/internal-tool:$core"|"$root/backend/projects/internal-tool:$platform"|"$root/backend/projects/internal-tool:grovehub"|\
    "$root/backend/projects/edge-gateway:$core"|\
    grovehub:"$core"|grovehub:"$platform"|"$platform:$core") return 0 ;;
  esac
  case "$dep" in
    grovehub|grovehub/*|"$root"|"$root/"*) return 1 ;;
  esac
  return 0
}

# Audit the entire module graph, including unused requirements, then the
# resolved production and test dependency graph. The latter requires the
# generated provider overlay or consumer SDKs to exist before invocation.
check() {
  local dep failed=0
  while IFS= read -r dep; do
    if ! allowed "$dep"; then
      echo "$module: forbidden dependency: $dep" >&2
      failed=1
    fi
  done <<< "$1"
  return "$failed"
}

# Validate the declared graph before package resolution can add requirements.
modules="$(go list -mod=mod -m -f '{{.Path}}' all)"
check "$modules"
flags=()
if [[ "$module" == grovehub ]]; then
  # Keep the generated source overlay stable through package resolution.
  lock_dir="$(pwd)/.backend-verification.lock"
  until mkdir "$lock_dir" 2>/dev/null; do
    sleep 0.1
  done
  cleanup_lock() { rmdir "$lock_dir" 2>/dev/null || true; }
  trap cleanup_lock EXIT
  trap 'exit 130' INT
  trap 'exit 143' TERM
  # A caller may invoke this immediately after a clean checkout.
  if [[ ! -s .generated/overlay.json ]]; then
    echo "Generated annotation overlay is missing; run scripts/backend/generation/annotations.sh first" >&2
    exit 1
  fi
fi
if [[ -s .generated/overlay.json ]]; then
  flags+=(-overlay="$(pwd)/.generated/overlay.json")
fi
deps="$(go list -mod=mod "${flags[@]}" -deps -test -f '{{if .Module}}{{.Module.Path}}{{end}}' ./... | sort -u)"
check "$deps"
check "$(go list -mod=mod -m -f '{{.Path}}' all)"
printf '%s: independent module and package graphs verified\n' "$module"
