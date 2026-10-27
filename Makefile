# Project Makefile — the canonical entrypoint. Run `make <target>`.
# Grafana data source plugin: Go backend + TypeScript frontend. See TESTING.md.
#
# WSL note: if you drive this from a Windows Git Bash shell, prefix with
#   wsl bash -c "cd /mnt/d/devel/mqtt-publish && make <target>"
# so Go/npm/Docker run inside WSL. Native WSL or e-INFRA Linux: run directly.

SHELL := /bin/bash

PLUGIN_ID := krupicka-mqttpublish-datasource
COMPOSE   := docker compose

# golangci-lint / mage may live in GOBIN; fall back to `go run` where sensible.
GOLANGCI ?= $(shell command -v golangci-lint 2>/dev/null || echo golangci-lint)

.PHONY: help hooks test test-go test-front test-integration lint build dev dev-down e2e clean

help:
	@echo "make hooks             - enable .githooks (pre-commit lint, pre-push make test)"
	@echo "make test              - fast gate: Go unit (-race) + frontend unit, no Docker"
	@echo "make test-integration  - Go integration vs a throwaway Mosquitto (needs Docker)"
	@echo "make lint              - golangci-lint + frontend lint"
	@echo "make build             - build backend (mage) + frontend (npm) into ./dist"
	@echo "make dev               - local Grafana (:3000) + Mosquitto, plugin provisioned"
	@echo "make dev-down          - tear the dev stack down"
	@echo "make e2e               - Playwright against the dev stack"
	@echo "make clean             - remove build output"

hooks:
	git config core.hooksPath .githooks
	@echo "git hooks enabled (.githooks)"

# --- Tier 0: the fast gate (no Docker, no network) ---------------------------
test: test-go test-front

test-go:
	@if [ -f go.mod ]; then go test -race ./pkg/...; \
	else echo "test-go: no go.mod yet (Phase 1 pending) — skipping"; fi

test-front:
	@if [ -f package.json ]; then npm run test:ci; \
	else echo "test-front: no package.json yet (Phase 1 pending) — skipping"; fi

# --- Tier 1: integration (testcontainers-go spins its own Mosquitto) ---------
# Guarded by the `integration` build tag so Tier 0 never pays for Docker.
test-integration:
	@if [ -f go.mod ]; then go test -race -tags=integration ./pkg/...; \
	else echo "test-integration: no go.mod yet (Phase 1 pending) — skipping"; fi

lint:
	@if [ -f go.mod ]; then $(GOLANGCI) run ./...; fi
	@if [ -f package.json ]; then npm run lint; fi

build:
	@if [ -f Magefile.go ]; then mage -v build:linux; \
	else echo "build: no Magefile.go yet (Phase 1 pending)"; fi
	@if [ -f package.json ]; then npm run build; fi

# --- Tier 2: the local Grafana stack (your dev loop + E2E target) ------------
dev:
	$(COMPOSE) up --build

dev-down:
	$(COMPOSE) down -v

e2e:
	@if [ -f package.json ]; then npm run e2e; \
	else echo "e2e: no package.json yet (Phase 1 pending)"; fi

clean:
	rm -rf dist coverage test-results playwright-report
