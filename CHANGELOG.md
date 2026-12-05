# Changelog

## 1.1.0

- Per-message QoS/retain override: `?qos=0|1|2` and `?retain=true|false` on the publish
  request; the instance settings become defaults (labelled "Default QoS" / "Default retain").
  Invalid or malformed values return 400 `invalid_option`. Audit lines now include `qos` and `retain`.
- Dependency security updates (npm audit fix; react-router pinned to patched versions via
  `overrides`, since `@grafana/ui` still depends on react-router 6). Build-time only: Grafana
  provides `@grafana/ui` at runtime.

## 1.0.0

Initial release.

- `POST .../resources/publish/{topic}`: publish one MQTT v3.1.1 message with the instance's
  fixed QoS/retain, after role / allowed-user / topic allow-list checks.
- Fail fast: 502 when the broker is down, 504 on publish timeout; no retries or offline queue.
- One structured audit log line per request, with optional payload logging (truncated to 256 B).
- Config editor for connection and publish settings.
