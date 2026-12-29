# Contract: Sandbox Version Matching + Image Pins (FR-021, #1180, containerfile#14)

**Status**: Phase 2 contract — enforced by `internal/sandbox/*` + `unbound-force/containerfile` image builds.
**Version**: 1

## Producer

`internal/sandbox/*` + `internal/doctor` (host major reporting) + `unbound-force/containerfile` (pinning PR 37 — `2.6.6`).

## Image Pins (unbound-force/containerfile)

- Image pins `opencode` at `2.6.6` (via exact `npm` version + `dist.integrity`) for both majors, publishes `:v1` and `:v2` tags with version labels per architecture, keeps `:latest` pointing at v1 until cutover.
- PR 37 (pinning) merges before any other change in that repo (until then every push rebuilds `:latest` with whatever `latest` npm tag resolves — today v2).
- Each pin change names version + `dist.integrity` + git head (same witness as FR-014), rollback is revert, CI + review approval.

## Sandbox Matching

- Default image tag is chosen from the host's `opencode --version` major sniff (`v1→:v1`, `v2→:v2`); explicit `--image` flag wins.
- Before connecting, compares host vs container `opencode --version`; on mismatch fails with both versions named (observable quality).
- Dual-period port: picks a free host port (`--port 0` handshake per R3) so two users on one host can run sandboxes concurrently.
- `uf doctor` reports host major + mapped image tag.

## Acceptance

- `uf sandbox` on a v1 host pulls `:v1`, on a v2 (`ocv2@mini2`) host pulls `:v2`; mismatch → hard fail naming both.
- Concurrent sandboxes on `mini2` (v1 user + `ocv2`) bind distinct ports, no collision.
- `containerfile` PR after 37: `latest` still v1, both arch labels correct, and a push does not rebuild `:latest` to v2.

