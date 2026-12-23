<!-- [P] marks parallel-eligible tasks -->

## 1. Verification (read-only)

- [ ] 1.1 Read the persistence gate in
      `.opencode/plugins/review-dispatch/index.ts` (`persisted` flag,
      temp-then-rename, `!outcome.persisted` branch,
      `restorePriorRunFile`) and quote line numbers in the closure
      comment.
- [ ] 1.2 Run `npx vitest run test/dispatch-recovery.test.ts -t "cannot be persisted"`
      from `.opencode/`; confirm the DR-FR-002 test passes at HEAD.
- [ ] 1.3 Confirm the whole `dispatch-recovery.test.ts` suite passes
      (guards against sibling regressions).
- [ ] 1.4 Confirm no mirror drift:
      `internal/scaffold/assets/opencode/plugins/review-dispatch/index.ts`
      matches the embedded plugin (drift test exists).

## 2. Closure

- [ ] 2.1 If 1.1–1.4 all pass: comment on #771 with the evidence
      (gate location, test name, run result, PR #776) and close the
      issue as fixed-by-#776. No code changes.
- [ ] 2.2 If any step fails: fix the gap in this change and extend
      `dispatch-recovery.test.ts` with the missing case; then close
      #771 referencing this change.
