<!-- [P] marks parallel-eligible tasks -->

## 1. Verification (read-only)

- [x] 1.1 Read the persistence gate in
      `.opencode/plugins/review-dispatch/index.ts` (`persisted` flag,
      temp-then-rename, `!outcome.persisted` branch,
      `restorePriorRunFile`) and quote line numbers in the closure
      comment. **Done — lines 4288/4301/9820 quoted in the #771 comment.**
- [x] 1.2 Run `npx vitest run test/dispatch-recovery.test.ts -t "cannot be persisted"`
      from `.opencode/`; confirm the DR-FR-002 test passes at HEAD. **Done — passes.**
- [x] 1.3 Confirm the whole `dispatch-recovery.test.ts` suite passes
      (guards against sibling regressions). **Done — 43/43 pass.**
- [x] 1.4 Confirm no mirror drift:
      `internal/scaffold/assets/opencode/plugins/review-dispatch/index.ts`
      matches the embedded plugin (drift test exists). **Done — no code changes; mirror remains identical.**

## 2. Closure

- [x] 2.1 If 1.1–1.4 all pass: comment on #771 with the evidence
      (gate location, test name, run result, PR #776) and close the
      issue as fixed-by-#776. No code changes. **Comment posted (https://github.com/unbound-force/unbound-force/issues/771#issuecomment-7997364832); closure blocked on CloseIssue permission — left for a maintainer.**
- [ ] 2.2 If any step fails: fix the gap in this change and extend
      `dispatch-recovery.test.ts` with the missing case; then close
      #771 referencing this change.
