<!-- `originating_issue: 771` is set in .openspec.yaml so
     /uf.finale emits `Closes #771` in the PR body. -->

## Why

Issue #771 was filed (against the review-council iteration-2
advisory) describing `redispatch_failed_runs` reporting
`redispatched` even when the replacement run file was never
persisted: `executeDispatchRun` returned `runData` regardless of
persistence, and the prior run file had already been archived to
`superseded/`.

Verification at current `main` shows that defect is already
addressed: the write-temp-then-rename persistence path tracks a
`persisted` flag, and `redispatch_failed_runs` gates the
`redispatched` outcome on it ("Persistence gate (PR #776,
DR-FR-002)" in `.opencode/plugins/review-dispatch/index.ts`, ~line
9820), restoring the archived prior file on a failed replacement
write exactly as the throw path does — including the
operator-intervention-required path when restore also fails. The
behavior is pinned by test `reports an error outcome when the
replacement run file cannot be persisted` in
`.opencode/test/dispatch-recovery.test.ts` (~line 1377), which
passes at HEAD.

This change exists to do the honest bookkeeping: verify the fix
end-to-end, document the trace for the issue, and close #771 as
fixed-by-#776 rather than re-implement a gate that already exists.

## What Changes

1. **Verification pass**: read the persistence gate and the
   restoration path in `review-dispatch/index.ts` at HEAD; run
   `dispatch-recovery.test.ts` including the persistence-failure
   case (`npx vitest run test/dispatch-recovery.test.ts -t "cannot
   be persisted"`).
2. **Closure evidence**: record the verification in a comment on
   #771 naming commit/PR #776, the DR-FR-002 gate, and the passing
   test, and close the issue as fixed.
3. **No code changes** unless verification finds a gap; if a gap is
   found, record it and extend the test suite in this change.

## Impact

- `.opencode/plugins/review-dispatch/index.ts` (read-only audit)
- `.opencode/test/dispatch-recovery.test.ts` (read-only audit)
- `#771` (closure comment)
