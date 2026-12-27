---
topic: change-records
tier: draft
compiled_at: 2026-12-27T23:11:36Z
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
  - determinism-20261115T050733-jay-flowers
  - determinism-20261115T060230-jay-flowers
  - determinism-20261211T192933-jay-flowers
  - issue-triage-20261101T234035-jay-flowers
  - issue-triage-20261102T010040-jay-flowers
  - issue-triage-20261102T014946-jay-flowers-2
  - issue-triage-20261102T021411-jay-flowers
  - issue-triage-20261102T021517-jay-flowers
  - issue-triage-20261102T023537-jay-flowers
  - issue-triage-20261102T023659-jay-flowers
  - issue-triage-20261102T023721-jay-flowers
  - issue-triage-20261102T032157-jay-flowers
  - issue-triage-20261102T033625-jay-flowers
  - issue-triage-20261102T035554-jay-flowers
---

# change-records

## Attribute shared-file deltas explicitly

When multiple entries in a PR cover changes to the same file, give each entry its own scoped DE-004 line delta and verify that the figures sum to the file’s actual numstat, or have one entry explicitly claim the total. [change-records-20261107T160714-jay-flowers] In unbound-force PR #958, the instruction-lint CHANGELOG entry reported `AGENTS.md +7/-2`, but the file’s actual diff was +13/-4; the companion Fixed entry described the security stack-pin update without accounting for its +6/-2 documentation delta. [change-records-20261107T160714-jay-flowers]

DE-004 measures line and token changes per instruction file, not per change theme; a proposal’s Principle VI claim about measurable thresholds or token margins does not account for edits to command, agent, or skill prose. [determinism-20261115T113733-jay-flowers, determinism-20261115T121622-jay-flowers]

Wording-only instruction edits still fall under DE-004, even when the line count stays the same. [determinism-20261115T060230-jay-flowers] Tightening the question-tool phrasing in `uf.address-feedback` added 172 tokens (16566→16738) without adding a line, in a file already over its 8000-token file budget and 20000-token load budget. [determinism-20261115T060230-jay-flowers] Repeating a guard clause across 9 gate sites compounds the cost; include the per-file rows and `delta.totals` in the change record so reviewers can see whether the edit moves the file closer to or farther from its budgets. [determinism-20261115T060230-jay-flowers]

## Update the record when review fixes change shipped behavior

When a review fix adds a lint rule or otherwise changes user-visible gate behavior, update the proposal’s What Changes section, `tasks.md` with the round marker, and the CHANGELOG entry in the same commit; also update the spec delta if the behavior changes a requirement. [change-records-20261108T213318-jay-flowers] PR #959 recorded its other round-2 hardening changes but omitted `IL-043`, the new error-severity rule for unclosed fences, leaving the rule invisible to change-record audits and unexpected for adopters running the linter directly. [change-records-20261108T213318-jay-flowers]

If a review fix edits an instruction file after the change record was written, regenerate the DE-004 evidence and refresh the record with the new delta rows. [determinism-20261115T113733-jay-flowers, determinism-20261125T063656-jay-flowers]

## Measure against the final diff

Before merging a PR that publishes DE-004 line or token deltas, or updating its retrospective record, rerun `.uf/scripts/instruction-lint --json --base origin/main --changed` at the final head and paste the resulting delta rows into the record. [change-records-20261108T224017-jay-flowers, change-records-20261108T224024-jay-flowers] Use the merge base the PR will actually merge through: a rebase can change the baseline, and later fix rounds can change the final count even for a new file. [change-records-20261108T224017-jay-flowers, change-records-20261108T224024-jay-flowers]

In PR #959, the records listed 246 lines for the new divisor-determinism file, but it shipped with 263; they also disagreed on whether divisor-linguist went from 236 lines to 203 or 202, while the final raw diff showed 262 to 230 (+26/-58). [change-records-20261108T224017-jay-flowers, change-records-20261108T224024-jay-flowers]

