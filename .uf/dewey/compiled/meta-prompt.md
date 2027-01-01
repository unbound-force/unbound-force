---
topic: meta-prompt
tier: draft
compiled_at: 2026-12-27T23:23:17Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - meta-prompt-20261112T192052-jay-flowers
  - meta-prompt-20261115T163041-jay-flowers
  - meta-prompt-20261115T182219-jay-flowers
  - meta-prompt-20261116T092007-jay-flowers
  - meta-prompt-20261116T110225-jay-flowers
  - meta-prompt-20261120T153542-jay-flowers
  - meta-prompt-20261120T153544-jay-flowers
  - issue-triage-20261102T041011-jay-flowers-2
  - issue-triage-20261102T052234-jay-flowers
  - meta-prompt-20261115T221755-jay-flowers
  - command-authoring-20261105T202308-jay-flowers
  - issue-triage-20261102T020107-jay-flowers
  - issue-triage-20261102T020109-jay-flowers
  - issue-triage-20261102T023549-jay-flowers
  - issue-triage-20261102T025516-jay-flowers
  - issue-triage-20261102T025520-jay-flowers
  - issue-triage-20261102T025835-jay-flowers
  - issue-triage-20261102T031735-jay-flowers
  - issue-triage-20261102T033519-jay-flowers
  - issue-triage-20261102T034044-jay-flowers
  - issue-triage-20261102T041010-jay-flowers
  - review-matrix-merge-20261220T224632-jay-flowers
  - tool-extraction-20261115T003734-jay-flowers
---

# meta-prompt

## Preserve command behavior when extracting tools

When a DE-005 extraction replaces command prose with tools, audit every path that still sends data outside the command before claiming that the new tools are the only route. [meta-prompt-20261112T192052-jay-flowers] In PR #1024, Guardrail 8 of `/uf.triage-issue` grew from a rule scoped to `gh api` calls into a claim that data reached GitHub only through `post_issue_comment` and `create_child_issue`, even though the command still passed human-confirmed label text to `gh label create --description` and `gh issue edit --add-label`, and sanitized titles to `gh issue list --search`. [meta-prompt-20261112T192052-jay-flowers] Limit exclusivity claims to the operations the extracted tools own, or enumerate the other sanctioned channels and state what sanitization each requires. [meta-prompt-20261112T192052-jay-flowers]

Specify failure behavior as precisely as success behavior: preserve the error-envelope convention at each call site, such as “report the error envelope verbatim and STOP,” and make cleanup conditional on a successful write. [meta-prompt-20261115T182219-jay-flowers] In FTA-FR-004, shortening “After the artifact is written, call `clear_progress`” to “after the artifact” and omitting the error clause left room to wipe progress after a failed write. [meta-prompt-20261115T182219-jay-flowers]

When an extraction moves a mandatory human gate into a tool, make confirmation a required input that must be supplied again on resume, and test that the tool refuses to act when confirmation is false or absent. [issue-triage-20261102T033519-jay-flowers] For `post_github_review` in #664, that means testing refusal without a true `gate_confirmed` value; happy-path tests alone can pass even if posting becomes ungated. [issue-triage-20261102T033519-jay-flowers] Apply the same fail-closed rule to the verdict-to-event mapping absorbed from #671: reject unknown verdicts instead of defaulting, and pin the single `gh api --input` call that posts the review and inline comments atomically. [issue-triage-20261102T033519-jay-flowers]

## Make tool calls and branches executable

If a tool argument comes from a mapping defined later in the command, name that derivation at the call site rather than describing the argument only by its meaning. [meta-prompt-20261115T163041-jay-flowers] In `/uf.review-pr`, Step 8a needs the review event computed by Step 8c, including the self-authored PR remap to `COMMENT`, before it calls `assess_prior_review_staleness`. [meta-prompt-20261115T163041-jay-flowers] Passing the council verdict verbatim, such as `APPROVE WITH ADVISORIES` or `REQUEST CHANGES` with a space, fails enum validation and sends the error envelope down the skip-the-gate path, silently bypassing the staleness check. [meta-prompt-20261115T163041-jay-flowers]

The same mismatch applies to `select_prior_review`: its `current_verdict` enum accepts mapped GitHub events, but the Step 8a call precedes the Step 8c mapping. [tool-extraction-20261115T003734-jay-flowers] Either name the mapped value explicitly at the call site or let the tool accept the caller’s native verdict and map it internally with a pure function beside the routing constants. [tool-extraction-20261115T003734-jay-flowers]

