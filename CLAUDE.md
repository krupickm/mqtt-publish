# mqtt-publish — `krupicka-mqttpublish-datasource`

A small, generic Grafana data source plugin (Go backend + TypeScript config
frontend) that publishes **one** MQTT message per explicit HTTP resource POST.
Write-only companion to Grafana's read-only MQTT data source. Full design:
`MQTT Publish Data Source — Spec.md`.

## Scope
Publish a payload to a topic on an explicit `POST .../resources/publish/{topic}`
(QoS/retain: instance defaults, overridable per message via `?qos=` / `?retain=`),
after authorizing the caller and matching the topic against an allow-list; log
every attempt. Derived from `grafana/mqtt-datasource` (Apache-2.0) with querying
and streaming stripped out and the publish path added.

**NOT** (deliberately out of scope — keep the MVP narrow):
- No subscribe / stream / query path. `QueryData` stays unimplemented; the plugin
  is not queryable and never appears in a panel's data source picker.
- No retries, no offline queue, no buffering across reconnects — a late command is
  worse than an error (fail fast with 502).
- No device-reply waiting, no payload value/interlock validation (downstream's job).
- No MQTT v5. v3.1.1 only.

## Conventions
Global prefs + the `dev-environment` toolkit skill apply **in spirit** (XP/simplicity,
Makefile as the single entrypoint, two-tier tests, committed git hooks). The
Python specifics (uv/ruff/pytest) do **not** — this is Go + TypeScript:
- **Backend:** Go, `go test -race`, `golangci-lint`, `mage` (versions follow upstream's
  latest release). **Frontend:** TypeScript, npm, `@grafana/create-plugin` structure,
  Playwright E2E.
- **Language:** English throughout — identifiers, user-facing strings, logs, error
  messages, config-UI labels, and docs. This is a public, outside-world module, so no
  Czech anywhere. (Existing Czech strings are tracked for cleanup; see the repo issues.)
- **Plugin id:** `krupicka-mqttpublish-datasource`. **License:** Apache-2.0 (as upstream,
  credited in `NOTICE`).
- Run everything through `make` — see `TESTING.md` for the test ecosystem.

## Testing ecosystem (runs on the notebook; see TESTING.md)
- **`make test`** — Go unit (`-race`) + frontend unit. No Docker/network. The gate.
- **`make test-integration`** — Go integration against a Mosquitto spun up by
  **testcontainers-go** (needs only Docker running). QoS, fail-fast, reconnect, ACL.
- **`make dev`** — local Grafana + Mosquitto via docker-compose (Grafana on :3000,
  plugin auto-provisioned). Your interactive loop and the E2E target.
- **`make e2e`** — Playwright against that stack.

## Status
Phases 1–5 done and merged (publish endpoint, fail-fast, audit log, integration tests,
local full-staging validation). Released as `v1.1.0` (per-message QoS/retain override; `v1.0.0` initial): pushing a `v*` tag runs
`.github/workflows/release.yml`, which builds an unsigned zip into a **draft** GitHub
release (publish it by hand). Remaining: provision `mqtt-write` in the IPC Grafana (PLAN.md Phase 5).