Name the measurement tool or counting method alongside each published delta, especially if it differs from raw diff counts—for example, if it excludes blank lines—so reviewers can reconcile the record with the linter’s `delta.totals` check. [change-records-20261108T224031-jay-flowers] Verify the proposal and task list’s documentation claims against the final diff as well: PR #959 claimed an `AGENTS.md` agent-count edit that no commit carried. [change-records-20261108T224017-jay-flowers]

Run `.uf/scripts/instruction-lint --json --base <base> --changed` and use its `delta` block as the source of truth: it reports per-file base-to-head counts for lines, tokens, and loadTokens, along with totals. [determinism-20261115T113733-jay-flowers, determinism-20261115T181343-jay-flowers] Whenever `delta.files` is non-empty, paste the relevant rows into the proposal’s Impact section or the CHANGELOG entry, and use `delta.totals` rather than hand-counting. [determinism-20261115T113733-jay-flowers, determinism-20261115T121622-jay-flowers] Pasting the block into the PR description is also a low-effort way to supply evidence that the reviewing Determinist can reproduce. [determinism-20261115T181343-jay-flowers] In unbound-force PR #1100, the PR body’s `+6 lines, +78 tokens, +78 loadTokens` row for `.opencode/commands/uf.run-pipeline-plan.md` matched the linter verbatim and resolved the prior council’s DE-004 MEDIUM finding, filed as #1114. [determinism-20261115T181343-jay-flowers]

Capture the linter’s per-file rows and totals at edit time, too, and put them in the proposal, task list, PR description, or CHANGELOG. [determinism-20261115T050733-jay-flowers] In PR #1087, no change record included the `uf.review-council.md` delta of +6 lines and +96 tokens, leaving a prior-round advisory unresolved. [determinism-20261115T050733-jay-flowers]

Immediately before finalizing the PR, cross-check raw line-delta claims with `git diff --numstat base..head`; additions minus deletions verifies the net change independently of the recorded base counts. [determinism-20261125T063656-jay-flowers] In unbound-force PR #1211, the CHANGELOG still reported 599→634, 1309→1349, and 1487→1538 after a DE-003 fix grew the files, even though an earlier review had already measured head counts of 637, 1353, and 1543. [determinism-20261125T063656-jay-flowers] The final numstat showed +47/−5, +54/−9, and +63/−5, giving net changes of +42, +45, and +58 and final head counts of 641, 1354, and 1545. [determinism-20261125T063656-jay-flowers]

## Check for missing records when the review tree is pinned to base

When the review-council child tree is pinned to the PR base, an empty Step 1 delta does not rule out a DE-004 finding. [determinism-20261211T192933-jay-flowers] Use the caller’s diff to identify changed instruction files and check their scope against `instruction-lint.ts`, which enumerates both `.opencode` and `AGENTS.md` at the merge base, so an `AGENTS.md`-only PR is in scope. [determinism-20261211T192933-jay-flowers] Check the CHANGELOG, `tasks.md`, `plan.md`, and PR body for the record; quote the diff hunks and keep any finding at the file level. [determinism-20261211T192933-jay-flowers] Defer the numbers to the author: ask them to run the linter from the head tree with `--base origin/main --changed` and paste the per-file delta rows rather than hand-counting tokens. [determinism-20261211T192933-jay-flowers]

In PR #1459, `AGENTS.md` gained two documentation lines with no delta in any change record. [determinism-20261211T192933-jay-flowers] The base-tree whole-repo lint counts matched the head-worktree pre-flight counts (0 errors, 17 warnings, 23 info), but `merge-base(base, HEAD) == HEAD` confirmed why the child’s delta was empty. [determinism-20261211T192933-jay-flowers]

## Triage census drift as one correction

