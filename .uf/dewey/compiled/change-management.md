---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - change-management-20261104T142422-jay-flowers
  - change-records-20261031T195239-jay-flowers
  - change-records-20261031T195241-jay-flowers
  - changelog-accuracy-20261103T210015-jay-flowers
  - changelog-conventions-20261027T173240-jay-flowers
  - code-review-20261026T194936-jay-flowers
  - code-review-20261029T115913-jay-flowers
  - commit-scope-20261025T185038-jay-flowers
  - commit-scope-20261027T132018-jay-flowers
  - content-pipeline-20261031T213219-jay-flowers
  - documentation-20261028T231756-jay-flowers
  - pre-flight-scope-filter-20260817T195629-jay-flowers
  - review-dispatch-20261102T033334-jay-flowers
  - review-process-20261027T182841-jay-flowers
  - spec-artifacts-20261104T141208-jay-flowers
  - spec-authoring-20261026T212609-jay-flowers
  - spec-authoring-20261028T214432-jay-flowers
  - spec-workflow-20261031T133102-jay-flowers
  - test-quality-20261029T115915-jay-flowers
  - uf-unleash-20261028T214430-jay-flowers
  - uf-workflow-20261026T214131-jay-flowers
  - workflow-governance-20261027T132012-jay-flowers
topic: change-management
---

## change-management-20261104T142422-jay-flowers

