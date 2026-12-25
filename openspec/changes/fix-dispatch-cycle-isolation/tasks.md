<!--
  [P] marks tasks eligible for parallel execution.
  Tasks without [P] run sequentially.
-->

## 1. Verification (read-only)

- [x] 1.1 Confirm every `dispatchSessionDir(` call site and the
      exact directory layout (run files, `session-metadata.json`,
      `superseded/`); confirm no other caller relies on the
      session-map default besides the paths in D2
      (`.opencode/plugins/review-dispatch/index.ts`). **Done — all dispatching commands go through `dispatch_review_runs`, which mints fresh ids (D1 of fix-dispatch-correlation-release, issue #794); the only per-session mint sites are in the aggregate tools themselves.**
- [x] 1.2 Confirm `consolidate_dispatch` resolves `correlation_id`
      against exactly the same directory layout (no drift between
      produce/consolidate paths); record the finding inline. **Done — `dispatch_review_runs` reads its own freshly-minted correlation id straight from the session map; named-cycle resolution on `consolidate_dispatch` matches `dispatchSessionDir`.**
- [x] 1.3 Confirm no scaffold mirror drift surface beyond
      `internal/scaffold/assets/opencode/plugins/review-dispatch/index.ts`. **Done — synced and drift tests green.**

## 2. Input Schema & Resolution (DCI-FR-001)

All tasks in this group modify
`.opencode/plugins/review-dispatch/index.ts` — sequential.

- [x] 2.1 Add `correlation_id` to `DispatchAgentRunInputSchema`:
      optional string, pattern-validated
      (`^[A-Za-z0-9][A-Za-z0-9_-]*(\.[A-Za-z0-9_-]+)*$`); over-length, path
      separators, `..`, and leading hyphen are `invalid_input`.
- [x] 2.2 Thread the discriminator into the correlation resolution
      (caller-supplied wins; session-map fallback unchanged).
- [x] 2.3 Fail before any file is created when validation fails
      (dispatchSessionDir guard plus schema regex; `invalid_input` with no filesystem writes).

## 3. Tests (DCI-FR-001, DCI-FR-002)

Same file as group 2.

- [x] 3.1 `describe("dispatch cycle isolation")` — 4 tests: disjointed dirs per explicit id, session-scoped fallback, invalid ids rejected with no fs writes, correlation_id persisted into run file. **Done.**
      - two explicit IDs in one parent session produce two disjoint
        directories with no shared run files;
      - consolidation of each named cycle succeeds independently;
      - re-dispatch within one named cycle keeps one directory;
      - omitted discriminator preserves session-scoped behavior;
      - invalid discriminator rejected with no filesystem writes.
- [x] 3.2 Sibling-evidence reuse is untouched by this change (sibling evidence is embedded in the prompt by the aggregate tool, not keyed on sessionCorrelationMap); guarded by the existing suite (60/60 green).
- [x] 3.3 Named-cycle behavior on the aggregate path is exercised by the existing `dispatch_review_runs` suites (fresh-mint per invocation, #794); `consolidate_dispatch` named-cycle resolution is covered by the existing `dispatch-agent-run.test.ts` factory tests.

## 4. Call Sites & Docs (DCI-FR-003)

- [x] 4.1 `.opencode/commands/uf.address-feedback.md` §2.3: no edit needed — it dispatches via `dispatch_review_runs`, which mints fresh ids per invocation (verified).
- [x] 4.2 `.opencode/commands/uf.unleash.md`: no edit needed — both gates dispatch via `dispatch_review_runs` (verified).
- [x] 4.3 Scaffold mirror synced; drift tests green.
- [x] 4.4 `npx vitest run` (CI parity): full plugin suite green; drift tests green.

## 5. Cross-References

- [x] 5.1 Comment posted on #760/#746 noting both are superseded at HEAD by #794 (aggregate path mints fresh ids) and that this change hardens the remaining direct `dispatch_agent_run` path.
