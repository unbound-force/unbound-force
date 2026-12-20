---
topic: instruction-lint
tier: draft
compiled_at: 2026-12-20T20:28:59Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - instruction-lint-20261106T202500-jay-flowers
  - instruction-lint-20261107T160731-jay-flowers
  - instruction-lint-20261107T202322-jay-flowers
  - instruction-lint-20261108T180831-jay-flowers
  - instruction-lint-20261109T194243-jay-flowers
  - instruction-lint-20261109T202730-jay-flowers
  - instruction-lint-20261109T212618-jay-flowers
  - instruction-lint-20261109T212626-jay-flowers
  - instruction-lint-20261110T195033-jay-flowers
  - instruction-lint-20261114T235820-jay-flowers
  - instruction-lint-20261116T092005-jay-flowers
  - instruction-lint-20261116T093552-jay-flowers
  - determinism-20261109T135504-jay-flowers
  - determinism-20261115T050733-jay-flowers
  - determinism-20261116T014852-jay-flowers
  - determinism-20261206T231336-jay-flowers
  - determinism-20261211T192933-jay-flowers
  - determinism-20261215T142555-jay-flowers
  - determinism-20261215T205558-jay-flowers
  - instruction-lint-20261116T154114-jay-flowers
  - instruction-lint-20261215T205600-jay-flowers
  - instruction-quality-20261110T202834-jay-flowers
  - instruction-quality-20261110T212419-jay-flowers
  - instruction-quality-20261204T152951-jay-flowers
  - instruction-quality-20261207T034711-jay-flowers
  - instruction-quality-20261214T205131-jay-flowers
  - issue-triage-20261101T234035-jay-flowers
  - issue-triage-20261102T031649-jay-flowers
  - preflight-20261107T202324-jay-flowers
  - review-dispatch-20261116T110418-jay-flowers
  - review-scope-20261115T003411-jay-flowers
---

# instruction-lint

## Scope, attribution, and review evidence

Use `.uf/scripts/instruction-lint --json --base <merge-base> --changed` for change-scoped evidence, and inspect both `delta.files` and the findings before attributing anything to a PR. [instruction-lint-20261109T194243-jay-flowers, instruction-lint-20261110T195033-jay-flowers]

For Linguist review, instruction files are Markdown prose in the paths listed in the instruction-files table: `.opencode/agents/*.md`, `.opencode/commands/*.md`, `.opencode/skills/*/SKILL.md`, `.opencode/uf/packs/*.md`, `AGENTS.md`, and `internal/scaffold/assets/opencode/**/*.md`. [review-scope-20261115T003411-jay-flowers] In Code Review Mode, package manifests are not instruction files even under the canonical or scaffold instruction directories, and `openspec/changes/**` artifacts belong to Spec Review Mode. [instruction-quality-20261110T202834-jay-flowers, instruction-quality-20261204T152951-jay-flowers] When a dependency-pin PR changes no instruction files, skip instruction lint and instruction-quality checks, approve with no findings, and leave unrelated whole-repo warnings unreported; PR #1397 is an example. [instruction-quality-20261204T152951-jay-flowers] If such a PR also changes a CI workflow-table row in `AGENTS.md`, verify the referenced job names in `.github/workflows/` rather than reviewing the dependency manifests as instructions. [instruction-quality-20261110T202834-jay-flowers] In Spec Review Mode, a proposal limited to TypeScript tool code and its mirrors, tests, eval fixtures, and the changelog likewise gets a no-findings Linguist approval; tool code belongs to the Determinist, Architect, and Tester, and spec-artifact structure belongs to the Determinist's planned-deltas checklist. [review-scope-20261115T003411-jay-flowers]

