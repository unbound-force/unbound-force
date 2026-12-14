---
topic: change-records
tier: draft
compiled_at: 2026-12-14T09:20:40Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - change-records-20261107T160714-jay-flowers
  - change-records-20261108T213318-jay-flowers
  - change-records-20261108T224017-jay-flowers
  - change-records-20261108T224024-jay-flowers
  - change-records-20261108T224031-jay-flowers
---

# change-records

## Attribute shared-file deltas explicitly

When multiple entries in a PR cover changes to the same file, give each entry its own scoped DE-004 line delta and verify that the figures sum to the file’s actual numstat, or have one entry explicitly claim the total. [change-records-20261107T160714-jay-flowers] In unbound-force PR #958, the instruction-lint CHANGELOG entry reported `AGENTS.md +7/-2`, but the file’s actual diff was +13/-4; the companion Fixed entry described the security stack-pin update without accounting for its +6/-2 documentation delta. [change-records-20261107T160714-jay-flowers]

## Update the record when review fixes change shipped behavior

When a review fix adds a lint rule or otherwise changes user-visible gate behavior, update the proposal’s What Changes section, `tasks.md` with the round marker, and the CHANGELOG entry in the same commit; also update the spec delta if the behavior changes a requirement. [change-records-20261108T213318-jay-flowers] PR #959 recorded its other round-2 hardening changes but omitted `IL-043`, the new error-severity rule for unclosed fences, leaving the rule invisible to change-record audits and unexpected for adopters running the linter directly. [change-records-20261108T213318-jay-flowers]

## Measure against the final diff

Before merging a PR that publishes DE-004 line or token deltas, or updating its retrospective record, rerun `.uf/scripts/instruction-lint --json --base origin/main --changed` at the final head and paste the resulting delta rows into the record. [change-records-20261108T224017-jay-flowers, change-records-20261108T224024-jay-flowers] Use the merge base the PR will actually merge through: a rebase can change the baseline, and later fix rounds can change the final count even for a new file. [change-records-20261108T224017-jay-flowers, change-records-20261108T224024-jay-flowers]

In PR #959, the records listed 246 lines for the new divisor-determinism file, but it shipped with 263; they also disagreed on whether divisor-linguist went from 236 lines to 203 or 202, while the final raw diff showed 262 to 230 (+26/-58). [change-records-20261108T224017-jay-flowers, change-records-20261108T224024-jay-flowers]

Name the measurement tool or counting method alongside each published delta, especially if it differs from raw diff counts—for example, if it excludes blank lines—so reviewers can reconcile the record with the linter’s `delta.totals` check. [change-records-20261108T224031-jay-flowers] Verify the proposal and task list’s documentation claims against the final diff as well: PR #959 claimed an `AGENTS.md` agent-count edit that no commit carried. [change-records-20261108T224017-jay-flowers]
