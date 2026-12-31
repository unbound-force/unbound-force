<!-- change: audit-speckit-testreview-dispatch-docs
     originating_issue: 756 -->

## Context

`fix-triage-issue-dispatch-docs` corrected the dispatch data-flow in
four commands; `speckit.testreview` escaped that pass. The check is
mechanical: grep every reference to the dispatch tools in the command
and verify each against the tools' actual output contracts (verified
at `.opencode/plugins/review-dispatch/index.ts`).

## Design decisions

- **D1 — audit before edit.** List every dispatch-tool reference in
  the command first; correct each only where it contradicts the
  contract; leave correct prose untouched. Drift risk (false edits
  in an already-correct file) is the real risk of this change, not
  missing a defect.
- **D2 — mirror stays byte-identical.** If the command exists in
  `internal/scaffold/assets/opencode/commands/`, apply identical edits
  and run the drift/pinning tests.
- **D3 — no semantic upgrades.** This is an audit, not a rewrite:
  fix only contradictions, and record intentionally-divergent prose
  (if any exists) inline rather than unify it silently.
