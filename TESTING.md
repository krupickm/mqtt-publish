# Testing ecosystem

Everything runs on a laptop (WSL2 + Docker Desktop, or any Linux + Docker) through
`make`. Three tiers, cheapest first. The rule: **nothing but Docker is required
beyond the toolchain, and Tier 0 needs not even that.**

| Tier | Command | Needs | What it covers | Speed |
| --- | --- | --- | --- | --- |
| 0 | `make test` | Go + Node only | unit logic, no broker | seconds |
| 1 | `make test-integration` | Docker | real publish semantics vs a throwaway broker | ~tens of seconds |
| 2 | `make dev` / `make e2e` | Docker | the whole thing through a real Grafana | minutes |

CI runs tiers 0 and 1 on every push (`go test -race`, lint, frontend tests, build);
tier 2 (Playwright) runs as upstream wires it.

## Tier 0 — `make test` (the gate)

Pure Go + frontend unit tests. **No Docker, no network, no broker.** This is the
pre-push hook and the fast inner loop. From the spec's unit list:

- topic path parsing & per-level percent-encoding, and the 400 rejection rules
  (wildcards, leading `$`, empty levels, leading/trailing slash, >1024 bytes);
- topic-filter matching with `+` and `#`;
- the role × allowed-users authorization matrix;
- receipt JSON and every error-code JSON shape.

No broker is involved because all of this is pure logic over the request and the
instance settings — keep it that way so the gate stays instant.

## Tier 1 — `make test-integration` (real broker, throwaway)

Go integration tests behind the `integration` build tag, so Tier 0 never pays for
them. Each test starts its **own** Mosquitto with
[`testcontainers-go`](https://golang.testcontainers.org/) and tears it down after —
no manual `docker compose up`, no shared state, parallel-safe. The only requirement
is that the Docker daemon is reachable (Docker Desktop running under WSL2 is fine).

Covers the publish semantics that only a real broker proves (spec §Tests):

- publish at QoS 0 and QoS 1, subscriber receives the exact payload;
- **broker paused** → `504 broker_timeout` within `publishTimeoutMs`;
- **broker down** → `502 broker_unavailable` immediately (no buffering);
- **after a reconnect, a subscriber receives nothing** that was requested while the
  broker was down — the fail-fast / no-offline-queue guarantee, its own test;
- **ACL denial** surfaces as an error: a test variant starts Mosquitto with auth +
  an `aclfile` that lets the plugin's broker user publish only to `+/+/+/set`, and a
  publish outside that is refused by the broker.

> The ACL fixture (password file + `aclfile`) lives next to the integration test and
> is mounted into that test's container — **not** the open dev broker in
> `provisioning/mosquitto/`, which stays anonymous for convenience.

## Tier 2 — `make dev` + `make e2e` (the local Grafana)

`docker compose up` (via `make dev`) brings up **Grafana on http://localhost:3000**
(anonymous admin) with Mosquitto beside it and the built plugin auto-provisioned as
the `mqtt-write` data source. This is both your interactive dev environment and the
E2E target.

> **Creating a data source by hand?** Point it at the broker by its compose service
> name: URI `tcp://mosquitto:1883`, no username/password, TLS off. The plugin's
> backend runs *inside* the Grafana container, so `localhost:1883` there is Grafana
> itself (nothing on 1883) and *Save & test* reports **MQTT Disconnected**. The host
> port mapping (`1883:1883`) only exposes Mosquitto to your desktop, not to Grafana.
> The provisioned `mqtt-write` data source already uses the right URI.

Typical loop:

```shell
# terminal 1: watch-rebuild the plugin (once package.json/Magefile exist)
npm run dev          # frontend watch   (+ mage/backend watch as upstream wires it)
# terminal 2: the stack
make dev             # Grafana + Mosquitto; plugin picked up from ./dist
```

Then, in another shell, drive it like a real caller:

```shell
# subscribe so you can watch messages land
docker compose exec mosquitto mosquitto_sub -t '#' -v

# publish through Grafana's resource API (anonymous admin in dev)
curl -X POST --data-binary '80' \
  http://localhost:3000/api/datasources/uid/mqtt-write/resources/publish/reactor1/jacket/setpoint/set
```

`make e2e` runs Playwright (`@grafana/plugin-e2e`, as upstream) against this stack:
the settings page saves; *Save & test* reports **MQTT Connected** / **Disconnected**;
a POST through Grafana's API with a service-account token reaches a subscriber.

## Why this shape

- **Docker only, no cloud.** A single broker image and a single Grafana image; both
  pull once and run locally. No Grafana Cloud, no external MQTT.
- **testcontainers over a shared compose broker for Tier 1** so integration tests are
  self-contained and parallel-safe — the broker's lifecycle is the test's, nothing to
  start or clean up by hand, and CI needs no extra services.
- **The dev stack is the E2E target**, so there is exactly one "real Grafana" to
  understand, used for both poking by hand and automated E2E.

## Prerequisites

- Go + Node toolchain at upstream's pinned versions (set in Phase 1).
- Docker daemon running (Docker Desktop with WSL2 integration, or native). Tier 0
  needs neither.
