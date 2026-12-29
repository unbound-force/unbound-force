# Contract: Review Action v2 Isolation (FR-022, #1707)

**Status**: Phase 2 contract — blocks `council-review-action`'s presence in the v2 leg until it lands.
**Version**: 1

## Producer

`council-review-action/{action.yml,scripts/,test/,docs/security-risks.md}` — single fused artifact.

## What It Replaces

`opencode run --pure` does not exist on v2 (spike R6: "gone"). The replacement is two-layer:

1. **Isolation by absence** — the action runs from a sanitized copy of the PR tree with its `.opencode/` removed, Divisor agents copied in, and invocation via `opencode --server` (+ sanitized config).
2. **Deny-by-default v2 permissions** — wildcard `deny`, explicit allow for `read`/`glob`/`grep` only, delivered via `OPENCODE_CONFIG_CONTENT` (since `OPENCODE_PERMISSION` is inert on v2, R7).

Layers are produced from one fused, versioned artifact so they cannot drift (versioned provenance: action input `v` mapping to the artifact's checksum is tested).

## Security Properties

- `external_directory` allow-by-default compensated by deny (R7).
- Tool-surface assertion: upstream tool additions that bypass the `read`/`glob`/`grep` allow list fail the suite.
- Hostile-repo fixture canary: a PR carrying a poisoned `tool-inventory.ts` that would grant `write` must be denied; the canary suite asserts `write` is never in the allow list when the PR tree is hostile.
- Permission errors fail closed; path handling is careful (no glob escape).

## Cost Contract

- Read-only reviewer during dual: `comments` only, no inline fix application (accepted cost per FR-022).
- Each new allow-list entry requires a test.
- Per-mode sanitization is one code path (no per-mode branching that would let one mode ship the wrong deny set).
- PR-tree duplication cost in CI accepted (measured).

## Acceptance

- Hostile-repo canary green + tool-surface assertion green.
- `docs/security-risks.md` Layer 2 table gains the v2 rows when #1707 lands.
- Until this contract lands, the action is not in the v2 leg (FR-017) and stays v1-pinned — verified by `ci_local.yml`'s job matrix.