For pin-only or spec-artifact PRs with neither instruction changes nor tool-code changes under `.opencode/lib` or `.opencode/plugins`, the DE-001..DE-008 review surface is empty. [determinism-20261109T135504-jay-flowers] Verify that on the intended tree: `.uf/scripts/instruction-lint --json --base <merge-base-sha> --changed` should return empty `delta.files` and no IL-040/041/042 hints, and `node .opencode/lib/tool-inventory.ts --seams --base <merge-base-sha> --json` should return an empty `seams` array. [determinism-20261109T135504-jay-flowers] Those results support both a zero-findings Determinist approval and a proposal's Constitution Principle VI claim of “N/A — no instruction text changes.” [determinism-20261109T135504-jay-flowers]

Treat the pre-flight row as an advisory summary, not as the changed-file record: a merge-base fallback against a non-ancestor base can surface repo-wide debt, and the summary can also incorrectly place warnings outside the diff. [instruction-lint-20261109T194243-jay-flowers, instruction-lint-20261110T195033-jay-flowers] On PR #1000, `.uf/scripts/instruction-lint --json --base main --changed` returned empty `delta.files` and `findings` for six documentation files outside `.opencode/`, while the unscoped advisory run reported 1 error, 31 warnings, and 24 informational findings across the repository’s 90 instruction files. [instruction-lint-20261109T194243-jay-flowers] In the `opsx/full-lesson-proposals` review, pre-flight placed all 16 warnings outside the branch diff, but the scoped run found IL-030/IL-031 token-budget warnings in both changed command files. [instruction-lint-20261110T195033-jay-flowers]

An exit status of zero and an empty `delta.files` are not evidence of cleanliness when the caller’s diff manifest names changed instruction files: the Divisor Linguist checkout may be pinned to the PR base, with the head commit absent from the local object store. [instruction-lint-20261109T202730-jay-flowers, instruction-lint-20261116T093552-jay-flowers] Disclose the missing lint coverage in the review summary, check instruction clarity directly in the manifest chunks retrieved through `read_diff_chunk`, and cross-check tool contracts against the plugin source. [instruction-lint-20261109T202730-jay-flowers, instruction-lint-20261116T093552-jay-flowers] Derive review anchors from the new-side hunk start and added-line offsets rather than from the on-disk base version. [instruction-lint-20261116T093552-jay-flowers]

Both scoped evidence commands inspect the session working tree, not the frozen PR head; if the tree is at the merge base, both can succeed with empty `delta.files` and `seams` even when the manifest shows changes. [determinism-20261206T231336-jay-flowers, determinism-20261215T142555-jay-flowers, determinism-20261215T205558-jay-flowers, review-dispatch-20261116T110418-jay-flowers] In PR-mode dispatch the parent can release the `.uf/review-head/` worktree after pre-flight and before reviewers run; on PR #1403, the two empty outputs contradicted a manifest showing `AGENTS.md` at +14 lines. [determinism-20261206T231336-jay-flowers, determinism-20261215T142555-jay-flowers] A checkout on `main` can instead yield a nonempty but unrelated result: on PR #1534 round 4, `uf.run-pipeline-plan.md` was missing from the delta and findings covered seven unrelated commands. [instruction-lint-20261215T205600-jay-flowers] Before trusting the scope, check the checkout against the frozen head SHA with `git status` and compare an on-disk changed file with its manifest hunk. [instruction-lint-20261215T205600-jay-flowers, determinism-20261206T231336-jay-flowers] If the tree is wrong, use the manifest as the changed-file record, disclose the limitation, and use whole-repo pre-flight lint run at the PR head as corroboration, reporting only findings supported by the caller's diff. [determinism-20261206T231336-jay-flowers, instruction-lint-20261215T205600-jay-flowers]