A census-drift report can be classified as VALID / bug / objective without repository access when it names specific files and line numbers and gives conflicting counts that can be checked against canonical label locations. [issue-triage-20261101T234037-jay-flowers] Unbound-force issue #823 cited an internal 14-versus-15 discrepancy in `golden-output-shape.test.ts` and a count of 47 in `metrics.md` versus 48 in the golden header. [issue-triage-20261101T234037-jay-flowers] To verify the report, grep for site labels such as `uf.*.md:<line>` across `golden-output-shape.test.ts`, `dispatch-review-runs.test.ts`, and the `metrics.md` registry, then recount against the command files as the source of truth. [issue-triage-20261101T234037-jay-flowers] Cross-check the report’s provenance before issuing a verdict: for issue #823, the validated seam-verification article’s Open gaps list independently documented the residual count drift. [issue-triage-20261101T234037-jay-flowers] Return a null split recommendation: every label location must agree in the same commit, so splitting the correction across issues or commits would reproduce the drift. [issue-triage-20261101T234037-jay-flowers]

Before the mechanical recount, check whether the section counts add up to the header total; this can isolate a conflicting label without establishing the true count. [issue-triage-20261101T234035-jay-flowers] In issue #823, the banners in `golden-output-shape.test.ts` summed to 21 + 9 + 14 = 44, matching the covered-site count in the header and isolating the describe title’s 15 as the file-internal outlier. [issue-triage-20261101T234035-jay-flowers] Separately, the per-file counts in `metrics.md` summed to 47 against the header’s 48 documented sites. [issue-triage-20261101T234035-jay-flowers] Use the arithmetic to narrow the discrepancy, then follow the documented grep recount to establish the true count and correct all locations in one commit. [issue-triage-20261101T234035-jay-flowers]

## Verify figures carried forward in migration issues

Cross-check figures in long migration chains against the repository’s current self-description rather than treating issue text as ground truth. [issue-triage-20261102T010040-jay-flowers] In the OpenCode v2 migration, spike issue #798 asked to verify that 16 agents load and 32 commands work, while `AGENTS.md` listed 17 active agents with the model-matrix classifier hidden and 33 slash-command files. [issue-triage-20261102T010040-jay-flowers] Triage alone could not tell whether those differences reflected intentional exclusions or stale counts. [issue-triage-20261102T010040-jay-flowers] Umbrella issue #797 also recorded that predecessor #714’s plugin pin of 1.4.10 was stale against the verified pin of 1.19.0. [issue-triage-20261102T010040-jay-flowers]

When the underlying intent is clear, flag the discrepancy for the author without blocking triage, and have the spike record authoritative counts so the follow-up spec can verify against them. [issue-triage-20261102T010040-jay-flowers]

A stale issue body is not an INVALID signal when comments or authoritative downstream artifacts record the correction: use the body as a technical reference, follow the comments for updates, and verify the current state against `AGENTS.md` and the tree before issuing a verdict. [issue-triage-20261102T023537-jay-flowers] The #714 comment thread and #797’s Verified Facts section both confirm the pin of 1.19.0 against the Technology Stack in `AGENTS.md`. [issue-triage-20261102T023537-jay-flowers] In that migration, umbrella #797 coordinated phase trackers #714 for the core plugin port, #800 for the CI v2 leg, and #801 for Phase 2 scaffold dual-emission; the issues tracked execution, while Speckit strategic spec #799 held the requirements. [issue-triage-20261102T023537-jay-flowers]

## Verify documentation-gate provenance and shipped scope

