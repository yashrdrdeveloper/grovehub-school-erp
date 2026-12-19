#!/usr/bin/env bash

SWAGGER_ALREADY_READY=0

prepare_swagger_startup() {
  log_info "Swagger configuration: ${SWAGGER_BASE_URL} -> container port 8080 (Docker localhost publish)"
  build_swagger_catalog
  if container_is_running "${SWAGGER_CONTAINER_NAME}"; then
    local existing_version
    existing_version="$(docker inspect --format '{{ index .Config.Labels "groovehub.swagger.config-version" }}' "${SWAGGER_CONTAINER_NAME}" 2>/dev/null || true)"
    if [[ "${existing_version}" == "${SWAGGER_CONFIG_VERSION}" ]] && curl --noproxy '*' --fail --silent --max-time 3 "${SWAGGER_BASE_URL}/index.html" >/dev/null 2>&1; then
      log_info "Swagger UI is already running: ${SWAGGER_BASE_URL}"
      SWAGGER_ALREADY_READY=1
      return 0
    fi
    if [[ "${existing_version}" != "${SWAGGER_CONFIG_VERSION}" ]]; then
      log_info "Replacing Swagger UI with the current local API specs and same-origin API proxy"
      docker rm --force "${SWAGGER_CONTAINER_NAME}" >/dev/null
    else
      log_warn "Swagger container is running but the host HTTP endpoint is unreachable"
      docker port "${SWAGGER_CONTAINER_NAME}" >&2 || true
      die "Existing Swagger container failed readiness; inspect it before replacing it (docker logs ${SWAGGER_CONTAINER_NAME})"
    fi
  fi

  if container_exists "${SWAGGER_CONTAINER_NAME}"; then
    docker rm "${SWAGGER_CONTAINER_NAME}" >/dev/null
  fi
  assert_swagger_port_available
}

assert_swagger_port_available() {
  if command -v lsof >/dev/null 2>&1 && lsof -nP -t -iTCP:"${SWAGGER_PORT}" -sTCP:LISTEN 2>/dev/null | grep -q .; then
    log_error "Another process is listening on Swagger port ${SWAGGER_PORT}:"
    lsof -nP -iTCP:"${SWAGGER_PORT}" -sTCP:LISTEN >&2 || true
    die "Swagger port ${SWAGGER_PORT} is occupied; choose an unused port or stop the confirmed process"
  fi
  if curl --noproxy '*' --silent --max-time 2 "${SWAGGER_BASE_URL}/index.html" >/dev/null 2>&1; then
    die "Swagger port ${SWAGGER_PORT} already responds to HTTP; refusing to replace it"
  fi
}

build_swagger_catalog() {
  local output_dir="${RUNTIME_DIR}/swagger/generated"
  require_command ruby
  ruby "${REPO_ROOT}/scripts/swagger/helpers/build_catalog.rb" \
    "${REPO_ROOT}" \
    "${REPO_ROOT}/scripts/swagger/config/catalog.yaml" \
    "${output_dir}"
}

start_swagger_container() {
  log_info "Starting Swagger UI (${SWAGGER_IMAGE})"
  docker run --detach \
    --name "${SWAGGER_CONTAINER_NAME}" \
    --label "groovehub.swagger.config-version=${SWAGGER_CONFIG_VERSION}" \
    --add-host host.docker.internal:host-gateway \
    --publish "127.0.0.1:${SWAGGER_PORT}:8080" \
    --env "PORT=8080" \
    --env "DEEP_LINKING=true" \
    --env "WITH_CREDENTIALS=true" \
    --volume "${BACKEND_DIR}/services:/usr/share/nginx/html/specs/platform:ro" \
    --volume "${REPO_ROOT}/backend/projects/school/services:/usr/share/nginx/html/specs/school:ro" \
    --volume "${REPO_ROOT}/backend/projects/internal-tool/services:/usr/share/nginx/html/specs/internal-tool:ro" \
    --volume "${RUNTIME_DIR}/swagger/generated:/usr/share/nginx/html/generated:ro" \
    --volume "${REPO_ROOT}/scripts/swagger/config/index.html:/usr/share/nginx/html/index.html:ro" \
    --volume "${REPO_ROOT}/scripts/swagger/config/groovehub-swagger.js:/usr/share/nginx/html/groovehub-swagger.js:ro" \
    --volume "${REPO_ROOT}/scripts/swagger/config/groovehub-swagger.css:/usr/share/nginx/html/groovehub-swagger.css:ro" \
    --volume "${REPO_ROOT}/scripts/swagger/config/local-nginx.conf:/etc/nginx/templates/default.conf.template:ro" \
    "${SWAGGER_IMAGE}" >/dev/null
}
