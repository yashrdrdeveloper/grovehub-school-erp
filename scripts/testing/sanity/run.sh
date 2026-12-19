#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1 && pwd)"
source "${SCRIPT_DIR}/../../lib/paths.sh"
source "${SCRIPT_DIR}/../../lib/common.sh"
source "${SCRIPT_DIR}/open_report.sh"

SANITY_SCOPE="${1:-./tests/sanity/...}"
REPORT_DIR="${RUNTIME_DIR}/reports/sanity"
REPORT_FILE="${REPORT_DIR}/index.html"
RAW_REPORT_FILE="${REPORT_DIR}/output.log"

mkdir -p -- "${REPORT_DIR}"
: >"${RAW_REPORT_FILE}"
require_command go

log_info "Ensuring NATS JetStream is available for sanity tests"
bash "${SCRIPT_DIR}/../../infrastructure/nats/runtime/start.sh"
bash "${SCRIPT_DIR}/../../backend/generation/annotations.sh"

log_info "Running backend sanity tests: ${SANITY_SCOPE}"
set +e
(
  cd "${BACKEND_DIR}"
  go test -vet=off -overlay="${BACKEND_DIR}/.generated/overlay.json" -count=1 -v "${SANITY_SCOPE}"
) 2>&1 | tee "${RAW_REPORT_FILE}"
test_status=${PIPESTATUS[0]}
set -e

if [[ "${test_status}" -eq 0 ]]; then
  result_label=PASS
  result_class=pass
else
  result_label=FAIL
  result_class=fail
fi

python3 "${SCRIPT_DIR}/render_report.py" \
  "${SCRIPT_DIR}/report.html" \
  "${RAW_REPORT_FILE}" \
  "${REPORT_FILE}" \
  "${result_label}" \
  "${result_class}" \
  "$(grep -c '^ok[[:space:]]' "${RAW_REPORT_FILE}" || true)" \
  "$(grep -c '^FAIL[[:space:]]' "${RAW_REPORT_FILE}" || true)" \
  "${SANITY_SCOPE}" \
  "$(date '+%Y-%m-%d %H:%M:%S %Z')"

log_info "Sanity report generated: ${REPORT_FILE}"
open_report "${REPORT_FILE}"
exit "${test_status}"