When prose branches on tool-envelope fields, check each field name and its behavior against the tool-layer source; instruction lint does not validate those references. [meta-prompt-20261116T110225-jay-flowers] In PR #1157, review of `uf.unleash.md` verified `timeout.resume.files_modified`, `timeout.child_active`, `remaining_ms`, and `phase_checkpoint_line` against `agent-executor.ts` and `uf-workflow/index.ts`, and confirmed that the checkpoint line included the budget clause exactly when `remaining_ms` was recorded. [meta-prompt-20261116T110225-jay-flowers]

When adding a tool-call precondition, grep for every invocation in the command and its byte-identical scaffold mirror, including resume guards and task-list reinitialization that run before the main setup. [command-authoring-20261105T202308-jay-flowers] PR #955 added a branch guard for `get_progress` and `checkpoint` in `uf.address-feedback.md` but left two unconditional `get_progress` calls on the resume path, reopening the wrong-branch-key failure from #954. [command-authoring-20261105T202308-jay-flowers] Extend the phrase-presence contract tests to pin the corrected ordering. [command-authoring-20261105T202308-jay-flowers]

## Keep byte-pinned prose context-independent

Pin only wording that must be identical across live files and scaffold mirrors: even a clarification inside a byte-exact block can require re-pinning six files and updating the contract test. [meta-prompt-20261116T092007-jay-flowers] For shared guards such as the SYNTH-002 not-consent block, put human-decision routing in adjacent, per-file sentences so interactive, delegated-command, and parented-subagent consumers can clarify when to use the question tool or orchestrator relay without changing the shared block. [meta-prompt-20261116T092007-jay-flowers]

## Check what copied guidance refers to

When advisory guidance must appear in sibling commands, re-anchor each copy to concrete referents in its own command or move the guidance to a skill or reference file both executing agents load. [meta-prompt-20261115T221755-jay-flowers] In `/gaze fix`, the advice to run `gaze crap` in the background and poll the output file works because the Step 1 redirects to `/tmp/gaze-fix-crap.json` and `/tmp/gaze-fix-quality.json` sit two lines above the note. [meta-prompt-20261115T221755-jay-flowers] The same note in `/gaze` points to an output file that neither the command nor the `gaze-reporter` agent defines. [meta-prompt-20261115T221755-jay-flowers] Treat an IL-050 near-verbatim pair as a prompt to check those references, not just remove duplication: the `/gaze` and `/gaze fix` copies diverged in punctuation and heading style in the very change that added them. [meta-prompt-20261115T221755-jay-flowers]

## Write acceptance criteria that fixtures can assert

For any machine-readable outcome—a tier, flag, or mode—define one checkable trigger in the requirement itself so fixture authors and implementations can classify the same input consistently. [meta-prompt-20261120T153542-jay-flowers] Keep judgments such as “behavioral language” and “no implementation leakage” advisory, and do not rely on undefined signals such as “criteria structure” to drive the outcome. [meta-prompt-20261120T153542-jay-flowers] Use the same trigger in the requirement and the design: defining it by content quality in one and by provenance in the other creates two different contracts. [meta-prompt-20261120T153542-jay-flowers]

State what the eval should observe rather than how the result should *not* read: replace “the verdict does not read as unqualified APPROVE” with allowed verdict values such as `REQUEST CHANGES` or `APPROVE WITH ADVISORIES`, or name a distinct report state. [meta-prompt-20261120T153544-jay-flowers] If the criterion applies while a deviation finding is unresolved, specify what marks that finding resolved. [meta-prompt-20261120T153544-jay-flowers] Treat every AND-clause in a Given/When/Then scenario as a separate assertion that the eval must be able to check deterministically; otherwise a regression can pass unnoticed. [meta-prompt-20261120T153544-jay-flowers]

