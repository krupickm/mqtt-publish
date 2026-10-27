# Implementation plan — build checklist

Derived from `MQTT Publish Data Source — Spec.md`. Work packages (WP) are small and
independently testable; a coding agent takes **one WP at a time**, writes its tests,
and runs the gate (`make test`, plus `make test-integration` for Tier-1 WPs) until
green before moving on.

## Cross-cutting principles

- **Fresh scaffold; upstream is inspiration, not a base.** Start from
  `@grafana/create-plugin` (a datasource with a Go backend — the same structure
  upstream uses), then hand-port the ~150 lines of MQTT connection code (paho client
  construction, TLS, PDC proxy, the `Options` settings struct, health check) from
  `grafana/mqtt-datasource` as reference. **No fork, no dependency on upstream, no
  release tracking, no upstream PR.** The lifted code keeps upstream's Apache-2.0
  credit in `NOTICE`.
- **Keep the ported config surface compatible.** The connection `jsonData` /
  `secureJsonData` keys match upstream's so provisioning carries over (spec §Data
  source settings). The publish keys are this plugin's own.
- **Versions:** whatever `create-plugin` pins for the scaffold; MQTT client
  `eclipse/paho.mqtt.golang`; Grafana dep `>=11.0.0` (dev compose: 11.3.0).
- **English throughout** — identifiers *and* user-facing strings, logs, error messages,
  config-UI labels, docs (public, outside-world module; no Czech). Plugin id
  `krupicka-mqttpublish-datasource`, Apache-2.0.
- **Everything through `make`.** `make test` is the gate; Tier-1 via
  `make test-integration` (testcontainers Mosquitto); Tier-2 `make dev` / `make e2e`.

> **Spec note:** §"Project, tests and packaging" says the repo "starts as a copy of
> grafana/mqtt-datasource." That is superseded — it is *inspired by* upstream (fresh
> scaffold + hand-ported client), not a copy. Apache-2.0 `NOTICE` credit stands.

## Locked decisions

- **D1 — fail fast:** `CleanSession(true)`; gate every publish on `IsConnectionOpen()`
  → 502 *before* calling `paho.Publish` (nothing handed to paho while down, so nothing
  buffers/resends); keep `SetAutoReconnect(true)` for recovery of the *next* request;
  wait on the publish token up to `publishTimeoutMs` → 504. The narrow
  check-then-ack race is documented, not engineered away.
- **D2 — topic path decoding (RESOLVED, WP2.8 live):** Grafana percent-decodes the
  resource path before `CallResource`, including `%2F` → `/`. The handler splits the
  already-decoded path on `/`; `%2F` is therefore a level separator, not a literal slash
  within a level. This matches MQTT (where `/` is always the separator; a valid level
  never contains one), so no decode workaround is needed — the plain split is correct.
- **D3 — anonymous/nil user:** dev-environment concern only. Fail closed: a nil/absent
  user that still reaches the plugin is treated by its reported org role, else 403.
- **D4 — scope:** Phases 1–4 below are the coding build. Phase 5 packages into the
  **IPC Grafana instance** (not CERIT k8s), validated locally in the full staging
  stack first. Phases 6–7 (public release, upstream PR) are out for now.

## Target layout (scaffold + ported/new files marked)

```
pkg/
  main.go               scaffold entrypoint
  mqtt/client.go        ported: { IsConnected; Publish; Dispose } + connect/TLS/proxy
  plugin/
    datasource.go       scaffold: instance mgmt, settings parse, health; QueryData left unimplemented
    publish.go   (new)  the 7-step pipeline orchestrator (CallResource)
    topic.go     (new)  pure: parseTopicPath(), matchFilters()
    audit.go     (new)  one structured log line per request
src/
  plugin.json           id/name set; declared not queryable
  components/ConfigEditor  connection + publish-settings section
NOTICE                  Apache-2.0 credit for the ported client code
```

---

## Phase 1 — Scaffold + port (test = builds, loads, Save & test works)

- [x] **WP1.1 Scaffold.** `@grafana/create-plugin` → datasource with a Go backend,
  landed in this repo **without clobbering** the existing scaffold files (`Makefile`,
  `docker-compose.yaml`, `README.md`, `TESTING.md`, `PLAN.md`, the spec, `provisioning/`,
  `.githooks/`, `.gitignore`, `CLAUDE.md`). Set plugin id
  `krupicka-mqttpublish-datasource`, name "MQTT Publish"; add `NOTICE`. *Done when:*
  `make build` produces `./dist`, and `make test` passes on the generated stubs.
