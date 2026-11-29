# Changelog

## 1.0.0

Initial release.

- `POST .../resources/publish/{topic}`: publish one MQTT v3.1.1 message with the instance's
  fixed QoS/retain, after role / allowed-user / topic allow-list checks.
- Fail fast: 502 when the broker is down, 504 on publish timeout; no retries or offline queue.
- One structured audit log line per request, with optional payload logging (truncated to 256 B).
- Config editor for connection and publish settings.