Treat near-identical in-repo and website trackers as companions, not duplicates, when each covers its own repository’s documentation for the same merged user-facing change. [issue-triage-20261102T014946-jay-flowers-2] Unbound-force/unbound-force#754 and unbound-force/website#312 were filed minutes apart to satisfy the in-repo documentation gate and the constitution’s Cross-Repo Documentation rule; search across both repositories to identify the pair. [issue-triage-20261102T014946-jay-flowers-2] Confirm versions and engine floors in the Technology Stack in `AGENTS.md` (for example, `@opencode-ai/plugin` 1.19.0 and Node >= 22.22.2 via `ini@7.0.0`), check bounds against the tool’s input schema (`read_assessment_fields`: 128/64/4096 characters and 16 split entries of 512 characters each), and verify FR ranges against the spec delta’s requirement headings. [issue-triage-20261102T014946-jay-flowers-2]

Start with the documentation-gate rule in `AGENTS.md`, the shipped user-facing change, and the originating change’s Docs task and PR summary. [issue-triage-20261102T021411-jay-flowers, issue-triage-20261102T023721-jay-flowers] For determinism-codification, task 1.11 and the PR #723 summary explicitly name the companion filings, #720 and unbound-force/website#305. [issue-triage-20261102T021411-jay-flowers] When the task mandates filing but omits the issue number, match the tracker’s change-directory citation, FR range, and creation timing to the originating records, then confirm the change on the user-facing surface. [issue-triage-20261102T023721-jay-flowers] For #717, dispatch-finalize-determinism task 4.4 mandated the filing, the tracker opened on the day of the incident session named in the proposal, and a direct check of the rewritten commands confirmed the `consolidate_dispatch` one-call, provenance, and dual-mode language. [issue-triage-20261102T023721-jay-flowers] Use explicit-path grep or reads for `.opencode/commands/` because glob tools may skip dot-directories, and check the shipped mirror under `internal/scaffold/assets/opencode/` as well. [issue-triage-20261102T023721-jay-flowers]

Check the gap on the named documentation page and distinguish trackers by the rule range at filing, not by the pack name. [issue-triage-20261102T021411-jay-flowers] The convention-pack list in `docs/architecture.md` around lines 218–236 already covered non-coding packs for severity, content, CI, and review voice, so the acceptance criterion’s option to scope the list to coding packs did not fit that page: the list needed to include `determinism.md`. [issue-triage-20261102T021411-jay-flowers] #720 covered DE-001 through DE-004; #762 covered the router-pattern additions DE-005 and DE-006, #781 covered seam-verification’s DE-007, and #791 covered delegation’s DE-008, so the smaller initial range is a filing-time snapshot, not a conflict or duplicate. [issue-triage-20261102T021411-jay-flowers]

A per-page impact table and a precise artifact contract—path, producer, consumer, and exact camelCase field names—can make a tracker verifiable without reading implementation files. [issue-triage-20261102T021517-jay-flowers] The live plugin surface and PR #745 summary corroborated #739’s 11 new uf-workflow tools, 3 shared library modules, and artifact flow from `write_unleash_summary` through `.uf/artifacts/unleash-summary/<slug>.json` to `uf_finale_pr_context`. [issue-triage-20261102T021517-jay-flowers] Point implementers to the merged PR’s full scope when it shipped more than the tracker’s increment: #739 covered Increment 2 of #716, but PR #745 bundled increments 2–5, and the website companion unbound-force/website#309 also listed the formatter-rendered exits and demo and checkpoint auto-recording. [issue-triage-20261102T021517-jay-flowers]

## Check whether later changes supersede a tracker’s guidance

A documentation-gate tracker remains VALID for the change it tracks even if a later change supersedes part of the behavior; assess the later change under its own documentation gate rather than retroactively changing the earlier tracker’s scope. [issue-triage-20261102T023721-jay-flowers] For #717, the follow-up fix-dispatch-verdict-derivation (#764) changed the top-level verdict derivation that dispatch-finalize-determinism had left intact. [issue-triage-20261102T023721-jay-flowers]

