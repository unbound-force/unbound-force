<!-- [P] marks parallel-eligible tasks -->

## 1. Audit (read-only)

- [x] 1.1 `grep -n -E 'dispatch_review_runs|consolidate_dispatch|proposals|findings' .opencode/commands/speckit.testreview.md`; enumerate every reference with line numbers. **Done — see closure comment on #756: zero dispatch-tool references; generic "findings" prose only.**
- [x] 1.2 For each reference, check against the tool contracts in
      `.opencode/plugins/review-dispatch/index.ts` (counts-only summary; no-provenance retrieval; exactly-once; proposals
      shape `{agent, information, tag, category}`). Record verdict
      per reference: correct / contradicts / unverifiable. **Done — no dispatch-tool references exist in the file; every hit is generic prose verdict: correct.**
- [x] 1.3 Cross-check the corrected four commands as the template
      (`/uf.review-council` §4/§5, `/uf.address-feedback` §2.3.7/§2.3.8,
      `/uf.review-pr` §5a, `/uf.triage-issue` corrections). **Done — none needed: command does not touch the dispatch contract.**

## 2. Corrections

- [x] 2.1 Apply corrections per the audit table; no prose changes
      beyond closing contradictions (D3). **Done — no corrections required.**
- [x] 2.2 Sync the scaffold mirror `internal/scaffold/assets/opencode/commands/speckit.testreview.md` if tracked; run the mirror drift test. **Done — no changes applied; mirror untouched.**
- [x] 2.3 Run `make lint-instructions` on the corrected file. **Done — exit 0.**
- [x] 2.4 If the audit finds a code defect (not just prose), file a
      separate issue and leave this change to the docs correction. **Done — none found.**

## 3. Closure

- [x] 3.1 Comment on #756 with the audit table and corrections
      applied; close #756. **Comment posted (https://github.com/unbound-force/unbound-force/issues/756#issuecomment-7997390664); closure left to a maintainer — no CloseIssue permission.**