- [x] **WP1.2 Port the MQTT client + health.** Done. `pkg/mqtt/client.go`
  (`{ IsConnected; Publish(stub); Dispose }`, `CleanSession(true)`, PDC proxy ported),
  `pkg/mqtt/proxy.go`, `pkg/plugin/datasource.go` (settings parse, instance mgmt),
  `pkg/plugin/health.go`. `plugin.json` `metrics:false` (picker only lists
  `metrics:true`); `QueryData` unimplemented → `/api/ds/query` 404. Dev stack: health
  → MQTT Connected; bad-URI → MQTT Disconnected.
  - **Accepted deviations:** (a) `SetConnectRetry(true)` + 5s interval so an instance
    created while the broker is down recovers without a settings change — `NewClient`
    no longer errors on broker-down; health reflects real state. *Re-verify this does
    not undermine fail-fast in WP3.3/3.4* (our 502 gate is `IsConnectionOpen()`, so no
    publish is ever handed to paho while down — should hold). (b) Generated
    `pkg/models` (apiKey/path stub) deleted as dead code. (c) Wrong-password proof
    deferred to Phase 3 (dev Mosquitto is anonymous); bad-URI exercises the same
    disconnected path.

- [x] **WP1.3 Frontend ConfigEditor** — done. `ConfigEditor` now renders the real
  connection fields (URI, client ID, username, password; TLS CA/client cert/key + skip-verify),
  writing the exact `jsonData`/`secureJsonData` keys the Go backend reads. Query-side scaffold
  removed (`QueryEditor.tsx` deleted, `datasource.ts` trimmed to the constructor, `module.ts`
  registers only the config editor, query types dropped from `types.ts`). English labels.
  Jest unit test added; `test:ci` gets `--forceExit` (React scheduler's MessageChannel keeps
  jest alive in jsdom — benign, tests finish first). Verified on the `make dev` stack: plugin
  loads, datasource provisions, *Save & test* = MQTT Connected; new `module.js` served (old
  `apiKey`/`path` stub gone). Publish-settings section is WP2.9. (Browser Playwright e2e
  pending a host `libnspr4` sysdep — Tier-2, not the gate.)

## Phase 2 — Publish endpoint (Tier-0 unit tests)

- [x] **WP2.1 `topic.go: parseTopicPath(levels) (string, error)`** — join levels; reject
  `+`/`#`, first level leading `$`, empty levels, leading/trailing slash, >1024 B UTF-8
  → `invalid_topic`. Done: `*topicError`, `errors.Is(err, errInvalidTopic)`, code
  `invalid_topic`; `TestParseTopicPath` (5 valid + 10 invalid, incl. multibyte over-length).
- [x] **WP2.2 `topic.go: matchFilters(topic, filters) bool`** — MQTT `+`/`#` semantics;
  empty filters = deny. Done: filter validated up front (`#` final-only, `+` whole-level),
  `#` absorbs zero+ levels; `TestMatchFilters` (20 cases incl. deny-by-default).
- [x] **WP2.3 `authorize(user, settings) error`** — role ≥ `minRole`; membership in
  `allowedUsers` when set. Done in `authz.go`: matches `user.Login` (exact), fails closed on
  nil/empty/unknown role incl. "None"; `forbidden`/403 coded error (`errors.Is(err, errForbidden)`);
  `TestAuthorize` (16 cases, full role × allowedUsers matrix).
- [x] **WP2.4 Publish settings parse + defaults** — qos 1, retain false, topicFilters
  empty, minRole Editor, allowedUsers empty, maxPayloadBytes 4096, publishTimeoutMs 5000,
  logPayload true. Done in `settings.go`: defaults-prefilled unmarshal (explicit `false`/`0`
  survive), ordered `Role` + `AtLeast`/`ParseRole` for WP2.3; also rejects unknown role / qos>2.
  *Tests:* defaults, overrides (incl. zero/false), invalid, `TestRole_AtLeast`.
- [x] **WP2.5 `mqtt.Client.Publish(topic, payload, qos, retain, timeout)`** — real impl:
  `IsConnectionOpen()` gate before any paho call, token wait up to timeout, QoS/retain
  passed through. Done: HTTP-agnostic sentinels `mqtt.ErrNotConnected` / `mqtt.ErrTimeout`
  (`errors.Is`-matchable); a broker-rejected publish wraps `token.Error()`. Fake-paho unit
  tests cover not-connected (no paho call), success, timeout, token error.
