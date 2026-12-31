<!-- `originating_issue: 760` is set in .openspec.yaml so
     /uf.finale emits `Closes #760` in the PR body.

     Also resolves #746 (address-feedback Tier 2 finalization), the
     same root cause; both issues are closed by this change. -->

## Why

A `/uf.unleash` session runs two review dispatches in one opencode
session — the spec-review dispatch and the code-review dispatch. Both
`dispatch_agent_run` invocations in that conversation share one
correlation ID because `sessionCorrelationMap` is keyed by parent
`sessionID` only (`.opencode/plugins/review-dispatch/index.ts` line
~571), and the correlation ID is the key for the dispatch session
directory (`.uf/artifacts/dispatch/<correlation_id>/`).

The second dispatch then overwrites the first dispatch's state:
`run-divisor-<agent>.json` run files are re-serialized for the same
agents, and `session-metadata.json` is replaced with the second
dispatch's plan/mode. `consolidate_dispatch` on the first dispatch
reads the now-stale directory and fails closed with "artifact commit
must equal the immutable reviewed head SHA" and "run … has no included
plan entry" (issue #760, observed 2026-10-19 with correlation
`8b645d7b`).

`consolidate_dispatch` with provenance fails deterministically, so the
spec-review gate cannot finalize in the same unleash session that ran
it — the documented behavior is INCONCLUSIVE with manual intervention.

The sister issue #746 is the same defect through a different caller:
`/uf.address-feedback` mandates one dispatch + consolidation per Tier 2
feedback item within a single conversation. All items share that
conversation's correlation ID, so items 2+ silently co-mingle with item
1 (before the recovery change's "replace-with-latest" metadata fix, the
metadata was even first-write-only — now it is correctly overwritten,
but the run files still co-mingle and the first item's consolidation
breaks identically). Both contracts cannot hold today; the tool
contract is missing a cycle discriminator.

## What Changes

1. **Optional `correlation_id` input on `dispatch_agent_run`**: a
   caller-supplied cycle discriminator (e.g.
   `"spec-review"`, `"code-review"`, `"address-feedback-item-3"`),
   validated against a strict pattern (printable ASCII, 8–128 chars,
   `[A-Za-z0-9._-]` only) and used verbatim as the dispatch session
   directory key — the same key `consolidate_dispatch` already takes.
   When omitted, the existing session-scoped behavior is preserved
   unchanged.
2. **Cycle isolation**: with the discriminator supplied, each dispatch
   writes its own run files and `session-metadata.json`; two dispatches
   in the same parent conversation never see each other's state.
3. **Callers pass discriminators**:
   `/uf.unleash` (spec-review vs code-review dispatches), and
   `/uf.address-feedback` §2.3 (per Tier 2 item, e.g.
   `"address-feedback-<n>"`), so each mandated dispatch/consolidation
   pair finalizes independently.
4. **No `consolidate_dispatch` change** — named-cycle resolution is
   already the tool's contract; only the producer needed the
   discriminator.
5. **Scaffold mirror sync** and tests covering two dispatches in one
   session with distinct discriminators finalizing independently.

## Impact

- `.opencode/plugins/review-dispatch/index.ts` (input schema,
  correlation resolution, directory-key validation)
- `internal/scaffold/assets/opencode/plugins/review-dispatch/index.ts`
  (byte-identical mirror, drift-tested)
- `.opencode/commands/uf.unleash.md`,
  `.opencode/commands/uf.address-feedback.md` (call-site discriminators)
- `.opencode/test/review-dispatch.test.ts` + dispatch-related suites
  (new isolation coverage)