When possible, prepare the head worktree again with `review_head_root prepare` using the frozen base and head SHAs, then run the evidence commands and read head files from the returned root. [determinism-20261215T142555-jay-flowers, determinism-20261215T205558-jay-flowers] Tool inventory is dependency-free and can verify seams and owner lookups there, but a fresh worktree lacks `.opencode/node_modules`; in the dispatched environment, prefix-glob Bash allowlists can block the environment-prefixed `UF_PREFLIGHT_PROJECT_ROOT` override. [determinism-20261215T142555-jay-flowers, determinism-20261215T205558-jay-flowers] If lint fails there, report one LOW evidence-degradation finding, read the head instruction file in full for IL-040/041/042 and DE-004, use pre-flight lint as corroboration, and leave delta capture to the author at head. [determinism-20261215T142555-jay-flowers, determinism-20261215T205558-jay-flowers] If only the manifest is available, use `read_diff_chunk` for head-state changes and the on-disk copies of unchanged files for either state; for DE-007, inspect whether the change's own tests reference the tool. [review-dispatch-20261116T110418-jay-flowers]

Changed-file scope is not changed-line scope: `--base` with `--changed` can report whole-file IL-030/IL-031 findings at line 1 and IL-050 findings on paragraphs the diff did not touch. [instruction-lint-20261114T235820-jay-flowers, instruction-lint-20261116T092005-jay-flowers] Report a whole-file budget finding when changed lines grew the measured quantity, and distinguish a pre-existing overage from one the change worsened. [instruction-lint-20261114T235820-jay-flowers] For IL-050, compare the anchor with the diff hunks and check the counterpart copies at base; if the duplication fully pre-exists, disclose that it was excluded under changed-line confinement rather than moving the anchor. [instruction-lint-20261114T235820-jay-flowers, instruction-lint-20261116T092005-jay-flowers] On PR #1145, the paragraph at `uf.run-pipeline-plan.md:131` already mirrored three other commands, and the segmentation change that skipped full-line HTML comments did not affect the match because none of the copies had an adjacent comment. [instruction-lint-20261116T092005-jay-flowers]

Cross-check every IL-040/IL-041/IL-042 hint against the changed hunks before promoting it to a determinism finding: the pack governs new or modified instructions, not unchanged prose in a changed file. [determinism-20261116T014852-jay-flowers] In the feedback-triage-artifact-tool review, IL-041 flagged four `gh api --paginate` calls at `.opencode/commands/uf.address-feedback.md:216`, while the diff touched only the Progress Tracking note and Section 4.7. [determinism-20261116T014852-jay-flowers]

Large commands such as `uf.unleash.md`, `uf.address-feedback.md`, `uf.review-council.md`, `uf.triage-issue.md`, and `uf.review-pr.md` already trigger the IL-030 8000-token file budget and IL-031 20000-token load budget at baseline. [instruction-lint-20261116T154114-jay-flowers] Use `delta.tokens` to identify the edit's marginal contribution rather than reporting the full baseline overage as new; the pre-flight check is advisory, and DE-001 extraction is the durable fix rather than trimming each edit. [instruction-lint-20261116T154114-jay-flowers]

## Recording instruction deltas

For DE-004, run `instruction-lint --json --base <merge-base> --changed` at edit time and paste its per-file line and token deltas and totals into the proposal, tasks, PR description, or CHANGELOG whenever instruction text changes. [determinism-20261115T050733-jay-flowers] On PR #1087, the `uf.review-council.md` edit added 6 lines and 96 tokens but appeared in no change record, so a prior-round advisory persisted. [determinism-20261115T050733-jay-flowers]

A base-pinned checkout prevents citing a head delta, but it does not prevent adjudicating DE-004. [determinism-20261211T192933-jay-flowers] Enumerate the changed instruction files from the caller's diff, confirm lint scope in `instruction-lint.ts` (which enumerates both `.opencode` and `AGENTS.md` at the merge base), and check the change records for a recorded delta. [determinism-20261211T192933-jay-flowers] If the delta is missing, quote the hunks, keep the finding at file level, and ask the author to run lint at head with `--base origin/main --changed` and paste the per-file rows; do not hand-count tokens. [determinism-20261211T192933-jay-flowers] On PR #1459, an `AGENTS.md`-only edit remained in scope even though the merge base equaled HEAD and the base-tree lint totals matched the head pre-flight row. [determinism-20261211T192933-jay-flowers] A base-tree whole-repo token map can still corroborate a recorded before-value: on PR #1147 it verified 16,738 tokens and 23,306 load tokens for `uf.address-feedback.md`, but could not verify the after-values. [review-dispatch-20261116T110418-jay-flowers]

