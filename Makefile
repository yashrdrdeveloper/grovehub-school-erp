SHELL := /usr/bin/env bash

.DEFAULT_GOAL := help

SWAGGER_PORT ?= 8081
FORMAT_SCOPE ?= all
LINT_SCOPE ?= foundation-repository
DB_SERVICE ?= all
SANITY_SCOPE ?= ./tests/sanity/...
FRONTEND_TUNNEL ?= 1
export SWAGGER_PORT FRONTEND_TUNNEL

.PHONY: help
help:
	@bash ./scripts/help.sh

.PHONY: local-setup local-setup-env project-onboard
local-setup:
	@python3 -m scripts.local.setup

local-setup-env:
	@python3 -m scripts.local.setup_env

project-onboard:
	@python3 -m scripts.local.onboard_projects

.PHONY: backend-setup backend-build backend-test backend-start backend-stop backend-status backend-dev backend-format backend-lint
backend-setup:
	@bash ./scripts/backend/setup/tools.sh

backend-build:
	@bash ./scripts/backend/build/platform.sh

backend-test:
	@bash ./scripts/backend/testing/run.sh ./...

backend-start:
	@bash ./scripts/backend/runtime/platform/start.sh
	@bash ./scripts/backend/runtime/edge-gateway/start.sh

backend-stop:
	@bash ./scripts/backend/runtime/edge-gateway/stop.sh
	@bash ./scripts/backend/runtime/platform/stop.sh

backend-status:
	@bash ./scripts/backend/runtime/platform/status.sh
	@bash ./scripts/backend/runtime/edge-gateway/status.sh

backend-dev:
	@bash ./scripts/backend/runtime/platform/dev.sh

backend-format:
	@bash ./scripts/backend/format/go.sh "$(FORMAT_SCOPE)"

backend-lint:
	@bash ./scripts/backend/format/go.sh "$(LINT_SCOPE)" --check
	@bash ./scripts/backend/rules/platform/check.sh
	@bash ./scripts/backend/rules/identity/check.sh
	@bash ./backend/deployment/check-platform-entity-repositories.sh
	@python3 ./scripts/backend/rules/projects/school.py
	@python3 ./scripts/backend/rules/projects/internal_tool.py

.PHONY: edge-gateway-build edge-gateway-test edge-gateway-start edge-gateway-stop edge-gateway-status
edge-gateway-build:
	@mkdir -p .runtime/bin
	@cd backend/projects/edge-gateway && GOWORK=off go build -o ../../../.runtime/bin/grovehub-edge-gateway ./cmd

edge-gateway-test:
	@cd backend/projects/edge-gateway && GOWORK=off go test ./...

edge-gateway-start:
	@bash ./scripts/backend/runtime/edge-gateway/start.sh

edge-gateway-stop:
	@bash ./scripts/backend/runtime/edge-gateway/stop.sh

edge-gateway-status:
	@bash ./scripts/backend/runtime/edge-gateway/status.sh

.PHONY: db-schema-status db-schema-init db-schema-reset
db-schema-status:
	@bash ./scripts/database/migrations/migrate.sh status "$(DB_SERVICE)"

db-schema-init:
	@bash ./scripts/database/migrations/migrate.sh init "$(DB_SERVICE)"

db-schema-reset:
	@bash ./scripts/database/migrations/migrate.sh reset "$(DB_SERVICE)"

# package=foundation or packages='["foundation","identity"]'; omitted = all.
.PHONY: unit-test unit-coverage test-inventory
unit-test:
	@UNIT_PACKAGE='$(package)' UNIT_PACKAGES='$(packages)' bash ./scripts/testing/coverage/unit.sh --report-only

unit-coverage:
	@UNIT_PACKAGE='$(package)' UNIT_PACKAGES='$(packages)' bash ./scripts/testing/coverage/unit.sh --strict

test-inventory:
	@UNIT_PACKAGE='$(package)' UNIT_PACKAGES='$(packages)' bash ./scripts/testing/coverage/unit.sh --inventory

.PHONY: nats-start nats-stop nats-status
nats-start:
	@bash ./scripts/infrastructure/nats/runtime/start.sh

nats-stop:
	@bash ./scripts/infrastructure/nats/runtime/stop.sh

nats-status:
	@bash ./scripts/infrastructure/nats/runtime/status.sh

.PHONY: sanity
sanity:
	@bash ./scripts/testing/sanity/run.sh "$(SANITY_SCOPE)"

.PHONY: swagger-start swagger-stop swagger-status
swagger-start:
	@bash ./scripts/swagger/runtime/start.sh

swagger-stop:
	@bash ./scripts/swagger/runtime/stop.sh

swagger-status:
	@bash ./scripts/swagger/runtime/status.sh

.PHONY: dev-start dev-start-with-logs dev-stop dev-status
dev-start:
	@bash ./scripts/development/start.sh

dev-start-with-logs:
	@bash ./scripts/development/start-with-logs.sh

dev-stop:
	@bash ./scripts/development/stop.sh

dev-status:
	@bash ./scripts/development/status.sh

.PHONY: frontend-setup frontend-start frontend-stop frontend-status frontend-build frontend-test frontend-dev
frontend-setup:
	@bash ./scripts/frontend/commands/setup.sh

frontend-start:
	@bash ./scripts/frontend/runtime/start.sh

frontend-stop:
	@bash ./scripts/frontend/runtime/stop.sh

frontend-status:
	@bash ./scripts/frontend/runtime/status.sh

frontend-build:
	@bash ./scripts/frontend/commands/build.sh

frontend-test:
	@cd frontend/projects/school && pnpm test

frontend-dev:
	@cd frontend/projects/school && pnpm dev

# Creates a first local account or adds a tenant membership for an existing account.
.PHONY: identity-bootstrap-admin
identity-bootstrap-admin:
	@bash ./scripts/identity/admin/bootstrap.sh "$(EMAIL)" "$(FIRST_NAME)" "$(LAST_NAME)" "$(TENANT_ID)" $(if $(PERSON_GID),"$(PERSON_GID)")

# Creates an initial Identity account where needed and attaches the same account to other local tenants.
.PHONY: identity-bootstrap
identity-bootstrap:
	@bash ./scripts/identity/admin/bootstrap-empty-tenants.sh

# Explicit project entrypoints. Each command uses its own environment.
.PHONY: school-backend-build school-backend-test school-backend-start internal-backend-build internal-backend-test internal-backend-start internal-db-migrate internal-frontend-build internal-frontend-test internal-frontend-dev
school-backend-build:
	@$(MAKE) -C backend/projects/school build
school-backend-test:
	@$(MAKE) -C backend/projects/school test
school-backend-start:
	@$(MAKE) -C backend/projects/school start
internal-backend-build:
	@$(MAKE) -C backend/projects/internal-tool build
internal-backend-test:
	@$(MAKE) -C backend/projects/internal-tool test
internal-backend-start:
	@$(MAKE) -C backend/projects/internal-tool start
internal-db-migrate:
	@$(MAKE) -C backend/projects/internal-tool migrate
internal-frontend-build:
	@cd frontend && pnpm --filter @groovehub/internal-tool build
internal-frontend-test:
	@cd frontend && pnpm --filter @groovehub/internal-tool test
internal-frontend-dev:
	@cd frontend && pnpm --filter @groovehub/internal-tool dev

.PHONY: platform-lib-test platform-lib-coverage
platform-lib-test:
	@cd backend/libs/platform && GOWORK=off go test ./...

platform-lib-coverage:
	@bash ./backend/libs/platform/tools/coverage/check.sh