When a report is pinned byte-for-byte, preserve its exact glyphs and clause order in fixtures and consumers, even when the format deliberately uses two kinds of arrows. [review-matrix-merge-20261220T224632-jay-flowers] For review-matrix merge reporting in specs/038 T012, the `Result.Updated` entry uses Unicode `→` for additions, as in `added divisor-testing → [code spec triage feedback]`, and ASCII ` -> ` for skips, as in `skipped superseded: divisor-testing -> [code spec]` and `skipped disabled: divisor-x -> [code]`. [review-matrix-merge-20261220T224632-jay-flowers] Inside one parenthesized block, render additions first, then superseded skips, then disabled skips; sort agents alphabetically within each group, omit empty groups, join clauses with `; `, and retain the engine’s `ReviewModes` order for modes. [review-matrix-merge-20261220T224632-jay-flowers] In `internal/scaffold/review_matrix_merge.go`, `applyReviewMatrixMerge` calls `formatReviewMatrixMergeEntry` only for a changed merge, and `Changed` implies at least one `Added` entry: `Run` cannot emit a skip-only whole entry, though it can report only skips for one reviewer when another reviewer’s adoption changed the merge. [review-matrix-merge-20261220T224632-jay-flowers] Phase 4 reporting tests (T044) should reuse the exact format pinned by the FR-005/FR-020 integration tests and `TestFormatReviewMatrixMergeEntry_RendersDeterministicClauseOrder`. [review-matrix-merge-20261220T224632-jay-flowers]

## Triage guidance against current text and repository scope

For retro-bot issues proposing guidance in `AGENTS.md`, verify the premise against the current section and apply the determinism-pack boundary before flagging a Principle VI conflict. [issue-triage-20261102T041011-jay-flowers-2] Asking agents to recognize and reuse a pattern—for example, extending the table-driven `guardrailBlock` rather than adding a standalone test function—is judgment work that DE-001 explicitly leaves in prose, not a mechanical instruction that requires tool extraction. [issue-triage-20261102T041011-jay-flowers-2] Treat these proposals as valid enhancements when they include verifiable evidence such as PR, review-comment, and fix-commit links, a quantified rework cost, measurable validation criteria, and repository-local scope. [issue-triage-20261102T041011-jay-flowers-2] Adding a convention to the meta-repo's `AGENTS.md` does not require syncing sibling hero repositories, which maintain their own Testing Conventions sections. [issue-triage-20261102T041011-jay-flowers-2]

Check whether repository history already teaches the proposed convention by example. [issue-triage-20261102T041010-jay-flowers] Issue #609 cited PR #594’s duplicate fence-extraction test, and the `add-speckit-ref-assertion-test` tasks independently corroborated the convention by directing new content assertions to follow `TestGuardrailTemplates_CommandSpecificContent` and its `mustContain` and `mustNotContain` tables. [issue-triage-20261102T041010-jay-flowers] If the convention is already established in tasks or specs but absent from `AGENTS.md`, treat the gap as an actionable enhancement and refer to the struct or test by name rather than by line number. [issue-triage-20261102T041010-jay-flowers]

When a governance or meta-repo issue lists violations in sibling repositories, don't expect a single-repo PR to close it: GitHub issues are repo-scoped, and cross-repo fixes neither automatically link to nor close the issue. [issue-triage-20261102T052234-jay-flowers] Split the work into per-repo issues so each repository's PRs and review councils can track and close its work, and add an audit task wherever the sibling-repo evidence has not been enumerated. [issue-triage-20261102T052234-jay-flowers] Keep the original issue as an umbrella or close it in favor of the per-repo issues. [issue-triage-20261102T052234-jay-flowers]

Verify quoted governance text verbatim rather than relying on line anchors, which can go stale after amendments. [issue-triage-20261102T052234-jay-flowers] In issue #560, the amendment to constitution v1.4.0 on 2026-10-14 shifted the Principle V supply-chain text from the cited lines 109–112 to lines 169–174. [issue-triage-20261102T052234-jay-flowers]

## Triage documentation against the current contract

For documentation follow-ups, locate the cited text by section or role and verify whether the requested change still applies, rather than treating a failed literal search as evidence that the issue is stale or fixed. [issue-triage-20261102T020107-jay-flowers, issue-triage-20261102T020109-jay-flowers] In #747, the Review council behavioral rule and PR Review Commands table row in `AGENTS.md` had both moved from `/uf.unleash` Step 8 to Step 6, Code Review, but neither had switched to the name-based “the Code Review step of /uf.unleash” reference. [issue-triage-20261102T020107-jay-flowers, issue-triage-20261102T020109-jay-flowers] The manual numeric correction within two weeks of the follow-up is evidence for the renumbering problem, not evidence that the conversion was done. [issue-triage-20261102T020107-jay-flowers]

