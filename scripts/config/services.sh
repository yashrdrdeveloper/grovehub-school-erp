#!/usr/bin/env bash
set -Eeuo pipefail

# Platform health is checked directly on its private upstream listener.
BACKEND_HOST="127.0.0.1"
BACKEND_PORT="8001"
BACKEND_BASE_URL="http://${BACKEND_HOST}:${BACKEND_PORT}"
BACKEND_HEALTH_ENDPOINTS=(
  "/health"
)

# Add one "Display Name|path-under-backend/projects/platform/services" entry for each OpenAPI spec.
# Swagger UI is intentionally pinned; upgrade this version deliberately.
SWAGGER_IMAGE="swaggerapi/swagger-ui:v5.33.3"
SWAGGER_CONTAINER_NAME="groovehub-swagger"
SWAGGER_CONFIG_VERSION="8"
SWAGGER_PORT="${SWAGGER_PORT:-8081}"
SWAGGER_BASE_URL="http://127.0.0.1:${SWAGGER_PORT}"
