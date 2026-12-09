# Contributing

Thanks for your interest. Bug reports, fixes and small improvements are welcome.

## Before you start

The plugin is deliberately narrow: one MQTT publish per explicit HTTP POST, nothing else.
Subscribing, querying, retries, offline queues, MQTT v5 and payload validation are
**out of scope** (see the [spec](MQTT%20Publish%20Data%20Source%20—%20Spec.md)). For
anything beyond a bug fix, please open an issue first so we can agree on the approach.

## Workflow

1. Fork, then branch off `main`.
2. `make hooks` once to enable the lint hooks.
3. Make your change with tests. `make test` must pass; run `make test-integration`
   (needs Docker) if you touch the MQTT client or publish path.
4. Open a pull request against `main`. CI must be green before merge; PRs are
   squash-merged, so the PR title becomes the commit message.

See [TESTING.md](TESTING.md) for the full test setup.

## Conventions

- English everywhere: code, logs, error messages, UI labels, docs.
- Go: `golangci-lint` clean, tests run with `-race`. TypeScript: `npm run lint` and
  `npm run typecheck` clean.
- User-visible changes get a line in [CHANGELOG.md](CHANGELOG.md).

## Dependencies

Dependabot opens one batched PR per ecosystem each week (npm, Go, GitHub Actions).
Minor and patch updates merge automatically once CI is green. npm major versions are
ignored. Bring the Grafana toolchain (TypeScript, eslint, webpack, `.config/`) up a major
by hand with `npx @grafana/create-plugin@latest update`, then `make test`. Major updates
of GitHub Actions arrive as PRs and need a manual review.

By contributing you agree that your contribution is licensed under Apache-2.0.
