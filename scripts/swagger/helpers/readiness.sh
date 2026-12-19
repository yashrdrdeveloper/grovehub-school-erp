#!/usr/bin/env bash

wait_for_swagger_ui() {
  local attempt
  for ((attempt = 1; attempt <= 60; attempt++)); do
    if curl --noproxy '*' --fail --silent --max-time 2 "${SWAGGER_BASE_URL}/index.html" >/dev/null 2>&1; then
      return 0
    fi
    if ! container_is_running "${SWAGGER_CONTAINER_NAME}"; then
      log_error "Swagger container exited during startup"
      break
    fi
    sleep 1
  done
  diagnose_swagger_startup_failure
}

diagnose_swagger_startup_failure() {
  log_error "Swagger UI cannot be reached on the host at ${SWAGGER_BASE_URL}/index.html"
  log_error "Docker context: $(docker context show)"
  log_error "Docker published ports:"
  docker port "${SWAGGER_CONTAINER_NAME}" >&2 || true
  log_error "Docker container state:"
  docker inspect --format 'status={{.State.Status}} exit={{.State.ExitCode}} network={{.HostConfig.NetworkMode}} ports={{json .NetworkSettings.Ports}}' \
    "${SWAGGER_CONTAINER_NAME}" >&2 || true
  log_error "HTTP diagnostic (direct connection without proxy):"
  curl --noproxy '*' --verbose --location --max-time 5 "${SWAGGER_BASE_URL}/index.html" -o /dev/null >&2 || true
  log_error "Nginx listen directive:"
  docker exec "${SWAGGER_CONTAINER_NAME}" sh -c 'grep -n "listen " /etc/nginx/conf.d/default.conf' >&2 || true
  log_error "HTTP diagnostic from inside container:"
  docker exec "${SWAGGER_CONTAINER_NAME}" sh -c 'wget -S -O /dev/null http://127.0.0.1:8080/index.html 2>&1' >&2 || true
  log_error "Container log tail:"
  docker logs --tail 35 "${SWAGGER_CONTAINER_NAME}" >&2 || true
  die "Swagger readiness failed. Container retained as ${SWAGGER_CONTAINER_NAME} for diagnosis; use make swagger-stop after inspecting."
}

verify_swagger_specs() {
  local spec_url
  if ! curl --noproxy '*' --fail --silent --max-time 5 "${SWAGGER_BASE_URL}/generated/catalog.json" >/dev/null; then
    die "Swagger UI is reachable, but its generated project catalog is not"
  fi
  while IFS= read -r spec_url; do
    if ! curl --noproxy '*' --fail --silent --max-time 5 "${SWAGGER_BASE_URL}${spec_url}" >/dev/null; then
      log_error "Swagger UI is reachable, but a generated access-tier OpenAPI document is not: ${spec_url}"
      die "Swagger OpenAPI specification readiness failed; container retained for diagnosis."
    fi
  done < <(ruby -rjson -e 'JSON.parse(File.read(ARGV.fetch(0))).each { |service| service.fetch("documents").each { |document| puts document.fetch("url") } }' "${RUNTIME_DIR}/swagger/generated/catalog.json")
}