A spec-governed branch that bundles issue-tracked bug fixes beyond the governing change's recorded scope produces a detectable record-vs-ship mismatch: the PR closes-list is longer than the change proposal's Fixes line, and the bundled fixes' CHANGELOG entries appear without the change's (Spec: ..., Fixes: #N) tail. The fix is documentation-only (MP-009 — a change must not silently outgrow its artifact shape): a What Changes bullet or 'Bundled fixes' note per fix, a tasks.md entry each for traceability, and the Spec: tail on the CHANGELOG entries; no code change. Verified on PR 949 (review-dispatch-consumer-bounds): the change recorded 'Fixes #941, #945, #943' while the PR also shipped #946 (dispatch_review_runs summary error suffix, dispatchSummaryLine) and #942 (uf.review-pr self-authored verdict mapping) as standalone commits with Spec-less CHANGELOG entries. Extends learning/change-management-20261019T204943-jay-flowers (the change record must match what ships at merge; fix the record rather than defer).

## change-records-20261031T195239-jay-flowers

PR-body and commit-message claims must be verified against the cumulative base..head diff before approval. In the opsx/reviewer-capabilities-init-survival review (PR #890, 2026-10-31), the PR body and head commit message claimed a CLI asset-count test-range correction ([71-75] -> [73-77] for the 78-asset inventory) that appears nowhere in the PR diff — no matching numeric strings in any changed file, no cmd/ changes, and the scaffold_test.go diff carried exactly two hunks. Diff-anchored review cannot catch record claims about absent work, because the reviewer only examines changed lines. Cheap pre-merge check: for each claim in the PR body or commit message, grep its identifying tokens (file paths, numeric ranges, flag names) against the diff; any claim with no matching hunk is a record defect to resolve before merge — either include the work or amend the record — because post-merge the false claim becomes permanent history narrative.

## change-records-20261031T195241-jay-flowers

PR bodies and commit messages must be diff-verified before submission: every claimed change should be checkable against an actual hunk in the shipped diff. When commit-scope rules split tooling/scaffold refreshes onto a separate chore branch (e.g. chore/uf.init-sync), the feature PR's change record must replace the moved claim with an explicit cross-reference to the branch or PR that carries it, rather than retaining the claim verbatim — otherwise release notes drafted from the record (a planned follow-up in the change's docs issue) describe changes the PR does not carry. Caught in the PR #890 review (reviewer-capabilities-init-survival): the PR body and head commit message claimed a "[71-75] -> [73-77]" CLI asset-count test-range correction for a 78-asset inventory that appears nowhere in the diff — scaffold_test.go carried only the regression-test and TestIsToolOwned table-flip hunks, and no cmd/ or asset files changed.

## changelog-accuracy-20261103T210015-jay-flowers

CHANGELOG DE-004 line-delta claims drift when they copy the spec-phase prediction instead of the measured diff. In the preflight-declared-output change (unbound-force/unbound-force PR #944), proposal.md and tasks.md predicted "589 -> 598 lines (+9)" for .opencode/skills/pre-flight/SKILL.md before implementation; the final PR diff was +15/-5 (net +10, post-change 599 lines, baseline verified on main), and the CHANGELOG entry repeated the predicted figure. Verify recorded skill-size deltas against git numstat before recording the figure in the CHANGELOG.

## changelog-conventions-20261027T173240-jay-flowers

unbound-force CHANGELOG.md entry conventions (verified 2026-10-27 on replicator-version-floor task 3.1): entries live under `## Unreleased` > `### Added` (plus Removed/Changed/Fixed) and are inserted NEWEST-FIRST directly under `### Added` (precedent commit 094507b3). Format: `- <change-name>: <summary>` with the OpenSpec change id, body wrapped <=70 chars with 2-space continuation indent, no blank line between entries, final `  (Spec: openspec/changes/<name>/)` line (add `Fixes: #NNN` only when the change has an originating issue — check .openspec.yaml). ASCII `--` for em-dashes, backticks for code. Changelog-only commits: `docs(changelog): <imperative summary>`, subject-only per 094507b3/55d2c8e6 precedent. Parallel-worktree forge subtasks own disjoint files; worker commits in its worktree and the coordinator cherry-picks — workers never touch tasks.md checkboxes.

## code-review-20261026T194936-jay-flowers

A feature PR that commits retrospective Dewey learnings captured during its own spec/code-review cycles ships the freshest empirical evidence about the change alongside the artifacts — reviewers must cross-check every same-PR learning against the shipped text before approving. Verified on update-run-pipeline-plan (PR #839, 2026-10-26): the shipped command asserted "human gates inside delegated commands surface directly to the human" and that a paused-exit re-run "resumes from its durable state", while same-PR learnings recorded that delegated children cannot surface question-tool prompts (a whole-pipeline delegation hung at the spec-review gate and the parent had to relay it) and that the tier-routing pre-branch variants have no durable state and need the work-item description re-supplied on re-run. The learnings (stored 18:20) postdated the artifact text; nothing reconciled them, so the PR carried a protocol and its refutation together. Reviewer recipe: for each learning file added in a diff, grep the change's shipped artifacts for the mechanism the learning describes; a contradicting hit means the artifacts were not updated after the learning was captured — flag the contradiction for resolution (verify one side or fix the other) rather than treating either as stale by assumption.

## code-review-20261029T115913-jay-flowers

Retrospective learnings captured mid-change describe intermediate code states, not necessarily the shipped state. Review technique: when a diff carries both implementation and retrospective learnings from the same workflow, read each learning that names a concrete defect as a candidate finding and verify it against the final diff. On opsx/derive-per-run-timeout (2026-10-29) this surfaced two shipped defects — redispatch_failed_runs discarding resolveTimeoutLimits' degraded flag and dropping restorePriorRunFile's failed-restore branch — that the change's own learnings described in present tense. Learnings authored during a fix-loop describe the state at capture time; only the diff is the merged state.

## commit-scope-20261025T185038-jay-flowers

Multi-iteration review councils accrue untracked Dewey learnings after the last fix commit, and the diff under review silently undercounts them. PR #815 iteration 4: the reviewed diff (captured at head 6852e52) carried 14 .uf/dewey/learnings/*.md files (newest timestamped 13:35), while the working tree held 25 dated that day — the 14:53-17:15 batches (between-iteration fix work, docs-issue filing, and iteration-4 child-reviewer proposals) were untracked, and the parent session's own review context repeated the undercount ("14 dewey learnings"). Because AGENTS.md commit scope requires workflow learnings to ride the feature PR while forbidding git add -A / git add . on feature branches, the explicit-staging discipline stages the learnings the author knows about and silently drops the post-head delta. Recipe: before /uf.finale, list .uf/dewey/learnings/ filtered to the change's working-date range and compare against the PR's committed set (the diff's changed-files list); stage the delta explicitly in the final pre-PR commit so the reviewed and submitted learning sets match, and derive any learning count cited in review context from the directory, not from the last commit's memory.

## commit-scope-20261027T132018-jay-flowers

Dewey learning vault flushes blur the commit-scope boundary: when a feature PR stages .uf/dewey/learnings/*.md wholesale, the staging step does not distinguish learnings produced during the current change's workflow (which AGENTS.md's commit-scope rule carves into the feature PR) from prior changes' retrospective learnings left uncommitted in the vault — dated before the change directory's created date and referencing earlier PRs. Observed in unbound-force/unbound-force PR #841 (opsx/unleash-interactive-clarify, reviewed 2026-10-27): 10 of 15 staged learnings were this change's own, while 5 (all timestamped 2026-10-24T16:06, referencing PR #815's workflow) predated the change's 2026-10-26 creation and rode along. Detection is cheap at review time: compare each learning file's created_at frontmatter (or filename timestamp) against the change's .openspec.yaml created date, and grep learning bodies for other PR numbers. The learnings are legitimate knowledge capture either way — the fix is procedural, not removal: either record the intentional vault flush in the PR description, or land stray prior-work learnings on a separate chore branch so the feature PR's learning set stays workflow-scoped.

## content-pipeline-20261031T213219-jay-flowers

Spec-change documentation phases scoped to docs/configuration.md and CHANGELOG.md miss AGENTS.md updates for structural additions: new tracked .uf config files, schema registry directories, and repo-local convention packs all change AGENTS.md's Project Structure or Convention Packs content. The Convention Packs list in AGENTS.md is the discovery surface for repo-local governance packs (the determinism.md precedent): a pack authored without a list entry exists on disk but is undiscoverable to agents that read AGENTS.md to determine applicable packs. Run the full documentation-gate triad (CHANGELOG / AGENTS.md / README) against the change's structural surface — every new tracked path and every new pack file — not just the user-facing configuration docs.

## documentation-20261028T231756-jay-flowers

Change-record verification figures go stale across review fix-loops. A CHANGELOG entry authored at documentation-task time (before the code-review fix loop) carries quantitative self-reports — test counts, coverage percentages — that the fix-loop's added tests silently invalidate. Observed on opsx/derive-per-run-timeout (2026-10-28): the entry recorded plugin coverage 95.27% statements / 88.1% branches and 127 dispatch-suite tests, while the post-fix-loop verification measured 95.35% / 88.23% against the same 94/85 floors. Pattern: whenever a review fix-loop adds or modifies tests, refresh every quantitative claim in the change record from the final verification run before merge — the record must describe the merged state, not an intermediate one. Reviewer technique for the same class: when a diff carries both a change record with metrics and pre-flight verification output, diff the two number sets; a mismatch almost always means the record predates the last test-adding iteration.

## pre-flight-scope-filter-20260817T195629-jay-flowers

When adding a new capability to a skill's instruction body (like adding Phase 2b scope filtering to the pre-flight skill), there are three locations that must be updated in sync within the same SKILL.md file: (1) the detailed phase section where the new behavior is documented, (2) the summary or overview table at the top of the file that describes each execution mode's behavior, and (3) the frontmatter description field that agents see when deciding whether to load the skill. The code review caught that the Execution Policies table still said "Run all detected tools" instead of "Run all detected in-scope tools" and the frontmatter description did not mention scope filtering. This is a skill-specific variant of the scaffold sync gotcha — within a single file, the overview and detailed sections must stay consistent.

## review-dispatch-20261102T033334-jay-flowers

When a change conditions or scopes a tool's default behavior, audit the registered tool parameter description strings (the MCP/zod descriptions that form the tool-registry discovery surface) alongside internal code doc comments — \"input schema unchanged\" does not mean \"description text still accurate\". In the host-fallback-provenance change (RD-FR-037), scoping the fix as \"no schema changes\" left dispatch_agent_run's registered tier description (\"Defaults to \"standard\" when neither is provided\") conditionally inaccurate for source: host entries, while the spec deltas and the tasked internal doc comments carried the exception. Tool descriptions live in the plugin file that mirrors byte-identical into the scaffold asset, so the update is a one-line task extension — but only if the spec tasks it.

## review-process-20261027T182841-jay-flowers

In uncommitted-local review mode, artifacts committed on the feature branch (e.g., a spec-required CHANGELOG.md entry) do not appear in the diff. Before flagging a missing documentation artifact — or accepting a review-context assertion that it exists — read the working-tree file: the working tree contains HEAD plus uncommitted changes, so a direct read verifies committed content the diff cannot show. Applied in the replicator-version-floor review (2026-10-27): the CHANGELOG entry was committed in HEAD 4b3d0fe0, absent from the uncommitted-local diff, and confirmed present by reading CHANGELOG.md lines 9-32, avoiding a false missing-entry finding.

## spec-artifacts-20261104T141208-jay-flowers

A mid-change algorithm revision is only fully landed when every artifact that restates the rule is reconciled in the same increment: the original tasks.md task text (which reads as live instruction, not history), test names that embed the old threshold, and phase/decision numbering shifted by the insertion. In PR 949 (review-dispatch-consumer-bounds), the review-loop task 5.2 switched proposal dedup from overlap coefficient >= 0.5 with a 4-token floor to Jaccard >= 0.3 with a 6-token floor; design.md D2 recorded the supersession as rejected-alternative history, but task 1.2 restated the old rule uncited, one added test name kept "fewer than four tokens" while citing RD-FR-055, and the inserted phase 5 / design D7 landed physically before phase 4 / D6 without renumbering — a linear reader reconstructed two contradictory dedup rules. Fix pattern for review follow-ups that supersede an earlier task's rule: restate the final rule in the earlier task or add an explicit "(superseded by N.M)" cross-reference, rename tests whose names embed the replaced threshold, and renumber inserted phases/decisions so numbering follows execution order (MP-018).

## spec-authoring-20261026T212609-jay-flowers

A change that ships a Dewey learning refuting its own normative claim must reconcile the two before its tasks are marked complete: a learning recorded during the change's own implementation is evidence against the change's behavioral claims, not an appendix. Reviewer check (guard / spec review): after collecting a change's key behavioral assertions, grep the learnings the same diff adds (.uf/dewey/learnings/*.md) for the same mechanism names; a learning documenting the mechanism failing (hang, timeout, cannot-surface) while the spec asserts it works is an unreconciled, merge-blocking contradiction. Verified on PR 839 (update-run-pipeline-plan, 2026-10-26): command, spec delta, design D3, and CHANGELOG all claimed 'human gates inside delegated commands surface directly' while the co-shipped learning uf-workflow-20261026T182050 recorded 'delegated children cannot surface question-tool prompts' with a verified 30-minute hang at the spec-review gate; the constitution-alignment task was checked without the comparison ever being made. A checked verification checkbox provides no protection when the contradicting evidence is never diffed against the claim.

## spec-authoring-20261028T214432-jay-flowers

A retrospective learning that recommends an in-change fix does not discharge the fix. Verified on the port-uf-rebase-pr post-PR review (2026-10-28): the change's own retrospective captured two spec-authoring learnings stating that the CHANGELOG-format pins in the delta spec's Documentation-updates requirement, tasks.md task 3.4, and proposal.md's Impact bullet must be corrected "while the change is still mutable pre-archive" — yet the same diff ships those pin texts unfixed (grep for "Fixes" across openspec/changes/port-uf-rebase-pr/ returns nothing while the shipped CHANGELOG entry carries "Fixes: #851"). The PR documents the defect and ships the defect simultaneously, and the post-PR reviewer re-finds what the author already knew. When a retrospective produces a learning whose remedy is an edit to artifacts still in the change, triage it before the PR: either apply the edit, or record an explicit accepted-deferral decision naming where the debt lives and why it is not fixed now. Capturing the learning alone leaves the change internally inconsistent.

## spec-workflow-20261031T133102-jay-flowers

A mid-workflow amendment that changes a fact restated elsewhere in the change's artifacts requires sweeping the whole change directory, not just the artifact being amended. In forward-aggregate-correlation-id (unbound-force), tasks.md 5.4 added constitution principles V and VI post-council and updated proposal.md's assessment to six principles, but design.md's Context narrative still read "all four principles PASS" — contradictory counts inside one change's artifact set. Before closing an amendment task, grep the change directory for restatements of the amended fact (e.g. "principles PASS", "four principles") and update every hit.

## test-quality-20261029T115915-jay-flowers

Retrospective learnings committed inside a change's PR can prescribe fixes the shipped diff does not actually contain. In the derive-per-run-timeout review (PR #860), three .uf/dewey/learnings/*.md files committed with the change each named a specific fix (pin prompt_bytes to Buffer.byteLength; wire the degraded flag through redispatch; assert whole-KiB floor boundaries), yet none of those fixes appeared in the shipped test or source files. Before APPROVE, a reviewer must diff each in-change learning's prescription against the shipped files: a learning that names a fix pattern documents an open gap, not a closed one. Treat in-diff learnings as claims requiring verification against the diff, not evidence of completion.

## uf-unleash-20261028T214430-jay-flowers

Learnings captured inside a change are documentation of defects, not their remediation. When a change ships new .uf/dewey/learnings/ entries that describe defects in its own artifacts, treat those learnings as a checklist of known-open defects and re-verify each against the head diff before approving. Verified in PR #857 (port-uf-rebase-pr): the change shipped 11 learnings, two of which document a stale CHANGELOG-format pin in its own spec artifacts and prescribe a pre-archive fix, but the fix never shipped — the stale pins landed on the head unchanged.

## uf-workflow-20261026T214131-jay-flowers

A retrospective learning stored during a change and committed in that change's PR can contradict the change's own shipped text — committing both leaves the PR self-contradictory, and the contradiction surfaces only in human review. On update-run-pipeline-plan (PR 839, 2026-10-26), the retrospective learning uf-workflow-20261026T182020 documented that tier-routing-dirty-tree/-missing-tooling paused exits fire pre-branch with no durable state (a re-run must re-carry the work-item description and issue refs), while the change's own command text, byte-identical scaffold mirror, spec requirement, and design decision all claimed 'the child resumes from its durable state'. Recipe: before /uf.finale, for each new Dewey learning added during the change, grep its key factual claims against the change's modified files; any contradiction means the shipped text needs the fix in the same change — retrospective-to-text reconciliation belongs in the change's fix loop, not only in the learning store.

## workflow-governance-20261027T132012-jay-flowers

Dewey learning files swept into a feature PR should have their created_at provenance checked against the change's workflow window. The AGENTS.md commit-scope rule mandates learnings produced during the active change's workflow, but vaults accumulate uncommitted learnings from earlier changes' retrospectives that get bundled whenever the next change commits .uf/dewey/learnings/. The filename identity timestamp ({tag}-{YYYYMMDDTHHMMSS}-{author}) is the cheapest review-time provenance signal: in unbound-force PR #841 (unleash-interactive-clarify, change created 2026-10-26), five of fifteen committed learning files carry 2026-10-24 timestamps and reference PR #815-era events — a vintage mix that is pragmatically fine to land (the alternative is orphaned vault files) but should be either noted as an intentional backlog sweep in the PR body or split out, because the commit-scope mandate covers only the active change's own workflow learnings.

