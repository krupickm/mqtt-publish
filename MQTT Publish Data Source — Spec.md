# MQTT Publish Data Source — Spec

Oct 20, 2026 · @Martin

A small, generic Grafana data source plugin with a Go backend that publishes one MQTT message per explicit HTTP request. It is the write-only companion to Grafana's [MQTT data source](https://grafana.com/docs/plugins/grafana-mqtt-datasource/latest/), which already covers reading, and is meant to be useful outside our stack.

## Scope

- **Does:** publish a payload to a topic when a caller POSTs to the data source's resource endpoint; check who is calling and whether the topic is allowed; log every attempt.
- **Does not:** subscribe, stream, answer queries, wait for device replies, or retry. Reading stays with the upstream MQTT data source.
- **Callers:** any frontend code inside Grafana (our control panel first), or a script using a Grafana service-account token. All go through Grafana's resource API, never to the plugin directly.

## Conventions

- **English throughout.** This is a public, outside-world module: identifiers, user-facing strings, log messages, error messages, config-UI labels, comments and docs are all in English. No Czech (or other localisation) anywhere. If localisation is ever wanted, it is a separate, deliberate i18n effort — not ad-hoc translated strings.
- **Plugin id** `krupicka-mqttpublish-datasource`; **license** Apache-2.0 (as upstream, credited in `NOTICE`).

## Why a separate plugin

The upstream data source is read-only, and the one attempt to add writing to it publishes through the query path, which is unsafe for commands.