- [x] **WP2.6 `publish.go` pipeline + JSON** — `runPublish` orchestrates
  validate→authorize→filter→size→publish→audit-seam→respond. 202 receipt
  `{requestId,topic,qos,retain,bytes,publishedAt}` (spec shape); error body
  `{error,message,requestId}`; `X-Request-Id` echoed (≤64) else generated (crypto/rand hex).
  Error map: invalid_topic 400, forbidden 403, topic_not_allowed 403, payload_too_large 413,
  broker_unavailable 502 (incl. broker-rejected), broker_timeout 504. Audit is a one-line seam
  (full audit = WP4.1). Messages currently Czech — English conversion tracked (see repo issues).
  *Tests:* one per code + 202 shape + request-id, fake client + synthetic context.
- [x] **WP2.7 `CallResource` routing** — `publish/…` + POST → pipeline; any other path →
  404 `not_found`; non-POST on `publish/…` → 405 `method_not_allowed`;
  `CallResourceHandler` assertion registered. `PublishSettings` parsed once in
  `NewDatasource` (fixed per instance; bad config fails the load, before the broker opens);
  `X-Request-Id` header read case-insensitively. *Tests:* routing table + invalid-settings load.
- [x] **WP2.8 Real-Grafana confirmation (resolves D2)** — done against the `make dev` stack
  (Grafana 13.2.0 + Mosquitto). A POST to `publish/reactor1/jacket/temp/set` reached a
  `mosquitto_sub` subscriber with the exact topic + payload; 403 topic_not_allowed /
  413 / 405 / 404 and `X-Request-Id` echo all confirmed live. D2 resolved: Grafana decodes
  the path (incl. `%2F`→`/`) before `CallResource`; the plain split is correct (see D2 above).
- [x] **WP2.9 Publish-settings UI** — add the publish-settings section (QoS, retain,
  topic filters, min role, allowed users, max payload, timeout, log payload) to the
  `ConfigEditor` (built in WP1.3). User-facing strings in English. *Done when:* the
  settings save round-trips the publish keys; a jest test covers the section.

## Phase 3 — Fail fast + integration (Tier-1, testcontainers, `-race`)

- [x] **WP3.1** publish QoS 0 and QoS 1; subscriber receives the exact payload.
- [x] **WP3.2** broker paused → 504 `broker_timeout` within `publishTimeoutMs`.
- [x] **WP3.3** broker down → 502 `broker_unavailable` immediately (no buffering).
- [x] **WP3.4** after reconnect, a subscriber receives **nothing** that was requested
  while the broker was down (the fail-fast / no-offline-queue guarantee — its own test).
- [x] **WP3.5** auth + `aclfile` fixture (next to the test, mounted into its container):
  the broker user may publish only to `+/+/+/set`; a publish outside that is refused and
  surfaces as an error. *(Note: bad credentials surface as a client error → 502; but an
  MQTT v3.1.1 ACL publish denial is dropped silently by the broker — QoS-1 is still
  PUBACKed, so it surfaces as non-delivery, asserted as such, not as a client error.)*

## Phase 4 — Audit log (Tier-0 + asserted in Tier-1)

- [x] **WP4.1 `audit.go`** — exactly one structured line per request (accepted or
  rejected): time, request id, user login + role, ds uid, topic, payload size, payload
  (truncated to 256 B when `logPayload`), result code, broker latency. *Tests:* one line
  per outcome; truncation; all fields present.

## Phase 5 — Package into IPC Grafana (local full staging first; no CERIT k8s)

- [~] Build `linux/amd64` backend; load unsigned via
  `GF_PLUGINS_ALLOW_LOADING_UNSIGNED_PLUGINS`. Validate the whole thing in the local
  full staging stack, then provision `mqtt-write` in the IPC Grafana; broker user
  `grafana-write` restricted to `…/set` by ACL.
  - [x] Local full-staging validated (2026-10-27): `make build` → loadable linux/amd64
    dist (`gpx_mqtt_publish_linux_amd64`, static/stripped); unsigned load OK; datasource
    `mqtt-write` provisions; health "MQTT Connected"; publish → 202 + subscriber delivery
    + `X-Request-Id` echo; 403 `topic_not_allowed`; 413 `payload_too_large`; exactly one
    enriched audit line per request (requestId, user, role, dsUid, topic, bytes, result,
    latencyMs, payload truncated to 256 B).
  - [ ] Provision `mqtt-write` in the **IPC Grafana** (needs infra access); broker user
    `grafana-write` restricted to `…/set` by ACL.

## Out of scope

Subscribe/stream/query, MQTT v5, per-request QoS/retain, retries/offline queue,
device-reply waiting, payload validation, and Phases 6–7 (public release, upstream PR).
