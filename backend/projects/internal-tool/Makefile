ROOT_DIR := ../../..
CORE_DIR := ../../libs/core
OVERLAY := .generated/overlay.json
OUTPUT := ../../../.runtime/bin/internal-tool-backend

.PHONY: generate build test start

generate:
	@bash $(ROOT_DIR)/scripts/backend/generation/annotations.sh . $(CORE_DIR)

build: generate
	@mkdir -p ../../../.runtime/bin
	@GOWORK=off go build -p=1 -overlay=$(OVERLAY) -o $(OUTPUT) ./cmd

test: generate
	@GOWORK=off go test -p=1 -vet=off -overlay=$(OVERLAY) ./...

start: build
	@set -a; if [ -f ../../../.env ]; then . ../../../.env; fi; set +a; GOWORK=off $(OUTPUT)