- **Upstream is read-only.** Version 1.3.8 (September 2026) lists metrics and streaming as its features; its changelog has no publishing ([docs](https://grafana.com/docs/plugins/grafana-mqtt-datasource/latest/), [changelog](https://grafana.com/grafana/plugins/grafana-mqtt-datasource/changelog/)). A request to send messages from a panel is open as [issue #65](https://github.com/grafana/mqtt-datasource/issues/65).
- **The open publish PR uses queries.** [PR #93](https://github.com/grafana/mqtt-datasource/pull/93) publishes when a query carrying `topic` and `payload` runs. Grafana re-runs queries on dashboard load, refresh, time-range change and panel edit, so a command can be sent again without anyone clicking. This plugin publishes only on an explicit resource POST.
- **Keeping it separate** avoids carrying a fork of upstream, gives the write side its own broker user and ACL, and keeps the plugin small enough to audit.

## Architecture

&#91;embedded content: publish path · request down, receipt back\]

The caller never talks to the broker. Grafana authenticates the request and hands it to the plugin with the user attached; the plugin's checks run before anything reaches the broker, and the broker's ACL is the last line.

## Data source settings

Connection settings are taken from the upstream MQTT data source unchanged: same keys, same meaning, same settings page. Only the publish settings are new. Everything that decides what may be published lives in the data source settings, not in the request: allowed topics and who may publish are fixed per instance. QoS and retain are per-instance defaults that a request may override (see [Request](#request)).

### Inherited from upstream

Keys and behaviour as documented in [Configure the MQTT data source](https://grafana.com/docs/plugins/grafana-mqtt-datasource/latest/configure/).

| Setting | Key | Upstream behaviour |
| --- | --- | --- |
| URI | `jsonData.uri` | `tcp://`, `tls://`, `ws://`, `wss://`; aliases `mqtt://`, `ssl://`, `tcps://`, `mqtts://`; default port per scheme |
| Client ID | `jsonData.clientID` | Optional; empty means a random `grafana_<number>`. Set it explicitly here so it never collides with the reader |
| Username | `jsonData.username` |  |
| Password | `secureJsonData.password` | Stored encrypted |
| Use TLS Client Auth | `jsonData.tlsAuth` | Client certificate and key |
| With CA Cert | `jsonData.tlsAuthWithCACert` | Custom CA for the broker certificate |
| Skip TLS Verification | `jsonData.tlsSkipVerify` |  |
| TLS CA cert, client cert, client key | `secureJsonData.tlsCACert`, `tlsClientCert`, `tlsClientKey` | PEM |
| Secure SOCKS proxy (PDC) | as upstream | Grafana Cloud only; carried over, unused on-premises |

### Publish settings (this plugin only)

| Setting | Key | Default | Notes |
| --- | --- | --- | --- |
| Default QoS | `jsonData.qos` | 1 | 0, 1 or 2; a request may override it with `?qos=` |
| Default retain | `jsonData.retain` | false | a request may override it with `?retain=` |
| Topic filters | `jsonData.topicFilters` | empty = publish nothing | MQTT filter syntax, e.g. `+/+/+/set` |
| Minimum role | `jsonData.minRole` | Editor | Viewer, Editor or Admin |
| Allowed users | `jsonData.allowedUsers` | empty = anyone with the minimum role | Grafana logins |
| Max payload | `jsonData.maxPayloadBytes` | 4096 |  |
| Publish timeout | `jsonData.publishTimeoutMs` | 5000 | Wait for the broker's acknowledgement |
| Log payloads | `jsonData.logPayload` | true | Truncated to 256 bytes |

### Provisioning example

The upstream block plus the publish keys:

```yaml
apiVersion: 1
datasources:
  - name: MQTT write
    type: krupicka-mqttpublish-datasource
    uid: mqtt-write
    jsonData:
      uri: tcp://mosquitto:1883
      username: grafana-write
      clientID: grafana-mqtt-write
      tlsAuth: false
      tlsAuthWithCACert: false
      tlsSkipVerify: false
      qos: 1
      retain: false
      topicFilters: ["+/+/+/set"]
      minRole: Editor
    secureJsonData:
      password: $__file{/run/secrets/mqtt_grafana_write}
```

`$__file{}` reads the password from a Docker secret, matching the stack's file-backed secrets.

## Resource API v1 (frozen)

One endpoint: `POST /api/datasources/uid/{uid}/resources/publish/{topic}` publishes the request body to `{topic}` with the instance's default QoS and retain (or the request's overrides), and returns a receipt. Grafana routes the call to the plugin's `CallResource` handler after its own authentication ([resource handler docs](https://grafana.com/developers/plugin-tools/how-to-guides/app-plugins/add-resource-handler)).

### Topic in the path

- Each topic level is one path segment, percent-encoded on its own (`encodeURIComponent` per level), so any valid MQTT topic name fits. (Confirmed live: Grafana percent-decodes the path before the plugin sees it, so the plugin splits the decoded path on `/`. A valid MQTT level never contains `/`, so this is lossless for real topics; a `%2F` would simply become a level separator.)
- Rejected with 400: wildcards `+` and `#`, a first level starting with `$`, empty levels, a leading or trailing slash, a topic over 1024 bytes in UTF-8.

### Request

- **Body:** the MQTT payload, byte for byte. Any `Content-Type` is accepted; the plugin does not parse it. An empty body publishes a zero-length payload.
- **`X-Request-Id`** (optional, up to 64 characters): echoed in the receipt and the audit log; generated if absent.
- **`?qos=0|1|2`** and **`?retain=true|false`** (optional query parameters): override the instance's default QoS and retain for this one message. Absent means the default; any other value is rejected with 400 `invalid_option`. The receipt and the audit log always show the values actually used. (Added after v1.0.0; additive, so existing callers are unaffected.)

### Response

`202 Accepted` with a JSON receipt once the broker has acknowledged the publish (QoS 1 or 2), or once it has been written to the connection (QoS 0):

```json
{
  "requestId": "6f1c…",
  "topic": "reactor1/jacket/setpoint/set",
  "qos": 1,
  "retain": false,
  "bytes": 2,
  "publishedAt": "2026-10-20T15:04:05.123Z"
}
```

`202` means the broker accepted the message. It says nothing about whether a device acted on it.

### Errors

Every error returns `application/json`: `{"error": "<code>", "message": "<human text>", "requestId": "<id>"}`. Unauthenticated calls never reach the plugin; Grafana rejects them first.

| Status | `error` | When |
| --- | --- | --- |
| 400 | `invalid_topic` | Topic breaks a path rule |
| 400 | `invalid_option` | `qos` is not 0, 1 or 2, or `retain` is not `true` or `false` |
| 403 | `forbidden` | Caller's role is below `minRole`, or caller is not in `allowedUsers` |
| 403 | `topic_not_allowed` | Topic matches none of `topicFilters` |
| 404 | `not_found` | Any resource path other than `publish/…` |
| 405 | `method_not_allowed` | Method other than POST on `publish/…` |
| 413 | `payload_too_large` | Body over `maxPayloadBytes` |
| 502 | `broker_unavailable` | No open broker connection at the moment of the request |
| 504 | `broker_timeout` | No acknowledgement within `publishTimeoutMs` |

### Example

```shell
curl -X POST \
  -H "Authorization: Bearer $GRAFANA_SA_TOKEN" \
  --data-binary '80' \
  https://grafana.example/api/datasources/uid/mqtt-write/resources/publish/reactor1/jacket/setpoint/set
# 202 {"requestId":"…","topic":"reactor1/jacket/setpoint/set","qos":1,…}

# Same, but retained and at QoS 2 regardless of the instance defaults:
curl -X POST -H "Authorization: Bearer $GRAFANA_SA_TOKEN" --data-binary '80' \
  'https://grafana.example/api/datasources/uid/mqtt-write/resources/publish/reactor1/jacket/setpoint/set?qos=2&retain=true'
```

## Backend behaviour

One broker connection per data source instance, every request checked before it touches the broker, and a fast failure instead of a late command when the broker is unreachable.

### Connection

- One MQTT v3.1.1 client per data source instance, built by the client code taken from upstream: `eclipse/paho.mqtt.golang` at the version upstream pins, the same connect options, held by the SDK's instance manager as upstream does. Changed settings dispose the old instance and create a new one.
- Connecting and reconnecting behave exactly as in upstream's client.
- **No offline queue** (the one deliberate addition to the copied client). If the connection is not open when a request arrives, the request fails with 502 at once. The client library must not buffer a command during a reconnect and send it later: a setpoint arriving minutes late is worse than an error. This gets its own test.

### Publish pipeline

1. Validate the topic path → 400 `invalid_topic`; validate the `qos`/`retain` overrides → 400 `invalid_option`.
2. Check the caller from the request's plugin context: role at least `minRole`, and listed in `allowedUsers` if that list is set → 403 `forbidden`.
3. Match the topic against `topicFilters` → 403 `topic_not_allowed`.
4. Check the body size → 413 `payload_too_large`.
5. Check the connection is open → 502 `broker_unavailable`.
6. Publish with the effective QoS and retain (override, else instance default); wait up to `publishTimeoutMs` → 504 `broker_timeout`.
7. Write the audit line and return the 202 receipt.

Authorization comes before any broker check, so a caller without rights learns nothing about the broker. The plugin never retries a publish.

### Health check

The data source's *Save & test* button connects with the given settings and answers like upstream: **MQTT Connected** or **MQTT Disconnected**. It publishes nothing.

### No queries

`QueryData` is not implemented, and `plugin.json` declares the plugin as not queryable, so it never appears in a panel's data source picker. The exact flags get confirmed in phase 1.

### Audit log

Every request, accepted or rejected, writes one structured line through the SDK logger: time, request ID, user login and role, data source uid, topic, payload size, QoS and retain used, payload (truncated, if `logPayload`), result code and broker latency. It lands in Grafana's log output with the rest of the container logs.

## Security model

Four independent layers decide whether a message goes out; any one of them can stop it.

1. **Grafana authentication.** Only a logged-in user or a service-account token reaches the resource API.
2. **The plugin's own role and user check.** Needed because in Grafana OSS anyone who may use a data source can call its resources. Grafana's fine-grained RBAC is an Enterprise and Cloud feature ([RBAC overview](https://grafana.com/docs/grafana/latest/administration/roles-and-permissions/access-control/)), and plugin-defined permissions on backend resources need the `externalServiceAccounts` feature and a single-org setup ([plugin RBAC guide](https://grafana.com/developers/plugin-tools/how-to-guides/app-plugins/implement-rbac-in-app-plugins)). So the plugin checks the basic role itself.
3. **Topic allow-list, deny by default.** An instance with no `topicFilters` publishes nothing.
4. **Broker ACL.** The plugin's broker user should only be allowed to publish where the filters allow, so a plugin bug cannot widen access.

Also: credentials are stored encrypted in `secureJsonData`; payload size is capped; wildcards are rejected; there is no query path that could replay a command; every attempt is logged.

What it does **not** do: judge whether an allowed value is sensible. A user with the right role can send a wrong setpoint to an allowed topic. Value and interlock checks belong downstream, in whatever consumes the topic.

## Project, tests and packaging

The repository starts as a copy of [grafana/mqtt-datasource](https://github.com/grafana/mqtt-datasource) (Apache-2.0, credited in a `NOTICE` file), with subscribing and streaming removed and publishing added. Layout, libraries, tooling and CI stay as upstream has them.

### Taken from upstream

- **Go:** settings parsing, URI handling, TLS setup, MQTT client construction, instance management, health check, logging.
- **Frontend:** the settings page and its components, with one added section for the publish settings.
- **Tooling:** the `create-plugin` structure, npm, `mage`, the golangci-lint configuration, changesets, the Playwright setup, and the Go and SDK versions of upstream's latest release.
- **Removed:** the query editor, `QueryData`, streaming, and the subscription store.

### New in this plugin

Only the publish path: the resource handler and its pipeline, topic path and filter handling, the role and user check, the audit log, the publish settings and their section on the settings page, and the README.

### Source layout

Upstream's layout, with new files marked:

```text
mqttpublish-datasource/
├── pkg/
│   ├── main.go              # as upstream
│   ├── mqtt/                # from upstream; subscribe parts removed, fail-fast publish added
│   └── plugin/
│       ├── datasource.go    # from upstream; QueryData and streaming removed, CallResource added
│       ├── publish.go       # new: validate → authorize → filter → size → publish
│       ├── topic.go         # new: path ↔ topic, filter matching
│       └── audit.go         # new
├── src/
│   ├── plugin.json
│   ├── module.ts
│   └── ConfigEditor.tsx     # from upstream, plus the publish settings section
├── .changeset/
├── provisioning/            # dev data source, Mosquitto config with ACL
├── docker-compose.yaml      # dev Grafana + Mosquitto
├── Magefile.go
└── NOTICE
```

### Tracking upstream

Each upstream release is checked for changes to the copied parts, security fixes first (1.3.8 fixed two CVEs, per the [changelog](https://grafana.com/grafana/plugins/grafana-mqtt-datasource/changelog/)), and ported. Go and SDK versions follow upstream's latest release.

### Tests

- **Upstream's tests** for the copied client and settings stay and keep passing.
- **Go unit tests for the new parts:** topic path parsing and encoding, filter matching with `+` and `#`, the role × allowed-users matrix, receipt and error JSON.
- **Go integration tests against a real Mosquitto container:** publish at QoS 0 and 1; broker paused → 504; broker down → 502 immediately; after a reconnect, a subscriber receives nothing that was requested while the broker was down; ACL denial surfaces as an error.
- **End-to-end (Playwright, as upstream):** the settings page saves; *Save & test* reports MQTT Connected and Disconnected as expected; a POST through Grafana's API with a service-account token reaches a subscriber.
- **CI:** `go test -race` (a Grafana reviewer found a race condition in PR #93 this way), lint, frontend tests, build.

### Packaging

- Our IPC needs only the `linux/amd64` backend binary; a public release ships the platforms `create-plugin` builds by default.
- Internally the plugin runs unsigned, allowed with `GF_PLUGINS_ALLOW_LOADING_UNSIGNED_PLUGINS=<plugin-id>`. A listing in Grafana's plugin catalog would need the plugin signed through Grafana's review.

## Implementation plan

Seven phases. The control panel's write path can start as soon as phase 2 is done; the last phase offers the work back to upstream.

1. **Derive from upstream.** Copy the repository, strip querying and streaming, rename to `krupicka-mqttpublish-datasource`, add `NOTICE`.
   - Done when: a provisioned instance with upstream's settings passes *Save & test* against the dev Mosquitto with **MQTT Connected**, a wrong password gives **MQTT Disconnected**, upstream's remaining tests pass, and the plugin does not appear in a panel's data source picker.
2. **Publish endpoint.** The pipeline, the publish settings, the receipt and every error code.
   - Done when: unit tests cover each error code, the curl example works through Grafana, and the handling of percent-encoded topic levels is confirmed through Grafana's real resource routing.
3. **Fail fast and integration tests.**
   - Done when: the broker-down, broker-paused and reconnect tests pass under `go test -race`.
4. **Audit log.**
   - Done when: every request, accepted or rejected, produces exactly one line with all fields.
5. **Package and deploy into the IPC stack.**
   - Done when: the production Grafana loads the plugin, the provisioned `mqtt-write` instance passes *Save & test*, and the broker user `grafana-write` may publish only to `…/set` topics.
6. **Optional public release.** README, Apache-2.0 license as upstream, multi-platform build, signing through Grafana's review.
7. **Offer it upstream.** Open an issue and pull request on grafana/mqtt-datasource proposing publish through a resource handler instead of the query path of [PR #93](https://github.com/grafana/mqtt-datasource/pull/93), meeting that PR's review points: race-free, publish tests, docs, changeset.
   - Done when: the proposal is filed. If upstream merges it, this plugin is retired and the control panel's `writeDatasourceUid` points at the `mqtt` instance, and the connection settings carry over unchanged because their keys are already upstream's.

## Decisions

- **Plugin id:** `krupicka-mqttpublish-datasource`, with a personal prefix.
- **License:** the same as upstream, Apache-2.0 ([pkg.go.dev](https://pkg.go.dev/github.com/grafana/mqtt-datasource@v1.1.0-beta.2)).
- **MQTT v5:** not supported; the plugin speaks MQTT v3.1.1 only. v5's extras (user properties, response topics, reason codes) bring data-handling responsibilities that nothing here needs yet.
- **QoS and retain:** the data source configuration sets the defaults; any caller allowed to publish may override either per message with `?qos=` / `?retain=`. Deliberately no admin switch to forbid overrides (kept simple); role, topic filters and the broker ACL still decide who may publish where. Retained messages persist on the broker, so callers own that choice.

## Sources

- [Grafana MQTT data source docs](https://grafana.com/docs/plugins/grafana-mqtt-datasource/latest/) and [changelog](https://grafana.com/grafana/plugins/grafana-mqtt-datasource/changelog/)
- [grafana/mqtt-datasource issue #65](https://github.com/grafana/mqtt-datasource/issues/65) and [PR #93](https://github.com/grafana/mqtt-datasource/pull/93)
- [Grafana: add a resource handler](https://grafana.com/developers/plugin-tools/how-to-guides/app-plugins/add-resource-handler)
- [Grafana RBAC overview](https://grafana.com/docs/grafana/latest/administration/roles-and-permissions/access-control/)
- [Grafana: implement RBAC in app plugins](https://grafana.com/developers/plugin-tools/how-to-guides/app-plugins/implement-rbac-in-app-plugins)
