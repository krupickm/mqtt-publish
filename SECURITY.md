# Security policy

This plugin turns HTTP requests into MQTT commands that may reach real devices, so
security reports are taken seriously.

## Reporting a vulnerability

**Do not open a public issue.** Report privately via
[GitHub private vulnerability reporting](https://github.com/krupickm/mqtt-publish/security/advisories/new).

Please include the affected version, your Grafana version, and steps to reproduce.
You can expect an acknowledgement within a week. Fixes are released as a patch version
and credited in the advisory unless you prefer otherwise.

## Supported versions

Only the latest release receives security fixes.

## Scope

In scope: authorization bypass (role, allowed users, topic allow-list), publishing to a
topic outside the allow-list, secret leakage (broker password, payloads with
`logPayload` off), and anything that lets a caller reach the broker directly.

Out of scope: weaknesses of the broker itself, or deployments that skip the broker ACL
the README asks for.