## CLI filters and self-describing output

Keep the strict `--only` check: exit status 2 for a path that matches no lintable file prevents a typo from silently filtering away findings. [instruction-lint-20261107T160731-jay-flowers] Before handing a diff-driven path list to that filter, remove deleted and renamed-away paths that no longer exist in the working tree; otherwise one missing path can turn the entire scoped run into a tool failure and suppress evidence for every remaining file. [instruction-lint-20261107T160731-jay-flowers] Review deletions separately for issues such as references that now point to missing files. [instruction-lint-20261107T160731-jay-flowers]

The `.uf/scripts/instruction-lint` wrapper uses `UF_PREFLIGHT_PROJECT_ROOT` to resolve the linter and `node_modules`, but passes `--root "$PWD"` to select the tree being linted, so a merge-base baseline and the primary checkout can share a toolchain. [instruction-lint-20261107T202322-jay-flowers] Emit the resolved input root, filter scope, and tool version in the `--json` envelope itself; context attached by wrappers or reviewer personas does not make a raw saved capture attributable. [instruction-lint-20261107T202322-jay-flowers]

In `.uf/preflight.yaml`, make the lint check's `paths` cover what it inspects, what it executes, and what execution depends on. [preflight-20261107T202324-jay-flowers] Include the wrapper and dependency manifests such as `.opencode/package.json` as well as lintable files and the linter entry point, so wrapper-only and dependency-only changes trigger the check in paths-scoped modes. [preflight-20261107T202324-jay-flowers] CI unit coverage of the wrapper mitigates the gap but does not replace an end-to-end pre-flight run in the working tree. [preflight-20261107T202324-jay-flowers]

## Fence validation and remediation

Validate fence balance per artifact and report an odd marker count or unterminated final fence as an error. [instruction-lint-20261108T180831-jay-flowers] A stray marker flips the linter’s prose/code state, so it can skip real prose and scan code examples as prose; treat a clean scoped result on an odd-parity artifact as a tool failure, not evidence. [instruction-lint-20261108T180831-jay-flowers] On PR #959, a doubled closing fence left `.opencode/agents/divisor-linguist.md` with 7 markers, and the scoped run reported no errors or warnings while treating about 120 lines of prose as fenced. [instruction-lint-20261108T180831-jay-flowers]

Do not clear IL-021 marker/body mismatches by changing a rule’s RFC 2119 force: reclassification is a governance gate reserved for a recorded maintainer decision, as documented in ADR-003. [instruction-lint-20261109T212618-jay-flowers] Baseline cleanup can rewrite IL-022/IL-023 wording when the rewrite preserves the existing normative force. [instruction-lint-20261109T212618-jay-flowers]

When remediating deployed wording, search the repository for every copy, including fenced templates and scaffold mirrors, because IL-023-class prose checks exempt fenced content. [instruction-lint-20261109T212626-jay-flowers] PR #1001 fixed “language appropriate to” in four deployed files but missed the Step 6 `taskstoissues` guardrails template at `uf.init.md:815` and its mirror under `internal/scaffold/assets`, even though ADR-002 designates Step 6 as the source of truth. [instruction-lint-20261109T212626-jay-flowers]

## Manual checks beyond lint

A clean lint run does not validate section or step references: the linter checks command paths, not section numbers. [instruction-quality-20261207T034711-jay-flowers] Check every added section or step citation against the intended file's headings and confirm that the cited step actually provides the claimed field or behavior; require cross-file citations to name the file. [instruction-quality-20261207T034711-jay-flowers]

