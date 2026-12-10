# krupicka-mqttpublish-datasource

[![CI](https://github.com/krupickm/mqtt-publish/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/krupickm/mqtt-publish/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/krupickm/mqtt-publish)](https://github.com/krupickm/mqtt-publish/releases/latest)
[![License](https://img.shields.io/github/license/krupickm/mqtt-publish)](LICENSE)

A small, generic **Grafana data source plugin** that publishes one MQTT message per
explicit HTTP request. It is the write-only companion to Grafana's read-only
[MQTT data source](https://grafana.com/docs/plugins/grafana-mqtt-datasource/latest/):
reading stays upstream, this plugin only publishes.

The data requests are provided by the [Control Panel](https://github.com/krupickm/control-panel),
providing complete solution for publishing to MQTT.

Derived from [`grafana/mqtt-datasource`](https://github.com/grafana/mqtt-datasource)
(Apache-2.0) with querying/streaming removed and a publish resource endpoint added.
Design and rationale: [`MQTT Publish Data Source — Spec.md`](https://github.com/krupickm/mqtt-publish/blob/main/MQTT%20Publish%20Data%20Source%20—%20Spec.md).

## Publish

```shell
curl -X POST \
  -H "Authorization: Bearer $GRAFANA_SA_TOKEN" \
  --data-binary '80' \
  https://grafana.example/api/datasources/uid/mqtt-write/resources/publish/reactor1/jacket/setpoint/set
# 202 {"requestId":"…","topic":"reactor1/jacket/setpoint/set","qos":1,…}
```

QoS and retain default to the instance settings; override them per message with
`?qos=0|1|2` and/or `?retain=true|false` (anything else is a 400 `invalid_option`). The
receipt always reports the values actually used.

The caller never talks to the broker: Grafana authenticates, the plugin authorizes
(role, allowed users, topic allow-list) and publishes, and the broker ACL is the last
line of defence.

## Develop & test

Everything runs through `make` on a laptop with Docker. See **[TESTING.md](https://github.com/krupickm/mqtt-publish/blob/main/TESTING.md)**.

```shell
make test              # Go unit + frontend unit — no Docker, the fast gate
make test-integration  # Go integration vs a throwaway Mosquitto (testcontainers)
make dev               # local Grafana (:3000) + Mosquitto, plugin provisioned
make e2e               # Playwright against the dev stack
```

## Install

Releases ship an **unsigned** zip (`krupicka-mqttpublish-datasource-<version>.zip`, built
for linux/darwin/windows) on the GitHub release page. Unzip it into Grafana's plugin
directory and allow it to load unsigned:

```shell
unzip krupicka-mqttpublish-datasource-1.1.0.zip -d /var/lib/grafana/plugins/
# grafana.ini [plugins] allow_loading_unsigned_plugins, or:
GF_PLUGINS_ALLOW_LOADING_UNSIGNED_PLUGINS=krupicka-mqttpublish-datasource
```

Or let Grafana fetch it on start:
`GF_PLUGINS_PREINSTALL_SYNC=krupicka-mqttpublish-datasource@1.1.0@<zip URL>`.

Requires Grafana >= 13.2. Provision an instance like
[`provisioning/grafana/datasources`](https://github.com/krupickm/mqtt-publish/tree/main/provisioning/grafana/datasources) (connection keys as
upstream; `qos`, `retain`, `topicFilters`, `minRole`, `maxPayloadBytes`,
`publishTimeoutMs`, `logPayload` are the publish settings), and restrict the broker user
by ACL to the topics it may write.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Report security issues privately, as described in
[SECURITY.md](SECURITY.md).

## License

Apache-2.0, as upstream. See `NOTICE`.
