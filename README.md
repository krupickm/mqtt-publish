# krupicka-mqttpublish-datasource

A small, generic **Grafana data source plugin** that publishes one MQTT message per
explicit HTTP request. It is the write-only companion to Grafana's read-only
[MQTT data source](https://grafana.com/docs/plugins/grafana-mqtt-datasource/latest/):
reading stays upstream, this plugin only publishes.

Derived from [`grafana/mqtt-datasource`](https://github.com/grafana/mqtt-datasource)
(Apache-2.0) with querying/streaming removed and a publish resource endpoint added.
Design and rationale: [`MQTT Publish Data Source — Spec.md`](./MQTT%20Publish%20Data%20Source%20—%20Spec.md).

## Publish

```shell
curl -X POST \
  -H "Authorization: Bearer $GRAFANA_SA_TOKEN" \
  --data-binary '80' \
  https://grafana.example/api/datasources/uid/mqtt-write/resources/publish/reactor1/jacket/setpoint/set
# 202 {"requestId":"…","topic":"reactor1/jacket/setpoint/set","qos":1,…}
```

The caller never talks to the broker: Grafana authenticates, the plugin authorizes
(role, allowed users, topic allow-list) and publishes with the instance's fixed
QoS/retain, and the broker ACL is the last line of defence.

## Develop & test

Everything runs through `make` on a laptop with Docker. See **[TESTING.md](./TESTING.md)**.

```shell
make test              # Go unit + frontend unit — no Docker, the fast gate
make test-integration  # Go integration vs a throwaway Mosquitto (testcontainers)
make dev               # local Grafana (:3000) + Mosquitto, plugin provisioned
make e2e               # Playwright against the dev stack
```

## Status

Scaffolded, no plugin code yet — next step is deriving from upstream (Phase 1 in the spec).

## License

Apache-2.0, as upstream. See `NOTICE` (added during Phase 1).
