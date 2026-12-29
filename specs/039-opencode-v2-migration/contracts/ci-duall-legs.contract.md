# Contract: CI Dual-Legs (FR-016 #800, FR-017 #1858, FR-004)

**Status**: Phase 1/4 contracts — per-PR additive legs, weekly model-call leg.
**Version**: 1

## Producer

`.github/workflows/{ci_local.yml,ci_checks.yml}` (+ `ci_eval_council.yml` for #1858) + `unbound-force/containerfile` (image pin surface).

## #800 — Per-PR v2 Leg (no model calls)

- Installs pinned v2 (`npm i -g @opencode/cli@<exact>` + integrity) + `npm install --no-package-lock` in `.opencode/` (parity — v2 does not auto-install, R2).
- Runs `make plugin-test` (both v1-path + v2-path fakes, 94% floor).
- Load probe: launches v2, confirms each ported plugin's full tool list is present (registration + reachability, not just registration) via `opencode` load (or `tool-inventory.ts` CLI), names pending plugins (`pending: <id> — expected`) rather than hiding them. Zero model calls.
- Lands before `uf-finale` port (FR-008). Only adds checks (FR-005).

## #1858 — Weekly Full Council on v2 (model calls)

- Runs on `main` weekly (+ `workflow_dispatch`), not per-PR.
- Real council against a small canned scenario (one `.eval/council` answer key), calls providers through the same dispatch matrix as prod.
- Asserts: finalized verdict + intact `provenance` (`head_sha`, `correlation_id`), `usage` (tokens/cost, read from assistant message per R7), `model-mismatch` (`expected` vs `actual` via `model:{ id, providerID, variant? }`), `finish:"error"` path where applicable, synthetic-parent guard.
- Fails when the council breaks on v2 (FR-017, SC-004). `council-review-action` out of this leg until #1707.

## Council Gating (FR-004)

Every migration PR: council approval (on v1) before merge; PRs touching council's own plugins/lib reviewed from stable checkout (`main` or latest release); new commit after approval requires a new approval; council break => revert to last good release; approval does not replace the v2 checks.

## Acceptance

- Both legs visible on a port PR; regression on either major fails CI (SC-003).
- v1 leg unchanged throughout dual (same `make plugin-test` suite).
- #1858 green on `main` as the SC-004 signal (verified externally; not a re-run of `#800`).

