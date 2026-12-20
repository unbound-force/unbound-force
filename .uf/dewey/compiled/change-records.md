---
topic: change-records
tier: draft
compiled_at: 2026-12-20T20:14:24Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - change-records-20261107T160714-jay-flowers
  - change-records-20261108T213318-jay-flowers
  - change-records-20261108T224017-jay-flowers
  - change-records-20261108T224024-jay-flowers
  - change-records-20261108T224031-jay-flowers
  - determinism-20261115T113733-jay-flowers
  - determinism-20261115T121622-jay-flowers
  - determinism-20261115T181343-jay-flowers
  - determinism-20261125T063656-jay-flowers
  - issue-triage-20261101T234037-jay-flowers
---

# change-records

## Attribute shared-file deltas explicitly

When multiple entries in a PR cover changes to the same file, give each entry its own scoped DE-004 line delta and verify that the figures sum to the file’s actual numstat, or have one entry explicitly claim the total. [change-records-20261107T160714-jay-flowers] In unbound-force PR #958, the instruction-lint CHANGELOG entry reported `AGENTS.md +7/-2`, but the file’s actual diff was +13/-4; the companion Fixed entry described the security stack-pin update without accounting for its +6/-2 documentation delta. [change-records-20261107T160714-jay-flowers]

DE-004 measures line and token changes per instruction file, not per change theme; a proposal’s Principle VI claim about measurable thresholds or token margins does not account for edits to command, agent, or skill prose. [determinism-20261115T113733-jay-flowers, determinism-20261115T121622-jay-flowers]

## Update the record when review fixes change shipped behavior

When a review fix adds a lint rule or otherwise changes user-visible gate behavior, update the proposal’s What Changes section, `tasks.md` with the round marker, and the CHANGELOG entry in the same commit; also update the spec delta if the behavior changes a requirement. [change-records-20261108T213318-jay-flowers] PR #959 recorded its other round-2 hardening changes but omitted `IL-043`, the new error-severity rule for unclosed fences, leaving the rule invisible to change-record audits and unexpected for adopters running the linter directly. [change-records-20261108T213318-jay-flowers]

If a review fix edits an instruction file after the change record was written, regenerate the DE-004 evidence and refresh the record with the new delta rows. [determinism-20261115T113733-jay-flowers, determinism-20261125T063656-jay-flowers]

## Measure against the final diff

Before merging a PR that publishes DE-004 line or token deltas, or updating its retrospective record, rerun `.uf/scripts/instruction-lint --json --base origin/main --changed` at the final head and paste the resulting delta rows into the record. [change-records-20261108T224017-jay-flowers, change-records-20261108T224024-jay-flowers] Use the merge base the PR will actually merge through: a rebase can change the baseline, and later fix rounds can change the final count even for a new file. [change-records-20261108T224017-jay-flowers, change-records-20261108T224024-jay-flowers]

In PR #959, the records listed 246 lines for the new divisor-determinism file, but it shipped with 263; they also disagreed on whether divisor-linguist went from 236 lines to 203 or 202, while the final raw diff showed 262 to 230 (+26/-58). [change-records-20261108T224017-jay-flowers, change-records-20261108T224024-jay-flowers]

Name the measurement tool or counting method alongside each published delta, especially if it differs from raw diff counts—for example, if it excludes blank lines—so reviewers can reconcile the record with the linter’s `delta.totals` check. [change-records-20261108T224031-jay-flowers] Verify the proposal and task list’s documentation claims against the final diff as well: PR #959 claimed an `AGENTS.md` agent-count edit that no commit carried. [change-records-20261108T224017-jay-flowers]

Run `.uf/scripts/instruction-lint --json --base <base> --changed` and use its `delta` block as the source of truth: it reports per-file base-to-head counts for lines, tokens, and loadTokens, along with totals. [determinism-20261115T113733-jay-flowers, determinism-20261115T181343-jay-flowers] Whenever `delta.files` is non-empty, paste the relevant rows into the proposal’s Impact section or the CHANGELOG entry, and use `delta.totals` rather than hand-counting. [determinism-20261115T113733-jay-flowers, determinism-20261115T121622-jay-flowers] Pasting the block into the PR description is also a low-effort way to supply evidence that the reviewing Determinist can reproduce. [determinism-20261115T181343-jay-flowers] In unbound-force PR #1100, the PR body’s `+6 lines, +78 tokens, +78 loadTokens` row for `.opencode/commands/uf.run-pipeline-plan.md` matched the linter verbatim and resolved the prior council’s DE-004 MEDIUM finding, filed as #1114. [determinism-20261115T181343-jay-flowers]

Immediately before finalizing the PR, cross-check raw line-delta claims with `git diff --numstat base..head`; additions minus deletions verifies the net change independently of the recorded base counts. [determinism-20261125T063656-jay-flowers] In unbound-force PR #1211, the CHANGELOG still reported 599→634, 1309→1349, and 1487→1538 after a DE-003 fix grew the files, even though an earlier review had already measured head counts of 637, 1353, and 1543. [determinism-20261125T063656-jay-flowers] The final numstat showed +47/−5, +54/−9, and +63/−5, giving net changes of +42, +45, and +58 and final head counts of 641, 1354, and 1545. [determinism-20261125T063656-jay-flowers]

## Triage census drift as one correction

A census-drift report can be classified as VALID / bug / objective without repository access when it names specific files and line numbers and gives conflicting counts that can be checked against canonical label locations. [issue-triage-20261101T234037-jay-flowers] Unbound-force issue #823 cited an internal 14-versus-15 discrepancy in `golden-output-shape.test.ts` and a count of 47 in `metrics.md` versus 48 in the golden header. [issue-triage-20261101T234037-jay-flowers] To verify the report, grep for site labels such as `uf.*.md:<line>` across `golden-output-shape.test.ts`, `dispatch-review-runs.test.ts`, and the `metrics.md` registry, then recount against the command files as the source of truth. [issue-triage-20261101T234037-jay-flowers] Cross-check the report’s provenance before issuing a verdict: for issue #823, the validated seam-verification article’s Open gaps list independently documented the residual count drift. [issue-triage-20261101T234037-jay-flowers] Return a null split recommendation: every label location must agree in the same commit, so splitting the correction across issues or commits would reproduce the drift. [issue-triage-20261101T234037-jay-flowers]