A long-open docs tracker can remain valid even when its original explanation is stale; corroborate its framing against validated articles and merged follow-ups, then cite the current sources for the docs author. [issue-triage-20261102T023549-jay-flowers] Issue #706 framed `checkpoint`, `get_progress`, and `clear_progress` as replacing execution checklists with reliable JSON state, but the validated `uf-workflow` article records that filesystem markers such as `tasks.md` checkboxes and dispatch artifacts remain authoritative for resume, branch-at-write checkpoint keys can strand state after a branch switch, and implement-phase pass/fail lives in `phases[N].verdict`, not `completed_steps`. [issue-triage-20261102T023549-jay-flowers] Check later changes to the same surface, such as the tool-argument schema follow-up tracked by #740, before handing off the docs work. [issue-triage-20261102T023549-jay-flowers]

Treat documentation-gate issues as valid, objective enhancements when they enumerate checkable user-facing surfaces such as input and output schemas, structured error codes, and scaffold-sync impact. [issue-triage-20261102T025520-jay-flowers] Compare the specific tools in scope, not the plugin family: #873 covers `fetch_pr_checks`, `fetch_failed_run_logs`, and the `/uf.fix-ci` reroute, while #696 covers `fetch_pr_review_context`. [issue-triage-20261102T025516-jay-flowers, issue-triage-20261102T025520-jay-flowers] An extension can also change the original tool’s contract: `extend-fetch-pr-review-context` made `pr_number` optional and added current-branch resolution and PR-repair output fields, so verify the live tool registration and its input/output schema rather than documenting the originating spec’s original requirements. [issue-triage-20261102T025516-jay-flowers]

Cross-reference every enumerated docs-gap claim against the source change’s indexed spec, design, and tasks. [issue-triage-20261102T025835-jay-flowers] For #676, that check tied `limits.tier_caps` and its `lightweight:2/standard:null/heavy:null` defaults to FR-003 and D3, the `max(cap, always_required_count)` floor and always-required → alphabetical scope match → curator-relevant priority to FR-001, and the `--full` guard to task 2.2. [issue-triage-20261102T025835-jay-flowers] It also exposed a severity conflict for the heavy-cap advisory on security-sensitive diffs; verify what the implementation emits before documenting it. [issue-triage-20261102T025835-jay-flowers] When every item documents one field from one change, treat the list as completeness rather than scope creep and leave `split_recommendation` null. [issue-triage-20261102T025835-jay-flowers]

## Recheck tool boundaries before implementing older issues

For prose-to-tool extraction issues, verify both that the target prose survives and that neighboring tools have not absorbed some of its responsibilities. [issue-triage-20261102T031735-jay-flowers] The body-assembly prose targeted by #667 (`generate_pr_body`) survived renumbering into Step 6c of `/uf.finale`: section mapping, `Closes #N` insertion, template-heading mapping, and the no-headings fallback remained. [issue-triage-20261102T031735-jay-flowers] Meanwhile, `uf_finale_pr_context` took on part of template detection and returned `templateSections`, `diffStat`, `originatingIssue`, and `commitLog`; `/uf.finale` also gained `uf_finale_create_pr`, and PR #737 added unleash-summary threading. [issue-triage-20261102T031735-jay-flowers] Keep the issue valid when the core target remains, and record the boundary reconciliation as an implementation note: the new tool should consume the existing context tool’s structured inputs rather than detect the template again. [issue-triage-20261102T031735-jay-flowers]

Likewise, recheck every tool call an older issue proposes documenting against both the current tool surface and the target skill’s existing MUST rules. [issue-triage-20261102T034044-jay-flowers] Issue #663’s step 4 prescribed individual `dispatch_agent_run` calls, but the `dispatch-advisor` skill now requires the `dispatch_review_runs` aggregate and forbids those individual calls. [issue-triage-20261102T034044-jay-flowers] Keep the underlying enhancement if the duplication remains, but reconcile the procedure at spec time rather than codifying a contradiction or undoing DE-005 intent-level orchestration. [issue-triage-20261102T034044-jay-flowers]

## Open Conflicts

For the heavy-cap advisory on security-sensitive diffs in #676, FR-006 mandates HIGH severity, consistent with D7 and Scenario 12. [issue-triage-20261102T025835-jay-flowers] For the same advisory, `tasks.md` task 2.3 specifies MEDIUM severity. [issue-triage-20261102T025835-jay-flowers]