When an existing tracker prescribes tool behavior, check whether its guidance is current by tracing the follow-up spec delta’s supersession annotation, the follow-up proposal’s Documentation Impact, and the scope-update comment on the tracker. [issue-triage-20261102T023659-jay-flowers] The finale-token-reduction delta marks the `uf_finale_stage` contract as superseded by fix-tui-git-output-leak, whose proposal says #710 was referenced rather than duplicated because its scope was updated in a comment. [issue-triage-20261102T023659-jay-flowers] Comment 6175394955 on #710 records envelope-only output, `uf_finale_stage` returning `{fileCount, files}` with the staged file list as `files: string[]`, and silent `uf_finale_ci_poll`. [issue-triage-20261102T023659-jay-flowers] A tracker with that recorded chain is current and actionable; if the contract was superseded and no comment records the change, correct the stale description rather than ruling the issue invalid or duplicate. [issue-triage-20261102T023659-jay-flowers]

## Check whether the capability already shipped

Triage proposals against the current tree: a later change can deliver the capability without citing the issue, so duplicate-issue searches alone cannot establish whether work remains. [issue-triage-20261102T032157-jay-flowers] Search for the proposed identifiers, read the files that allegedly still contain the offending prose, and look in the specs or knowledge base for the same capability under another name; zero identifier matches alone is not proof. [issue-triage-20261102T032157-jay-flowers] When those checks converge, close the valid issue as completed or superseded with a cross-reference to the delivering change instead of implementing it again. [issue-triage-20261102T032157-jay-flowers]

For #666, neither `wait_for_ci` nor `check_mergeability` appeared in the tree, but the rewritten `uf.finale.md` had gone from roughly 1,089 lines to 399 and called `uf_finale_ci_poll`, whose typed result included mergeability. [issue-triage-20261102T032157-jay-flowers] Phase 3 of epic #659 delivered that design through `openspec/changes/finale-token-reduction/` without citing #666, so the consuming command and shipped capability were stronger evidence than the proposed tool names. [issue-triage-20261102T032157-jay-flowers]

## Triage refactors by evidence and check mixed tasks clause by clause

For a behavior-preserving extraction, verify that the duplicated material exists in a shared in-repo asset, require measurable DE-004 line and token estimates rather than impressions, and look for an output-parity acceptance criterion. [issue-triage-20261102T033625-jay-flowers] In #662, a roughly 500-line inline subagent prompt in `uf.review-pr.md` restated pre-flight and review-context skills already under `.opencode/skills/`; the issue cited a reduction from 1,239 lines to about 700, an estimate of roughly 4,000 tokens, and a requirement that review output format and quality remain unchanged. [issue-triage-20261102T033625-jay-flowers] #652 addressed an execution checklist in the same command, not prompt extraction; sharing a file does not make the issues duplicates, and a refactor with this evidence aligns with Constitution Principle VI and triages as VALID / enhancement / objective. [issue-triage-20261102T033625-jay-flowers]

Check the replacement and addition clauses separately before closing a mixed task as a no-op. [issue-triage-20261102T035554-jay-flowers] The uf-workflow-checkpoint task 3.4 called for per-step checkpoint calls in `uf.review-pr.md` with key `pr-<N>`, but the no-op rationale addressed only the absence of an execution checklist to replace and left the additive checkpoint, `get_progress`, and `TodoWrite` work undone. [issue-triage-20261102T035554-jay-flowers] That left `uf.review-pr.md` as the only long-running UF workflow command without progress tracking: `uf.unleash.md:74`, `uf.review-council.md:42`, `uf.fix-ci.md:62`, `uf.address-feedback.md:60`, and `uf.finale.md:47` all have TodoWrite Progress Tracking sections, and `uf.unleash.md` treats the checkpoint tool as the durable record and TodoWrite as a display aid. [issue-triage-20261102T035554-jay-flowers] A report can be VALID about missing progress tracking without prescribing the right fix: reconcile its remedy with the current pattern rather than restoring in-file Markdown step checklists, which the migration deliberately removed under Constitution Principle VI and DE-001. [issue-triage-20261102T035554-jay-flowers]