Verify cross-file invariants in always-on prose against the referenced files at head, and prefer a drift test that keeps the claim true after later edits. [instruction-quality-20261110T212419-jay-flowers] On PR #1006, `TestOsvPluginTransitive_ScheduledStepsMatchCanonical` pinned the `osv_plugin_transitive` steps byte-for-byte across `ci_security.yml` and `ci_scheduled.yml`, backing the CI table's claim. [instruction-quality-20261110T212419-jay-flowers] Within an instruction file, every cross-reference to a guardrail must repeat its mechanical condition or explicitly defer to it. [instruction-quality-20261214T205131-jay-flowers] On PR #1534, “in the uf repository itself” narrowed the condition “the project root contains internal/scaffold/assets/,” allowing forks to skip the check that keeps `internal/scaffold/AGENTS.md` out of commits. [instruction-quality-20261214T205131-jay-flowers]

## Triaging documentation drift and extraction work

When the same census appears in section banners, test titles, header totals, and registry docs, sum the subtotals first to locate inconsistent labels, then run the documented mechanical recount to establish the true number and update all affected locations in one commit. [issue-triage-20261101T234035-jay-flowers] On issue #823, the three banners in `golden-output-shape.test.ts` summed to 44, matching the coverage numerator and isolating the “15 documented sites” test title as an internal outlier; the `metrics.md` census separately summed to 47 against the header's 48-site denominator. [issue-triage-20261101T234035-jay-flowers]

For prose-to-tool extraction issues with stale citations, locate the remaining prose at HEAD and check whether a DE-005 sequence-level extraction is still possible; existing primitive tools do not eliminate a deterministic mapping from a human choice to a command sequence. [issue-triage-20261102T031649-jay-flowers] On issue #668, earlier migrations had shortened `uf.finale.md`, but its conflict-recovery flow remained in §7b and still mapped five options to sequences using primitives such as `git_fetch`, `git_merge`, and `git_rebase`. [issue-triage-20261102T031649-jay-flowers] Rebaseline stale line ranges and token-savings estimates at spec time using DE-004 actuals rather than treating them as NEEDS-CLARIFICATION blockers; `openspec/changes/finale-conflict-resolution` was the earlier option-5 sub-agent addition, not a duplicate of the extraction issue. [issue-triage-20261102T031649-jay-flowers]

## Near-duplicate detection

Separate candidate retrieval from verification in `checkDuplicates`: a shingle appearing in *m* paragraphs is walked *m* times and can admit roughly *m*² candidate pairs, while verification recomputes full-shingle Jaccard for each retrieved pair. [instruction-lint-20261106T202500-jay-flowers] Skip posting lists longer than `MAX_POSTING = 64` only during retrieval to bound the scan at O(n·k·cap); keep all shingles in verification so the score for any retrieved pair is unchanged. [instruction-lint-20261106T202500-jay-flowers] At a Jaccard threshold of 0.85 over paragraphs of 40 or more words, common shingles are treated like search stop words: they offer little discrimination, but suppressing them can still affect which pairs reach verification. [instruction-lint-20261106T202500-jay-flowers]

Pair capped retrieval with an O(n) exact-duplicate pass keyed on a sorted shingle-set hash or normalized-text hash, so verbatim copies can still cluster when every shared shingle is over the cap. [instruction-lint-20261106T202500-jay-flowers] Test that exact copies still cluster above the cap, and separately pin the accepted recall cliff: near-identical copies that share only over-cap shingles produce no candidates and no finding. [instruction-lint-20261106T202500-jay-flowers] Name that recall cliff in a code comment so the missing findings are understood as intentional boilerplate filtering rather than a guarantee of complete recall. [instruction-lint-20261106T202500-jay-flowers]
