---
tier: draft
compiled_at: 2026-10-25T16:33:41Z
compiled_by: rits/zai-org/glm-5-3
sources:
  - issue-pr-traceability-20260929T220642-jay-flowers
  - issue-pr-traceability-20260929T220645-jay-flowers
  - commit-scope-discipline-20261011T023754-jay-flowers
  - commit-scope-20261012T140008-jay-flowers
  - commit-scope-20261012T145516-jay-flowers
  - commit-scope-bundling-20261012T145520-jay-flowers
  - commit-scope-review-20261012T151423-jay-flowers
  - commit-scope-review-patterns-20261012T151427-jay-flowers
  - issue-verification-20261015T135917-jay-flowers
  - change-management-20261019T125103-jay-flowers
  - change-management-20261019T182346-jay-flowers
  - change-management-20261019T182350-jay-flowers
  - change-management-20261019T192219-jay-flowers
  - change-management-20261019T204943-jay-flowers
  - change-management-20261020T000310-jay-flowers
  - address-feedback-20261026T215709-jay-flowers
  - change-management-20261104T142422-jay-flowers
  - change-records-20261031T195239-jay-flowers
  - change-records-20261031T195241-jay-flowers
  - changelog-accuracy-20261103T210015-jay-flowers
  - changelog-conventions-20261027T173240-jay-flowers
  - changelog-conventions-20261028T173422-jay-flowers
  - ci-integration-20261019T134427-jay-flowers
  - command-porting-20261028T202829-jay-flowers
  - commit-scope-20261025T185038-jay-flowers
  - commit-scope-20261027T132018-jay-flowers
  - config-migration-20261102T001503-jay-flowers
  - delegation-20261028T202836-jay-flowers
  - documentation-gate-20261028T231753-jay-flowers
  - gh-cli-20261102T194527-jay-flowers
  - issue-triage-20261101T215852-jay-flowers
  - issue-triage-20261101T215902-jay-flowers
  - issue-triage-20261101T222239-jay-flowers
  - issue-triage-20261101T222241-jay-flowers
  - issue-triage-20261101T225417-jay-flowers
  - issue-triage-20261102T001443-jay-flowers
  - issue-triage-20261102T003327-jay-flowers
  - issue-triage-20261102T003332-jay-flowers
  - issue-triage-20261102T003354-jay-flowers
  - issue-triage-20261102T003400-jay-flowers
  - issue-triage-20261102T004300-jay-flowers
  - issue-triage-20261102T011341-jay-flowers
  - issue-triage-20261102T013452-jay-flowers
  - issue-triage-20261102T014423-jay-flowers
  - issue-triage-20261102T021409-jay-flowers
  - issue-triage-20261102T023652-jay-flowers
  - issue-triage-20261102T023654-jay-flowers
  - issue-triage-20261102T024327-jay-flowers
  - issue-triage-20261102T031741-jay-flowers
  - issue-triage-20261102T032200-jay-flowers
  - issue-triage-20261102T041007-jay-flowers
  - issue-triage-20261102T041011-jay-flowers
  - issue-triage-20261102T041013-jay-flowers
  - issue-triage-20261102T041756-jay-flowers
  - issue-triage-20261102T044029-jay-flowers
  - issue-verification-20261016T191149-jay-flowers
  - opencode-v2-migration-20261102T003021-jay-flowers
  - opencode-v2-migration-20261102T005730-jay-flowers
  - openspec-20261029T182748-jay-flowers
  - openspec-20261102T013527-jay-flowers
  - openspec-20261104T142420-jay-flowers
  - openspec-20261104T142424-jay-flowers
  - openspec-consistency-20261027T011431-jay-flowers
  - preflight-20261102T212346-jay-flowers
  - quick-fix-push-state-catch-to-zero-20261025T195219-jay-flowers
  - retrospective-learnings-20261029T115032-jay-flowers
  - review-process-20261027T182841-jay-flowers
  - review-process-20261104T142418-jay-flowers
  - scaffold-governance-20261101T215845-jay-flowers
  - scaffold-ownership-20261031T183148-jay-flowers
  - sibling-evidence-20261102T040717-jay-flowers
  - spec-authoring-20261026T194942-jay-flowers
  - spec-authoring-20261028T214432-jay-flowers
  - spec-governance-20261101T192331-jay-flowers
  - task-planning-20261028T165912-jay-flowers
  - uf-unleash-20261025T185032-jay-flowers
  - uf-unleash-20261028T214430-jay-flowers
  - uf-workflow-20261026T213500-jay-flowers
  - uf-workflow-20261026T214131-jay-flowers
  - uf-workflow-20261027T135917-jay-flowers
  - uf-workflow-20261031T195243-jay-flowers
  - workflow-governance-20261027T132012-jay-flowers
topic: change-management
---

# Change Management

## Current State (October 2026)

### Commit scope and staging

- Commit only files directly related to the active spec or change (AGENTS.md Commit Scope rule).
  Never `git add -A` or `git add .` on feature branches — stage files explicitly by path.
- Dewey learnings produced during a change's workflow are directly related to that change and ship
  with the feature PR. Tooling scaffolds (`uf init` sync, convention-pack updates, command-directory
  renames, schema template updates) go on a separate branch (e.g. `chore/uf.init-sync`).
- Each logically independent change gets its own branch with its own justification. Unrelated bug
  fixes found mid-change, reverts of prior features, and spec amendments are separate concerns:
  bundling them invites scope-creep findings and blocks independent revert. A revert not traced to
  the active spec's tasks.md is a commit-scope violation regardless of functional relatedness.
- The full working-tree diff against upstream/main is reviewed as if it were a single commit; a
  branch with zero unique commits is not exempt from scope analysis.
- Scaffold drift tests (TestEmbeddedAssets_MatchSource) enforce byte-identical sync between
  canonical command/template files and their internal/scaffold/assets mirrors; every canonical edit
  MUST be mirrored within the same change.

### Adopting drift and commit sequencing

- When a maintainer adopts pre-existing working-tree drift (e.g. a governance-gated
  pinned-dependency bump) into an in-flight spec change, the proposal must task commit sequencing
  explicitly: the spec-artifact commit excludes the adopted files (preserving the spec/implement
  phase boundary), and the gate-coupled lockstep set (manifest, scaffold mirrors,
  enforcement-test expectations, provenance testdata, AGENTS.md/README lines) lands as one atomic
  commit so no pushed commit leaves the pin-enforcement gate inconsistent (a manifest-vs-test-
  expectation mismatch fails `make check`).
- Commit the change's spec artifacts BEFORE adopted implementation commits — or rebase immediately
  while the branch is unpushed — so history preserves spec-before-implementation ordering. Repair
  is trivial pre-push (commit + rebase); unrecoverable once pushed.

### Artifact and checkbox reconciliation

- When work lands as a dedicated commit before tasks.md is authored or updated, reconcile the
  checklist against that commit's actual file set: grep tasks.md for unchecked items whose files
  appear in the commit's diff. Unchecked-but-complete markers are fail-closed drift (they block
  archive/resume gates) and reviewers must flag them.
- Tasks generated by tooling may reference external tools that do not exist in this repo (the
  openspec CLI's source lives elsewhere; it is invoked by `uf init` via initSimpleTool). Mark such
  tasks N/A and adapt them to what is implementable: .openspec.yaml, scaffold templates, and
  command files such as uf.finale.md.

### SHA citation hygiene

- Commit SHAs written into governance artifacts (CHANGELOG entries, spec annotations,
  proposal/design text) go stale the moment the feature branch is rebased: re-picked commits leave
  every in-repo citation pointing at a reflog-only orphan that will not exist on the merged PR,
  breaking rollback paths documented against those SHAs.
- At /uf.finale — or immediately after any rebase, while the branch is unpushed — grep the change's
  governance artifacts for hex SHA patterns and verify each with `git rev-parse --verify
  <sha>^{commit}`. Prefer describing lockstep commits by purpose in living documents; keep exact
  SHAs in the PR body, which can still be edited.

### Fix-loop claim invalidation

- Fix-loop iterations that adopt reviewer-requested refactors or doc corrections silently
  invalidate spec-artifact and CHANGELOG claims written against the base diff ("no existing X
  changes", "the only edit is Y", per-section enumerations). After every fix-loop commit, re-diff
  each enumerated claim against the cumulative base..head diff, and amend the unarchived OpenSpec
  delta (or add tasks) for any scope expansion before the next iteration or archive.
- A change's own factual claims must be true at merge (content pack FA-001). When reviewer
  feedback exposes a gap the CHANGELOG claims as covered, the spec-scope defense ("FR-NNN
  intentionally scoped the siblings to X") does not warrant deferral: either make the claim true
  by porting the already-shipped semantics — amending the unarchived delta so the port traces to
  spec — or correct the claim; deferring leaves a false changelog claim plus the gap.

## History

- 2026-09-29 — traceability basics (issue-pr-traceability): openspec-generated tasks referencing
  external tools marked N/A and adapted to repo-local surfaces; byte-identical mirror sync for
  uf.finale.md and openspec templates established as a commit obligation.
- 2026-10-11/12 — commit-scope cluster from review-council cases: unrelated fixes on chore
  branches, reverts on their own `opsx/revert-*` branches, no bundling of feature + revert + spec
  amendment, working-tree diffs reviewed as single commits.
- 2026-10-15 — verification hygiene: `gh issue list` paginates (~30 newest per page); verify
  referenced issues with `gh issue view <N> --json state` before flagging stale references
  (website issues #234/#262 were open despite being off page 1).
- 2026-10-16/17 — PR 745 (unleash-deterministic-tools): five-round fix-loop review exercising the
  scope and staging rules in practice (retro-staged plugin files, in-session gate change ratified
  by a maintainer comment on the PR); previewed the claim-invalidation problems codified on PR 761.
- 2026-10-19 — pin-bump adoption sequence on fix-triage-issue-dispatch-docs: a maintainer-approved,
  governance-gated @opencode-ai/plugin 1.19.0 bump was adopted into the in-flight change and four
  failure modes surfaced in one day — untasked commit sequencing (design D7 deferred the
  question), lockstep commit 0868c22d landing while spec artifacts remained uncommitted (head_sha
  pointed at an implementation-only commit), task 3.4 unchecked despite shipped mirrors (flagged
  by four reviewers independently), and SHA citations orphaned when the rebase re-picked 0868c22d
  as c3b24ca6.
- 2026-10-19/20 — PR 761 (fix-triage-issue-dispatch-docs) feedback triage and fix loops produced
  the claim-accuracy rules: FA-001 enforcement (only triage-issue §2.3:283-302 carried
  transient/permanent/all-skip semantics while CHANGELOG lines 923-924 claimed four-command
  coverage; correct resolution was porting the semantics, not a follow-up), and fix-loop
  invalidation (the proposal's "only plugin-side edit" claim falsified by the readRunFiles
  extraction and assessmentFieldMarker hardening; per-section CHANGELOG claims failed for
  review-pr, which finalizes directly via finalize_review_dispatch in §5b and is single-mode per
  FR-005).

## address-feedback-20261026T215709-jay-flowers

When address-feedback dispatches twin items that split one root cause across file scopes, the author must treat the twins as one atomic change set and judge each item complete against the root cause, not the item's named files. Verified on PR 839 (2026-10-26, feedback items 4 and 5): the unconditional '/uf.unleash re-run resumes from its durable state' claim is replicated at eight sites in one PR (command file, scaffold mirror, spec delta requirement, spec delta re-run scenario, design D4, design Goals, tasks.md task 1.3, proposal What Changes item 4); item 5 names only the command/mirror pair, item 4 the spec surfaces. An author fixing item 5 in isolation passes TestEmbeddedAssets_MatchSource — item-scoped verification goes green — while the PR's own OpenSpec delta still asserts the false resume semantics; since deltas are the durable behavioral contract that later changes validate against predecessor change files (not the main registry), the contradiction outlives the review cycle. Process rule: when a dispatch's overlap notes name sibling items sharing a root cause, resolve all of them in one commit sweep and re-run the shared verification (drift test plus spec-to-command consistency) across the combined scope before marking either item addressed. Complements the authoring recipe in uf-workflow-20261026T214955-jay-flowers and the reviewer check in uf-workflow-20261026T182020-jay-flowers, which cover the fix content and the review detection, not the twin-item completion semantics.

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

## changelog-conventions-20261028T173422-jay-flowers

When a spec artifact pins an exact output format by citing a sibling change as precedent, the pinned format inherits only that sibling's metadata shape, and conditional convention elements get silently dropped. Verified on port-uf-rebase-pr spec review iteration 2 (2026-10-28): tasks.md task 3.4 and the spec's Documentation-updates requirement pinned the CHANGELOG entry's final reference line as (Spec: ...) + (Docs: ...), citing the replicator-version-floor entry as the format precedent — but replicator-version-floor carries no originating_issue in .openspec.yaml, so its entry correctly lacks a Fixes/Closes reference, while this change carries originating_issue: 851 and repo convention (five shipped precedents: review-voice-pack #657, spec-review-per-finding-gate #777, ts-plugin-coverage-gate #780, spawn-subtask-classification-params #830, fix-review-dispatch-correlation-release #794) requires `Fixes: #NNN` in the final line when .openspec.yaml records an originating issue. Reviewer check: whenever a spec pins a format by precedent, diff the pinned elements against every convention keyed to the change's OWN metadata (originating_issue, docs-gate issue numbers, website-sync issue) rather than only against the cited sibling — a precedent with a different metadata shape transfers an incomplete template.

## ci-integration-20261019T134427-jay-flowers

When consuming a sibling repo's reusable GitHub Actions workflow, pin it by the full 40-char merge-commit SHA per org constitution Principle V — even when the publisher's own consumer docs recommend pinning to a release tag (gaze's ci-integration guide suggests tag pins; tags are mutable and constitutionally insufficient, and the org constitution supersedes hero-repo docs on conflict). Record the provenance in the consuming change's design.md: the source PR number, the merge SHA, and a verification run ID (gaze-ai-report: PR #300, SHA c133b118..., verified by gaze run 39239267809). This satisfies CI-002 authoring-time verification without API access at review time. Repo precedent (openspec/specs/ci "Reusable Workflow Pinning") further expects such SHAs to be managed by dependabot's github-actions ecosystem, which updates reusable workflow `uses:` refs the same as action pins. Add a version comment when a tagged release containing the workflow becomes available (e.g. `# v2.3.0`) — a comment-only refinement that does not move the pin.

## command-porting-20261028T202829-jay-flowers

Porting a verified personal global command into a UF repo's command set is a repeatable five-surface pattern, verified end to end on port-uf-rebase-pr (branch opsx/port-uf-rebase-pr, 2026-10-28, originating issue #851). First, stage the source command inside the repo as git-excluded scratch input (.local-sources/ via .git/info/exclude, never a deliverable) because delegated child sessions cannot read paths outside the workspace root. Second, port following the repo's canonical command conventions — uf.review-pr.md shaped frontmatter description, protect block, session-resume guard, argument validation before any tool call, phased execution, and a guardrails section. Third, replace hand-rolled git choreography with the deterministic plugin tools (git_fetch, git_rebase, git_rebase_abort, git_push_force_with_lease) per determinism pack DE-001 rather than paraphrased bash. Fourth, mirror the command byte-identically into internal/scaffold/assets/opencode/commands/ and register it in scaffold_test.go's expectedAssetPaths so uf init deploys it and the embedded-asset drift tests stay green. Fifth, update every documentation surface in the same change — AGENTS.md command table row and Project Structure command-count bump, docs/usage.md, docs/architecture.md, and a CHANGELOG entry carrying (Spec: openspec/changes/<name>/, Fixes: #NNN) per the repo's changelog convention. Destructive-operation safety rules ride along with the port unchanged: force-push only with --force-with-lease and only to the PR head branch, fail closed on ambiguous conflict resolution, and never merge, approve, or close the PR.

## commit-scope-20261025T185038-jay-flowers

Multi-iteration review councils accrue untracked Dewey learnings after the last fix commit, and the diff under review silently undercounts them. PR #815 iteration 4: the reviewed diff (captured at head 6852e52) carried 14 .uf/dewey/learnings/*.md files (newest timestamped 13:35), while the working tree held 25 dated that day — the 14:53-17:15 batches (between-iteration fix work, docs-issue filing, and iteration-4 child-reviewer proposals) were untracked, and the parent session's own review context repeated the undercount ("14 dewey learnings"). Because AGENTS.md commit scope requires workflow learnings to ride the feature PR while forbidding git add -A / git add . on feature branches, the explicit-staging discipline stages the learnings the author knows about and silently drops the post-head delta. Recipe: before /uf.finale, list .uf/dewey/learnings/ filtered to the change's working-date range and compare against the PR's committed set (the diff's changed-files list); stage the delta explicitly in the final pre-PR commit so the reviewed and submitted learning sets match, and derive any learning count cited in review context from the directory, not from the last commit's memory.

## commit-scope-20261027T132018-jay-flowers

Dewey learning vault flushes blur the commit-scope boundary: when a feature PR stages .uf/dewey/learnings/*.md wholesale, the staging step does not distinguish learnings produced during the current change's workflow (which AGENTS.md's commit-scope rule carves into the feature PR) from prior changes' retrospective learnings left uncommitted in the vault — dated before the change directory's created date and referencing earlier PRs. Observed in unbound-force/unbound-force PR #841 (opsx/unleash-interactive-clarify, reviewed 2026-10-27): 10 of 15 staged learnings were this change's own, while 5 (all timestamped 2026-10-24T16:06, referencing PR #815's workflow) predated the change's 2026-10-26 creation and rode along. Detection is cheap at review time: compare each learning file's created_at frontmatter (or filename timestamp) against the change's .openspec.yaml created date, and grep learning bodies for other PR numbers. The learnings are legitimate knowledge capture either way — the fix is procedural, not removal: either record the intentional vault flush in the PR description, or land stray prior-work learnings on a separate chore branch so the feature PR's learning set stays workflow-scoped.

## config-migration-20261102T001503-jay-flowers

Cutover issues that flip configuration defaults across an organization are strongest when they bind three resilience elements into the tracker itself (pattern observed in unbound-force issue #807, OpenCode v2 Phase 5): (1) explicit pre-start gates tied to upstream stability signals (plugin API stable, no open critical compatibility bugs, prior-phase dogfood complete) so the cutover cannot begin on an unstable target; (2) an all-at-once per-file conversion rule — a file using any new-shape field is read as the new shape wholesale, never mixed — which eliminates ambiguous parse states during staggered per-repo migration; and (3) a rollback mapped to revertible commits plus a security-fixes-only support branch cut from the pre-cutover commit with a defined archival window (90 days). When config shapes change, explicitly re-adding security-relevant ask rules in the new shape (e.g., the external_directory ask rule preserving the v1 security posture) prevents silent security-posture regression, because the new format's defaults may not preserve the old format's deny-by-default behavior.

## delegation-20261028T202836-jay-flowers

In delegated child sessions the read tool hangs indefinitely on paths outside the workspace root — it does not error, it stalls the entire run. Verified on port-uf-rebase-pr (2026-10-28): the source command lived at ~/.config/opencode/commands/resolve-branch-conflict.md, unreachable from the delegated child, so the orchestrator staged a byte-identical copy at .local-sources/resolve-branch-conflict.md (git-excluded via .git/info/exclude) and instructed the child to read only the staged copy. The change's task 4.3 then verified the staging left no residue forensically: no tracked files, no blobs on any ref, no commits, and no file-level references to .local-sources/ in any shipped artifact. When delegating work that consumes material outside the workspace, stage that material inside the repo under a git-excluded path before spawning the child, and verify the exclusion leaves no repository residue before the PR.

## documentation-gate-20261028T231753-jay-flowers

CHANGELOG verification-evidence figures go stale when a review fix-loop adds tests after the entry is written. The derive-per-run-timeout entry (authored at tasks 8.2/9.3) cites plugin coverage of 95.27% statements / 88.1% branches, but council fix-loop iteration 1 then added six test groups and the final post-fix-loop run measured 95.35% / 88.23%. When a change's council fix-loop runs after the CHANGELOG entry records its verification outcome, the coverage and test-count figures must be refreshed at the final verification pass — or the entry should claim floor-clearing rather than precise values — because the CHANGELOG is the permanent evidence record and tasks like 9.3 explicitly route verification outcomes into it.

## gh-cli-20261102T194527-jay-flowers

When a spec or change re-sources an existing field from a new wire vocabulary (e.g. ci_checks `status ← gh state`, uppercase SUCCESS/PENDING, replacing fixtures that spoke lowercase CheckRun-style "completed"), enumerate every downstream comparison written against the old vocabulary before freezing the consumer side. A frozen output *shape* ("{name, status, conclusion} unchanged") is not a frozen value *vocabulary*: the spec's own scenario output (status: "SUCCESS") fed into the untouched consumer (`check.status !== "completed"`, review-dispatch/index.ts:8030) yields ci_pending=true on fully green PRs. Verified in opsx/fix-uf-finale-ci-poll-gh-schema spec review: the consumer and the fixtures (fetch-pr-review-context.test.ts:271-274) still speak the never-verified lowercase vocabulary. The companion failure mode: exit-code-intolerance facts verified for one capability (gh pr checks exits 8 pending / 1 failing, JSON still on stdout) must be applied to *every* call site of that command in the same change, or the stated goal ("eliminating the degradation") silently holds only for green PRs.

## issue-triage-20261101T215852-jay-flowers

Governance packs in the unbound-force meta repo carry self-describing design stances in-file that later issues can silently reverse. The meta-prompt convention pack (.opencode/uf/packs/meta-prompt.md, the issue #888 deliverable) documents three stances: a header calling it a "repo-local governance pack (not a scaffold asset)", deferral of determinism rules to determinism.md, and a Custom Rules note that it "ships no -custom.md companion" because project-specific rules are incorporated by revising the pack through a governance change. Issue #889 (slice 2) proposes deploying that pack via uf init as an alwaysDeployedPacks entry with a meta-prompt-custom.md initial-deployment template, reversing the first and third stances without acknowledging them. Triage practice: when an issue changes a file's deployment or distribution status, cross-check the target file's own header and Custom Rules notes for documented design decisions the change would reverse, and require the implementing change to revise those in-file statements in the same increment so the file's self-description never drifts from its deployment reality. determinism.md carries the same repo-local header and marks the boundary between repo-local and scaffolded governance packs.

## issue-triage-20261101T215902-jay-flowers

Slice-deferral by issue number creates a traceability contract between specs. When a shipped change defers named items to a numbered follow-up issue (example: openspec/changes/model-matrix-delegation SC-FR-007 defers both the .opencode/agents/model-matrix-classifier.md subagent file and the meta-prompt pack to slice 2, issue #889), triage of the follow-up issue must diff its enumerated acceptance criteria against the source spec's deferral list. Items recorded as deferred-to-this-issue but absent from the issue's scope (the classifier agent file in #889) become untracked once the issue closes — a silent zero-waste violation. Remedy: before validating any slice issue, query the prior change's specs/ directory (Dewey semantic search on the issue's asset names) and flag omitted deferred items for either inclusion in scope or an explicit re-deferral with new tracking.

## issue-triage-20261101T222239-jay-flowers

Unbound Force issue-triage pattern for deferred-scope follow-up issues: verifiability rests on three traceability anchors — the parent story's acceptance criterion quoted verbatim, the delivering PR that shipped the partial capability, and the design.md Non-Goals entry that recorded the deferral. Optional items requiring a different spec tier (e.g., CI changes need their own spec per AGENTS.md) are correctly self-annotated as out-of-scope ("needs its own spec") and are best formalized by a split recommendation extracting them into dedicated tracking issues, rather than treated as scope defects in the parent issue. Documentation-issue gates (docs-labeled issue in the current repo plus unbound-force/website issue per the Cross-Repo Documentation rule) attach to the implementing PR of a user-facing wiring change, not to the tracking issue itself — their absence from a tracking issue does not affect triage validity. Verified triaging #869 (uf gate harness wiring, parent #514, delivering PR #582, deferral in openspec/changes/uf-gate/ design.md Non-Goals).

## issue-triage-20261101T222241-jay-flowers

Issue-triage pattern (Guard lens): follow-up issues that complete a deferred acceptance criterion sometimes carry the deferred work's leftovers as inline "Optional" scope. When an optional scope item touches a protected gatekeeping value — coverage ratchets, CI enforcement, severity definitions, thresholds — recommend extracting it into its own tracked issue even when the author annotates it "needs its own spec". The annotation documents intent, but the issue's scope list is what implementers execute; an inline optional gate item invites bundling a gate-value change into unrelated wiring work. Verified instance: unbound-force issue #869 (uf-gate FullSend wiring) lists the internal/gate CI coverage ratchet (documented 90.7%, not enforced) as optional scope; the author's own annotation marks the correct boundary, and extraction makes that boundary structural rather than prose-only.

## issue-triage-20261101T225417-jay-flowers

Triage pattern (unbound-force governance): a follow-up issue that converts a documented determinism trade-off into actionable work is VALID by construction when four anchors verify. (1) Bidirectional traceability: the originating change's constitution-check section records the trade-off and points at the follow-up issue number — e.g. openspec/changes/update-run-pipeline-plan/proposal.md Principle VI reads "PASS (trade-off documented)", names the deferred mechanical steps (lines 209-214), and ends "tracked in #842" (lines 220-221). (2) The deferred items are concretely named deterministic procedures (parsing, git/gh choreography, verification loops) that determinism.md DE-001 [MUST] and Constitution Principle VI require be extracted to executable tools with tests — so the requested work is governance-mandated, not aspirational. (3) Staleness check via grep, not memory: search the target plugin/lib for the distinctive markers (e.g. "paused at:", "[BLOCKED:") and list active openspec/changes/ — producer-side renderers (unleash-templates.ts renders the "## /uf.unleash paused at:" heading) existing without consumer-side tooling confirms the gap is real. (4) The zero-waste rule is the compliance mechanism: a Conflict-Resolution-documented deferral must map to actionable work, and the tracking issue IS that mapping. Classification: category "enhancement" (behavior-preserving internal quality work — user-visible command behavior is unchanged, only its execution mechanism), objectivity "objective" (verifiable against proposal, command prose, packs, and plugin tree). Split is unnecessary when sub-items share one origin trade-off, one command, and one integration point — the issue checklist is the decomposition. Implementation note for the follow-up change: each prose→tool increment must carry a seam-verification task per DE-007 (registration surface, documented output shape, round-trips).

## issue-triage-20261102T001443-jay-flowers

CHANGELOG entries that name their unit-test surface — the test file plus the enumerated covered behaviors — make a change's regression-protection claims verifiable from the change record alone. The rebase-upstream-before-push entry (unbound-force/unbound-force CHANGELOG.md, tracked by issue #810) lists `.opencode/test/uf-finale.test.ts` covering upstream remote preference, origin-only fallback, symbolic-ref failure falling back to `main`, the offline `BASE_SYNC_FETCH` envelope, the `BASE_SYNC_COUNT` envelope, and ahead/behind counts; each enumerated behavior maps 1:1 to an actual test in the file's `describe("uf_finale_base_state")` block (verified by grep during triage). Triagers and reviewers can confirm coverage claims with one targeted grep of the named file, and any gap between claimed and actual tests surfaces immediately. Authoring rule: when a change record summarizes new tool behavior, name the test file and the behaviors it pins.

## issue-triage-20261102T003327-jay-flowers

OpenCode v2 migration phase trackers (umbrella #797) are filed centrally in the unbound-force/unbound-force meta repo while their issue bodies use "this repo" to mean the target sibling repo (#802 targets dewey, #803 targets gaze). Body claims can contradict the filing repo's profile — #802 says "No plugins in this repo", but the meta repo itself ships .opencode/plugins/ (invoke-agent, review-dispatch, uf-workflow, uf-finale). When triaging these trackers, resolve scope from the title's repo prefix, the Goal section, and the umbrella reference — not from the repository hosting the issue. Their done-when criteria (target repo works under both v1 and v2 binaries on the same committed tree; compat bugs filed upstream and linked) stay objective and testable against the target repo, so the placement quirk alone does not justify NEEDS-CLARIFICATION.

## issue-triage-20261102T003332-jay-flowers

Documentation-gate and content-pipeline obligations in an umbrella-migration issue family bind to the phase that lands user-facing changes, not to verification-only phase trackers. Issue #802 (Phase 3 — dewey: OpenCode v2 verification pass, umbrella #797) is the precedent: its scope mandates running the repo under the v2 binary with the existing v1-shaped config unchanged, defers native-shape conversion to the Phase 5 cutover (umbrella decision D1), and routes any discovered breakage upstream (filed against opencode, not fixed in-repo). A phase whose done-when criteria require the same committed tree cannot change CLI surface, agent capabilities, installation steps, or workflows, so CHANGELOG/AGENTS/README updates, docs issues, and blog/tutorial opportunities attach only at the conversion phase (and blog coverage of the migration itself belongs to the umbrella, not a per-repo phase tracker). When triaging migration phase trackers, check the done-when criteria for a tree-change exclusion before applying documentation checklist items — the internal-only exemption extends to verification work that leaves the committed tree untouched.

## issue-triage-20261102T003354-jay-flowers

Triage of migration issues should verify that security-relevant motivations have matching security-relevant scope. unbound-force issue #801 (OpenCode v2 migration, Phase 2, triaged 2026-11-01) cites "internal/setup/setup.go currently installs latest opencode unpinned" as the reason dual-runtime support must land first, yet its proposed v2 install path (opt-in flag until the Phase 5 default flip) does not specify whether the new path pins a version — the unpinned supply-chain posture would silently carry into the replacement path unless pinning becomes an explicit acceptance criterion in the spec. When an issue body names an unpinned or unverified download as a problem, the fix scope should name the pinning or integrity verification that replaces it.

## issue-triage-20261102T003400-jay-flowers

Phase-child issues under a migration umbrella justify bundled scope when their items are causally linked through the repository's verification systems. Triage signal from unbound-force#801 (Phase 2 of the OpenCode v2 migration, umbrella #797): a scaffold dual-emission change bundles the embedded-mirror dependency pin, the doctor check that learns the pin, the provenance-fixture update, the drift-test extension asserting both emission shapes, and the opt-in v2 installer path — each item either enables or verifies another (pin addition → doctor learns pin → provenance fixture updated; emission gating → drift tests assert both shapes). Deliberate workstream consolidation (here incorporating #714 workstream 3 under the umbrella's phase structure) is reorganization, not duplication of the parent — confirm via the umbrella's own phase-tracking checklist. Recommend splits only when a bundled item can ship and be verified independently; a single "Done when" criterion binding all items (uf init works on v1 and v2, enforced by drift tests) is the signal to keep the bundle intact.

## issue-triage-20261102T004300-jay-flowers

Triage of unbound-force#803 (gaze, Phase 3 of OpenCode v2 umbrella #797) confirmed that migration-phase issues adapt scope per sibling surface rather than copying boilerplate: replicator's phase (#804) carries agent-kit dual-emission because its init scaffolds consumer files, while gaze's phase (#803) is scoped as config-only verification (quick/opsx tier expected) with a single-axis done-when — dual-binary compatibility on one committed v1-shaped tree plus upstream links for any non-plugin-surface breakage. Both variants share the structural markers that make them VALID: umbrella reference, migration label, explicit phase exclusion deferring native-shape conversion to Phase 5 (umbrella D1), and pre-classified failure ownership (upstream v2 compat bug, not a local workaround). When triaging phase issues under an umbrella, verify that scope differentiation between sibling phases is deliberate by checking the umbrella's phase tracking list, rather than flagging the lighter-scoped sibling as incomplete.

## issue-triage-20261102T011341-jay-flowers

Documentation issues for merged spec-driven changes can be triaged objectively via checklist-to-FR traceability: verify that each "what needs documenting" checklist item maps to a requirement or scenario in the referenced spec delta. Issue unbound-force/unbound-force#778 (docs for the fix-dispatch-verdict-derivation change) exemplifies the pattern — all six checklist items map onto FR-009 (vote-derived workflow verdict: feedback split-panel ACCEPT, no-success pass-through), FR-010 (triage majority), FR-011 (council/test-review non-regression), and FR-012 (severity-derived verdict_reason/advisories) in openspec/changes/fix-dispatch-verdict-derivation/specs/dispatch-finalization/spec.md. A checklist item with no FR anchor signals either out-of-scope content or a missing spec requirement — both worth surfacing at triage time. Related structural check: cross-repo docs counterparts (e.g. unbound-force/website#316 citing #778 as upstream) are complementary trackers, not duplicates.

## issue-triage-20261102T013452-jay-flowers

Documentation requests for a shipped change must be triaged against every open documentation tracker for that change across BOTH the code repo and the website repo, not just same-repo keyword matches. Observed triaging unbound-force/unbound-force#767 (tutorial: stranded-dispatch recovery): the tutorial's five sections mapped completely onto existing open trackers — the same-repo docs issue #766 ("docs: review-dispatch recovery tools and consolidation changes") and the website repo's user-facing docs issue unbound-force/website#313, whose stated scope matched the outline near-verbatim (correlation_id from a fresh parent session, choosing discard_orphaned_submissions vs redispatch_failed_runs, consolidate_dispatch re-run with orphaned_submissions_excluded warnings) — with partial overlap in #808 (correlation-lifecycle docs). Procedure: enumerate the underlying change's open docs issues across repos, map each section of the requested document against candidate scopes, and when every section maps, classify as duplicate and fold the genre requirements (audience, narrative structure, prerequisites) into the surviving tracker. Genre differences (tutorial vs reference) are presentation choices within one documentation deliverable, not new content scope; zero-waste mandates favor one consolidated tracker per deliverable.

## issue-triage-20261102T014423-jay-flowers

Deferral-to-tracked-issue pattern (observed in unbound-force/unbound-force#742): when a review-council fix loop defers a recommendation by maintainer decision, the follow-up issue stays auditable when it carries four elements — the trigger condition ("when #716 closes"), the exact target action ("file an epic-level blog issue in unbound-force/website"), the verifiable evidence list the future work draws on (ceremony-reduction counts, LOC/tool counts, dated constitution amendment, design decision reference), and machine-checkable provenance (curator run id + dispatch correlation id). With those elements, the deferred work's factual claims can be re-verified against recorded artifacts instead of reconstructed from review-thread archaeology, so the eventual content satisfies the content pack's fact-checking rules (FA-001/FA-004) by construction.

## issue-triage-20261102T021409-jay-flowers

In the unbound-force meta repo, instruction text that hard-codes ordinal constitution-principle counts (e.g., "the four org principles (I, II, III, IV)" in .opencode/agents/constitution-check.md) goes stale on every constitution amendment, and because live .opencode/ files are drift-enforced byte-identical with internal/scaffold/assets twins, the fix cannot ship on a feature branch — it requires a chore/uf.init-sync-style scaffold-sync branch updating both copies. When triaging documentation issues that surface such gaps, recommend splitting the scaffold-sync work item into its own issue so each work stream maps to exactly one PR and branch type, and so docs-only work is not blocked behind a scaffold-sync window.

## issue-triage-20261102T023652-jay-flowers

Documentation-tracking issues in the unbound-force org accumulate scope updates from related OpenSpec changes via comments — read the full comment thread before assessing duplication or staleness. Issue unbound-force/unbound-force#710 (uf-finale plugin docs) demonstrates the pattern: the later fix-tui-git-output-leak change threaded its documentation requirements (envelope-only tool output, uf_finale_stage {fileCount, files} return shape, silent uf_finale_ci_poll) into the existing open docs issue as a scope-update comment, with the cross-repo website tracking issue (unbound-force/website#306) referenced inline. Sibling docs issues from the same deterministic-tool migration program (#739 unleash migration + unleash summary, #810 base_state gate) document distinct tool/artifact scopes and are siblings rather than duplicates — distinguish them by the specific tools each issue enumerates (e.g., #710's 8-tool list excluding uf_finale_base_state), not by shared "uf.finale docs" keywords.

## issue-triage-20261102T023654-jay-flowers

Open documentation-tracking issues in unbound-force act as living behavior records: when a later change alters behavior that an open docs issue was filed to document (fix-tui-git-output-leak switching uf-workflow/uf-finale tool handlers to JSON-envelope-only output, uf_finale_stage returning {fileCount, files}, and silent uf_finale_ci_poll), the later change posts a scope-update comment to the existing issue (unbound-force/unbound-force#710, tracking the finale-token-reduction extraction) instead of filing a competing docs issue, and the originating change's tasks.md records the supersession inline ("superseded by fix-tui-git-output-leak: envelope-only output"). A triager therefore has two corroborating surfaces confirming the scope update is legitimate consolidation rather than scope creep. Sibling docs issues covering different increments of the same tool surface (#739 Increment 2 of #716, #810 uf_finale_base_state) are follow-ups, not duplicates, and the website twin (unbound-force/website#306) tracks cross-repo docs separately per the established documentation-gate pattern.

## issue-triage-20261102T024327-jay-flowers

Text-anchor injections into tool-generated files break silently on upstream regeneration: anchors stop matching and nothing errors. unbound-force's /uf.init post-init injections into openspec-generated skills/commands drifted this way across the openspec 1.2.0-to-1.14.1 gap (issue #713), and generatedBy markers made the drift objectively verifiable at triage time. When triaging scaffolded-asset upgrade issues: (1) check the generatedBy marker against the installed tool version, (2) require an anchor reconciliation plan, (3) treat author-designated "workstreams" living in disjoint subsystems as split candidates, and (4) distrust hardcoded counts inside fix instructions — #713's "the constitution has FOUR principles" was already stale against the six-principle v1.4.0 org constitution amended the day after the issue was filed.

## issue-triage-20261102T031741-jay-flowers

Line-reference drift in prose→tool extraction issues has a benign flavor that complements the #675 gotcha (misstated branch point): sibling extractions under the same parent epic shrink the host command over time, so a cited range can exceed the current file length and hold entirely unrelated content — issue #667 cited uf.finale.md lines 392-454 for PR body assembly, but the file is now 399 lines with that range holding the Branch Safety block, while the assembly prose lives in section 6 (~lines 210-260: "Closes #<N>" at 236, "Template mapping" at 248). The issue remains VALID because its substantive description matches the relocated prose. Rule: the content diff, not the line numbers, is the validity determinant — stale references with accurate substance get a re-location note for the implementer; only misstated load-bearing details block. Two spec-phase corollaries from #667: (1) tool sketches under-cover inputs the prose gained after filing (unleashSummary preferences, the review-council Known Issues section, templateSections) — the acceptance criteria are the binding contract and full section parity must be enumerated at spec time; (2) when a sketch has the new tool re-reading a file an existing input-gathering tool already returns (generate_pr_body re-reading .github/PULL_REQUEST_TEMPLATE.md vs uf_finale_pr_context's templateSections), reconcile at spec time to avoid duplicated reads and two sources of truth for template detection.

## issue-triage-20261102T032200-jay-flowers

Epic-child issue triage: a duplicate-issue search is insufficient, because later-phase changes under the same epic can deliver a child issue's scope under different tool names and plugin placements while citing only the epic number (originating_issue), leaving issue-level duplicate checks empty. Verified case: unbound-force issue #666 (wait_for_ci + check_mergeability in uf-workflow, parent epic #659) was delivered as uf_finale_ci_poll in the uf-finale plugin by openspec/changes/finale-token-reduction (Phase 3 of #659, all tasks complete, spec-review and code-review passed), leaving the issue stale-but-open. Triage verification pattern for epic-child issues: (1) grep the proposed tool/capability names repo-wide; (2) read the target command/plugin files to identify the current mechanism; (3) enumerate openspec/changes/ active and archive/ entries and match .openspec.yaml originating_issue against the issue's parent epic; (4) confirm tasks.md completion markers before treating the issue's scope as unimplemented.

## issue-triage-20261102T041007-jay-flowers

Cross-repo scaffold-update rollouts tracked in a meta repo triage as VALID coordination umbrellas even though no code lands in the meta repo: unbound-force/unbound-force#591 ("Update scaffolded files in complytime repositories") executes as per-repo PRs in the target organization, an established org-wide chore pattern (replicator issue #52 uf. namespace sync, website PR #169 "chore: update uf scaffolds", complytime-demos PR #80, complyctl PR #849). Triage checks that make this assessment reliable: (1) the remaining-target repository list must be enumerable — the first-triage comment supplied it; (2) related open scaffolding defects (org-content leakage #526/#527/#530, schema/config misalignment #528, stale pre-uf.* command references #589) are watch-items for the rollout, not duplicates of it; (3) the issue's "review the proposed changes and adapt what is necessary" checklist step is the security control that keeps those known defects and silent customization loss (learning scaffold-customization-20261102T024333) out of external adopter repos — per-PR review must exercise it (assert no org-specific leakage, uf.* command prefixes, schema/config alignment, deliberate KEEP/DROP of local customizations) rather than mechanically accepting uf init output.

## issue-triage-20261102T041011-jay-flowers

Umbrella issues that refresh scaffolded files across external adopter repositories (running `uf init` in every repo of another org) are valid tracking tasks but carry a sequencing dependency the triage should surface: `uf init` overwrites tool-owned files with the source repo's current embedded content, so open scaffold-content defects ship verbatim into every refreshed repository. For unbound-force issue #591 (complytime refresh), the open defects referenced in its thread — #526/#527/#530 (UF-org framing and constitution leaking into external adopters, content-portability CP-001–CP-003 violations), #528 (schema deployed without aligning the consumer's openspec/config.yaml), and #589 (scaffolded skills referencing pre-`uf.*` command names) — would each require the same manual correction across the ~11 remaining repos if refreshed before the fixes land, followed by a second refresh pass afterward. The issue's "review the proposed changes and adapt what is necessary" step covers interim corrections, so the task itself stays VALID; the sequencing note is an efficiency recommendation for the execution plan, not a validity blocker.

## issue-triage-20261102T041013-jay-flowers

Cross-repo scaffold-sync sweeps filed as task issues in a meta/tooling repository (e.g., unbound-force/unbound-force#591 "update scaffolded files in complytime repositories") are valid tracking issues but cannot be implemented by a code agent dispatched against the meta repo — the executable work lives in each downstream repository. Established execution pattern: per-repo issues/PRs run `uf init` and adapt the diff (replicator #52/#53 for the uf.* command namespace rename; complytime-demos PR #80 and complyctl PR #849 for the complytime org), with the meta issue serving as the umbrella tracker. When triaging such issues: (1) mark VALID as a tracking artifact, (2) enumerate the target repositories in the assessment, (3) route implementation to per-repo execution rather than the meta repo's create-PR next step, and (4) check for open scaffolding bugs in the tool before endorsing the sweep — unfixed scaffold defects (org-framing leaks into external repos, stale pre-uf.* command references, schema installed without aligning consumer openspec/config.yaml) mean each `uf init` output requires human review-and-adapt per repo, not mechanical merge, so that review gate must stay in the sweep checklist.

## issue-triage-20261102T041756-jay-flowers

Deferred acceptance criteria can acquire two trackers: a follow-up issue filed when the deferral was noticed during PR review, and a different issue number later named in the delivering change's design doc (Non-Goals section). Keyword duplicate searches over issue text miss this fork because neither issue references the other — the cross-reference lives only in the design doc. When triaging an issue that cites a design doc's non-goals as its provenance, read that section for a named tracking issue number and reconcile before scheduling: the design-doc-named tracker is canonical; the earlier issue closes as duplicate or keeps the remainder scope. Observed triaging unbound-force #584 (tracks AC#6/AC#7 deferred from #514, filed 2026-09-08): prior learning issue-triage-20261101T222235-jay-flowers records design.md Non-Goals naming #869 for the same harness wiring while the provided keyword duplicate search returned zero candidates.

## issue-triage-20261102T044029-jay-flowers

Triaging issues that cite openspec/changes/<name>/ artifacts is branch-sensitive: the artifacts live on the feature branch (the open PR), not necessarily in the current working tree. While triaging unbound-force issue #583 ([Docs] uf gate command), a glob showed openspec/changes/uf-gate/ absent, no internal/gate/ package, and no gate command in cmd/ — because the working tree was on an unrelated branch (opsx/host-fallback-provenance) while PR #582, carrying both the command and its spec artifacts, was still open. An empty glob in the working tree is not evidence that a cited artifact or feature is missing; confirm via the PR record (Dewey-indexed PR content or the review context) before concluding a citation is stale.

## issue-verification-20261016T191149-jay-flowers

Issue-linkage instructions in completed task records can go stale mid-iteration when a sibling change closes the target issue. In the unleash-deterministic-tools review (2026-10-16), task 8.3 required PR #745 to emit `Closes #707` and called #707 "the open unleash-summary persistence request", but `gh issue view` showed #707 closed as COMPLETED at 12:06:55Z that day — before the docs issues (13:06Z) and the round-2 fix loop (15:27Z) — most plausibly via the sibling persist-unleash-summary change targeting the same issue. GitHub closing keywords no-op on already-closed issues. When reviewing or composing PR bodies with `Closes #N` linkage, verify the issue's state/stateReason/closedAt at review/composition time, not just at task-authoring time; if the issue already closed, reword the reference to `Refs #N` and note the prior closure rather than reopening.

## opencode-v2-migration-20261102T003021-jay-flowers

Migration-phase issue pattern verified while triaging unbound-force#804 (replicator Phase 3, OpenCode v2 umbrella #797): a per-sibling phase issue is operable and verifiable when it inherits the umbrella's locked decisions verbatim and pins three things. (1) Same-committed-tree compatibility: the repo must run under both binaries with one v1-shaped config (v2 auto-normalizes in memory without rewriting files; no plugins) — umbrella D1 — which prevents config forks during the transition window. (2) Version-gated dual-emission in the scaffold: the init command emits v1-shaped files for v1 runtimes and v2-native output when v2 is detected, with drift tests covering BOTH shapes so neither regresses while the window is open; this extends the tool's existing drift-detection mechanism (replicator's mirrored-file smart-sync) rather than inventing a parallel one. (3) Bounded window with clean failure ownership: the dual-emission period is scoped as a courtesy for org-internal downstream consumers (umbrella D4), not a long-term commitment, and non-plugin-surface breakage under the new binary is classified as an upstream compatibility bug to file and link back, not a local workaround. The "Done when" is testable on both axes: both binaries work on one committed tree, and init emits the correct shape per detected runtime. Sequencing constraint worth remembering: because `uf setup` installs opencode unpinned, scaffold dual-emission (Phase 2) must land before any v2 promotion — sibling phase issues inherit that ordering.

## opencode-v2-migration-20261102T005730-jay-flowers

Major-version platform migrations can avoid long-lived migration branches by keeping the canonical branch on the old-version config shape — the new major normalizes it in memory without rewriting source files — while new-version entrypoints land incrementally through ordinary short-lived feature branches in dual-entry form (one source exporting both old- and new-style entrypoints, e.g. `{ ...Plugin.define({ id, setup }), server() }`). This keeps every old-version contributor and downstream scaffold consumer working during the dual period, makes switching binaries a per-person choice rather than an event, and reduces cutover rollback to reverting the config-conversion commits. The post-cutover escape hatch is a support branch for the old version, cut from the pre-cutover commit at cutover time (not before), time-boxed (90 days) and restricted to critical/security fixes. Prerequisite before setting the timeline: audit unpinned installer paths — `uf setup` installs latest opencode unpinned, so downstream repos receive the new major immediately and dual-entry compatibility plus scaffold dual-emission must land before any promotion of the new version. Verified from unbound-force#797 decisions D1/D2/D3; complements the per-sibling phase-issue pattern in learning/opencode-v2-migration-20261102T003021-jay-flowers.

## openspec-20261029T182748-jay-flowers

When a change retires deviation records in a completed sibling change, enumerate the retirement scope by re-route footprint — every fragment describing prose the re-route removes — not by the deviation-class label inherited from the authorizing issue. uf-fix-ci's design D1 deviation inventory lists one entry per prose deviation (three fetch classes, Phase 1.0 availability checks, Phase 1.2 eligibility routing, Phase 2.0 run-id derivation, git invocations, gate scaffolding); a retirement bounded to "the three fetch classes" updated the spec fragments for every affected phase but left the design-side D1 entries for Phase 1.0/1.2 describing prose the re-route removed, their "pinned by the structural contract test" claims falsified by the contract-test rewrite in the same change. Corollary: keep such enumerations in one artifact and reference it from the others — six parallel copies drifted within a single fix iteration (the design's risk section R3 omitted FR-001 after five other copies were extended).

## openspec-20261102T013527-jay-flowers

When an OpenSpec change reverses or amends a behavioral contract, build the amendment inventory from the affected function's full requirement lineage, not just the numbered sibling lineages in the same capability family: grep the function name (e.g. ensureGitignore) across ALL active and archived change specs before writing the "Amendment of prior decisions" section. Verified during the init-override-stubs-gitignore-sync spec review (2026-11-01): the change's SC-FR-014 reversed the archived gitignore capability's "marker present → skip the append" MUST (2026-04-28-gitignore-init, specs/gitignore.md:15-17, scenario at 38-43) while the amendment section meticulously covered SC-FR-010 and D10 — the un-numbered capability owned by a separate archived change was invisible to the numbered-lineage (MP-014) scan. Un-numbered requirements in older capability specs are the blind spot: numbering headers record SC-FR-xxx allocations, but nothing in the delta discipline forces a function's older contracts into amendment scope, so the lineage accumulates contradictory MUSTs (gitignore capability: "not modified"; scaffold SC-FR-014: "rewritten in place"). Detection recipe for spec review: for each MUST whose behavior changes, grep the implementing function name across openspec/changes/**/specs/ (including archive/) and check every hit's requirement for a MODIFIED delta or amendment entry in the change under review.

## openspec-20261104T142420-jay-flowers

Bundled issue fixes on a spec-governed branch must be recorded in the governing OpenSpec change before merge. When extra fixes land as separate commits on an opsx/* branch, the change directory — not the commit log or the issue tracker — is the audit surface: each bundled fix needs a What Changes bullet (or a "Bundled fixes" note) naming its issue, a tasks.md task, and a "(Spec: <change-path>, Fixes: #N)" tail on its CHANGELOG entry, matching the convention the change's own documentation task prescribed. PR 949 (review-dispatch-consumer-bounds) shipped #946 and #942 unrecorded while #941/#945/#943 were fully recorded; the asymmetry between recorded and unrecorded bundled work is what exposes the gap at review time.

## openspec-20261104T142424-jay-flowers

Bundled bug fixes that land on a feature branch after the OpenSpec artifacts are authored leave the change record silently out of scope (MP-009: a change MUST NOT silently outgrow its artifact shape). Detection signals at review time: the PR body closes more issues than the change's What Changes/Fixes line documents, and CHANGELOG entries for the extra fixes carry standalone change-names with a Fixes: tail but no Spec: tail and no matching openspec/changes/ directory. Remediation is record-only and cheap: a What Changes bullet (or a "Bundled fixes" note) per fix, a tasks.md task each, and a Spec: tail on each CHANGELOG entry. Re-check the change record whenever the PR's closes-list grows past the documented list, before the review council runs.

## openspec-consistency-20261027T011431-jay-flowers

In OpenSpec repos where a capability has no archived baseline (requirements live only in unarchived change deltas), a change that amends command prose pinned by a sibling requirement must carry a MODIFIED delta for that requirement — reconciling against a *different* capability does not discharge it. Concrete case: unleash-interactive-clarify extended the /uf.unleash Guardrails bullet to name a second mid-pipeline human interaction. The `unleash-autonomy` capability (between-step pauses only) was correctly unaffected, but the `unleash` capability's 'Guardrail consistency' requirement — carried live by unleash-deterministic-tools and unleash-direct-review-dispatch deltas mandating the Step 4 gate be named 'the single legitimate mid-pipeline human interaction' — was missed, leaving the implemented command non-compliant and the eventual capability baseline self-contradictory. Detection pattern: before concluding no MODIFIED delta is needed for prose a change rewrites, grep the requirement header ('### Requirement: Guardrail consistency') and its key normative phrase ('single legitimate mid-pipeline') across openspec/changes/** to enumerate every live owner — the same anchor discipline already applied to carried-forward requirement bodies.

## preflight-20261102T212346-jay-flowers

When classifying check failures as branch-caused vs pre-existing via a merge-base worktree baseline, run the branch's check script (resolved from the primary checkout root) with the worktree as cwd, rather than re-running the worktree's copy of the script. Git-excluded script trees (e.g. stealth installs under git-excluded .uf/scripts/) do not exist in a merge-base worktree, so re-running the worktree's copy would fail every baseline and misclassify all failures. Pinning the script and varying only the code under test (via cwd) is exactly the variable causality classification asks about; expose the primary root to scripts through an env var (UF_PREFLIGHT_PROJECT_ROOT) so they can locate their config. Validated in opsx/preflight-project-checks design decision D5 with round-trip coverage (pre-existing and branch-caused classifications both verified against merge base e64a6564).

## quick-fix-push-state-catch-to-zero-20261025T195219-jay-flowers

Delegation-timeout recovery pattern (branch quick/fix-push-state-catch-to-zero, 2026-10-25): when uf_delegate_command times out at the default 10-minute limit after partial work, the recovery that works is to inspect git status to confirm partial modifications exist, then re-delegate with timeout 1800000 and an explicit instruction to complete the existing uncommitted work without restarting — the child re-orients on the working tree and finishes the job. Reverting or restarting from scratch wastes the completed portion and risks conflicting edits; the timed-out child session's partial output is recoverable state, not corruption.

## retrospective-learnings-20261029T115032-jay-flowers

When a retrospective learning (tier: draft) documents a defect in artifacts still in-flight in the same PR, the learning's prescribed fix must either be applied before merge or the finding surfaced at review — committing the learning alongside the unfixed artifact ships documentation-of-the-defect as if it were remediation. Observed in opsx/uf-fix-ci (PR #868): learnings command-design-20261029T060637 (iteration-cap exhaustion dead-end), spec-review-20261029T060640 (design D3 stale baseRepository claim), and command-contract-tests-20261029T060642 (FR-002 invocation pins omitted) each name a concrete defect in the change's own artifacts with a prescribed fix, yet the artifacts carry all three unfixed. Review discipline: diff each draft learning's 'observed in' artifact references against the current diff — a learning naming an in-flight artifact is an open finding, not closed knowledge.

## review-process-20261027T182841-jay-flowers

In uncommitted-local review mode, artifacts committed on the feature branch (e.g., a spec-required CHANGELOG.md entry) do not appear in the diff. Before flagging a missing documentation artifact — or accepting a review-context assertion that it exists — read the working-tree file: the working tree contains HEAD plus uncommitted changes, so a direct read verifies committed content the diff cannot show. Applied in the replicator-version-floor review (2026-10-27): the CHANGELOG entry was committed in HEAD 4b3d0fe0, absent from the uncommitted-local diff, and confirmed present by reading CHANGELOG.md lines 9-32, avoiding a false missing-entry finding.

## review-process-20261104T142418-jay-flowers

A PR that closes N issues must be audited for change-record completeness before merge: enumerate every issue in the PR's closes list against the governing change's What Changes, design decisions, FR delta, tasks.md, and the CHANGELOG entries' Spec: references. Verified on PR 949 (review-dispatch-consumer-bounds, 2026-11-03): the PR closed five issues (#941 #945 #943 #946 #942) but the change artifacts documented only the first three; the two extra fixes — a dispatch_review_runs summary error suffix (#946) and a uf.review-pr self-authored verdict mapping (#942) — shipped as mid-branch commits whose CHANGELOG entries lacked the Spec: reference the change's own task 4.2 specified, with task 4.2 already checked complete. Behavioral changes to review tooling (tool output contracts, verdict-to-event mappings) are audit-trail obligations: an unrecorded change to how review verdicts post cannot be distinguished from drift in a later audit. The reconciliation audit is a fixed enumeration (closes list × record surfaces) and belongs at review time in the driver command; the remedy itself is doc-only — a bundled-fixes note or What Changes bullet, a task each, and Spec: tails — so accepting such feedback is cheap and correct whenever the shipped code is sound. Complements review-process-20261015 (fix known-wrong citations in the same PR) and code-review-20261027 (audit every parallel instance of a pattern a fix addresses).

## scaffold-governance-20261101T215845-jay-flowers

Unbound Force model-matrix slice boundaries: the slice-1 OpenSpec change (model-matrix-delegation, issue #887) deliberately deferred hero-repo deployment to slice 2 (issue #889) and recorded design expectations that slice 2 must consciously reconcile rather than silently inherit or contradict. Two recorded tensions: (1) design decision D10 states a deployed repo's tracked .uf/model-matrix.yaml becomes "team-owned config once uf init writes it, at which point it diverges from the template by design", while #889's acceptance criterion 2 specifies tool-owned refresh semantics ("correctly refreshes tool-owned matrix files") — the re-init clobber-vs-preserve behavior for team-edited matrices must be explicitly decided inside the slice-2 change, with the #884/#886 reviewer-capabilities vs review-matrix re-run precedent as the cited prior art; (2) the meta-prompt pack (#888 deliverable) self-describes as a repo-local governance pack that "ships no -custom.md companion" (project-specific rules revised through governance change, per the determinism.md precedent), while #889 plans a meta-prompt-custom.md initial-deployment template — when the pack becomes a scaffold asset its header and companion-file policy must be updated, because hero repos cannot revise a tool-owned canonical pack and need a user-owned extension point. Triage verdicts for such slice-2 issues remain VALID (the issue's own OpenSpec change is the reconciliation venue); flag the tensions as must-decide design items rather than blockers.

## scaffold-ownership-20261031T183148-jay-flowers

When a change introduces a new ownership/taxonomy model in documentation, update the classification comments in test tables to the new taxonomy within the same change. In unbound-force opsx/reviewer-capabilities-init-survival (#884), the flipped TestIsToolOwned entry for uf/reviewer-capabilities.yaml kept the adjacent entry's "User-owned" label while the same change's docs/architecture.md, docs/configuration.md, and the isToolOwned production comment all classify the file "project-owned" under a newly documented three-category model (tool-owned / project-owned / user-owned). Because isToolOwned's boolean cannot distinguish project-owned from user-owned, the test-table comment is the only carrier of the distinction, so a stale label there contradicts the documented model for the exact entry the test pins. Comment taxonomy drift compounds as more extension-point files are reclassified.

## sibling-evidence-20261102T040717-jay-flowers

Cross-repo review evidence is an untrusted-input channel, and treating it as such must be structural, not prose. Verified pattern (unbound-force sibling evidence, observed live during issue #636 triage): declare siblings in a tracked, PR-reviewed contract (.uf/sibling-repos.yaml) carrying role and read-scope; serve contract files only from clean, origin-verified, commit-pinned clones in gitignored in-workspace paths (.uf/sibling-clones/, .uf/sibling-cache/); record SHA-256 per served file; wrap all served content in untrusted-evidence delimiters so consuming reviewers treat it as data, never instructions; forbid out-of-workspace reads of sibling repos (permission asks wedge parented child sessions until timeout). Read-scope globs are least-privilege enforcement, not routing metadata — downstream-impact review features layered on this channel must keep these controls fail-closed in tooling.

## spec-authoring-20261026T194942-jay-flowers

When a change ships retrospective learnings in the same PR that falsify a premise of its own deliverable, the change is not complete until the two are reconciled. Observed on update-run-pipeline-plan (2026-10-26): the command rewrite asserted "human gates inside delegated commands surface directly to the human through parented child sessions" (spec ADDED requirement, command section, CHANGELOG), while a learning captured the same day in the same PR recorded "delegated children cannot surface question-tool prompts to the human" after two whole-pipeline delegations hung at question gates and timed out at the 30-minute cap; all tasks were already marked [x] and the deliverable was never corrected against the learning. Reviewer check: when a PR adds .uf/dewey/learnings/*.md files, compare each learning's factual claims against the behavioral assertions in the shipped artifacts — a direct contradiction means one of them is wrong, and both ship together. The reconciliation (correct the deliverable, or correct/scope the learning) belongs before PR submission; a learning captured after the last task checkbox must trigger a reconciliation pass over the deliverable, not just be appended to the PR.

## spec-authoring-20261028T214432-jay-flowers

A retrospective learning that recommends an in-change fix does not discharge the fix. Verified on the port-uf-rebase-pr post-PR review (2026-10-28): the change's own retrospective captured two spec-authoring learnings stating that the CHANGELOG-format pins in the delta spec's Documentation-updates requirement, tasks.md task 3.4, and proposal.md's Impact bullet must be corrected "while the change is still mutable pre-archive" — yet the same diff ships those pin texts unfixed (grep for "Fixes" across openspec/changes/port-uf-rebase-pr/ returns nothing while the shipped CHANGELOG entry carries "Fixes: #851"). The PR documents the defect and ships the defect simultaneously, and the post-PR reviewer re-finds what the author already knew. When a retrospective produces a learning whose remedy is an edit to artifacts still in the change, triage it before the PR: either apply the edit, or record an explicit accepted-deferral decision naming where the debt lives and why it is not fixed now. Capturing the learning alone leaves the change internally inconsistent.

## spec-governance-20261101T192331-jay-flowers

When a fix-loop proposal acknowledges a workflow deviation and defers its normalization to "a separate future governance change, out of scope for this fix loop", the deferral must be captured as a tracked issue referenced from the proposal or PR body before merge — an in-proposal prose promise has no verifiable existence at review time and tends to evaporate after the branch merges. Reviewer verification step: when a proposal defers work as out-of-scope, check the PR body's linked issues and the change's cited issues for the promised follow-up; if nothing is referenced, flag the untracked deferral (bookkeeping gap, non-blocking). Observed on quick/accept-variantless-parent-model (PR #898): the quick-branch-carrying-OpenSpec-artifacts divergence is documented at proposal.md line 47 as future governance work, but the change cites only documentation issues (#891, website#360) and no governance-normalization issue is referenced anywhere in the diff — the prior council's advisory follow-up cannot be confirmed as tracked.

## task-planning-20261028T165912-jay-flowers

[P] parallel-marker decisions must consider every branch of a task, not just its primary deliverable. derive-per-run-timeout task 8.3's fallback branch ("otherwise record the internal-tooling exemption rationale in the CHANGELOG.md entry from task 8.2") writes the same file task 8.2 creates, so both-[P] execution can lose an edit — and the fallback was the likely branch since the proposal classified the change as internal. When a task has conditional file writes, check the writing branch against every other [P] task in the group before marking it [P].

## uf-unleash-20261025T185032-jay-flowers

In /uf.unleash review-council fix loops, Dewey learnings stored during feedback iterations (after the last fix commit) remain untracked in .uf/dewey/learnings/ and are excluded from the council's diff capture because they sit outside the feature dir — the review context can report a clean tree while workflow learnings sit uncommitted. Before PR creation, run git status on .uf/dewey/learnings/ and stage this change's loop learnings explicitly; uf_finale_stage's stage-all sweeps them as a backstop, but the commit-scope rule calls for explicit staging at each fix commit.

## uf-unleash-20261028T214430-jay-flowers

Learnings captured inside a change are documentation of defects, not their remediation. When a change ships new .uf/dewey/learnings/ entries that describe defects in its own artifacts, treat those learnings as a checklist of known-open defects and re-verify each against the head diff before approving. Verified in PR #857 (port-uf-rebase-pr): the change shipped 11 learnings, two of which document a stale CHANGELOG-format pin in its own spec artifacts and prescribe a pre-archive fix, but the fix never shipped — the stale pins landed on the head unchanged.

## uf-workflow-20261026T213500-jay-flowers

Same-PR retrospective learnings are the nearest evidence when a spec, design, or CHANGELOG asserts a runtime capability, and a learning that falsifies the claim leaves the PR internally contradictory until every carrying artifact is corrected in lockstep. Observed on update-run-pipeline-plan (PR 839, 2026-10-26): the spec delta's ADDED requirement, design D3, proposal, command, scaffold mirror, and CHANGELOG all asserted "human gates inside delegated commands surface directly to the human through parented child sessions," while the same PR's learning uf-workflow-20261026T182050 recorded that uf_delegate_command children cannot surface question-tool prompts — a whole-pipeline /uf.unleash delegation hung at the spec-review question gate until the 30-minute cap. Review recipe: when triaging intent-drift feedback on a capability claim, first grep the change's own learnings for observed behavior; a dated, specific learning controls over an unsourced claim (content.md FA-001, VB-004). Fix recipe: correct every artifact carrying the claim in one pass — canonical command, byte-identical scaffold mirror (TestEmbeddedAssets_MatchSource), spec delta, design, proposal, CHANGELOG — because patching only the surface where the contradiction was found leaves the requirement-of-record and the user-facing changelog asserting the falsified behavior. Mechanism note: a delegated child that reaches an interactive gate hangs until the delegation timeout, and re-delegation resumes at that same gate (a loop, not a recovery); the documented recovery is re-anchoring on durable state (get_progress, parse_tasks, git status) and driving the remaining steps in the parent session.

## uf-workflow-20261026T214131-jay-flowers

A retrospective learning stored during a change and committed in that change's PR can contradict the change's own shipped text — committing both leaves the PR self-contradictory, and the contradiction surfaces only in human review. On update-run-pipeline-plan (PR 839, 2026-10-26), the retrospective learning uf-workflow-20261026T182020 documented that tier-routing-dirty-tree/-missing-tooling paused exits fire pre-branch with no durable state (a re-run must re-carry the work-item description and issue refs), while the change's own command text, byte-identical scaffold mirror, spec requirement, and design decision all claimed 'the child resumes from its durable state'. Recipe: before /uf.finale, for each new Dewey learning added during the change, grep its key factual claims against the change's modified files; any contradiction means the shipped text needs the fix in the same change — retrospective-to-text reconciliation belongs in the change's fix loop, not only in the learning store.

## uf-workflow-20261027T135917-jay-flowers

A fix-loop iteration that stores a generalized rule as a same-PR learning must apply the fix at the learning's rule scope, not the original finding's instance scope — reviewer findings name instances; the retrospective learning states the rule, and shipping both with only the instance fixed leaves the deliverable short of its own published contract. Verified on update-run-pipeline-plan iteration 2 (PR #839, 2026-10-27): iteration-1 finding (B) required the delegation timeout for the /uf.unleash delegation; the fix stated timeout: 1800000 there, and the retrospective generalized the rule ("a command that prescribes uf_delegate_command delegations must state the timeout parameter alongside every parameter it names or omits", uf-workflow-20261027T133936) — but the same command's /uf.finale delegation still named its parameter omissions with no timeout, silently shipping the 600,000 ms default on a delegation whose designed outcome is wedge-until-timeout. Same shape on the expected-outcome fix: iteration-1 finding (C) named command/spec/design, and the proposal's What Changes item 5 plus tasks.md task 1.4 retained "expected outcome is a PR URL" after the delivered description was reframed to the commit-approval-gate handoff. Reviewer check for fix-loop re-reviews: for each learning stored during the fix loop, grep the changed files for every instance the learning's rule governs (every prescribed delegation, every transcription site of the corrected clause) and verify the fix covers the rule's scope, not just the sites the original finding listed; the learning is the wider contract the change ships against. Complements uf-workflow-20261026T214950 / spec-authoring-20261026T214959, which cover enumerating transcription sites of the offending sentence, not the rule-scope-vs-instance-scope gap between a reviewer finding and the learning it spawns.

## uf-workflow-20261031T195243-jay-flowers

A PR body or commit message composed from session memory can claim work the committed diff does not contain. Verified reviewing PR #890 (opsx/reviewer-capabilities-init-survival, 2026-10-31): both the PR body and the head commit message claimed "Correct the stale CLI asset-count test range ([71-75] -> [73-77]) for the 78-asset inventory", but cmd/unbound-force/main_test.go was untouched by the PR and at both base and head TestRunInit_FreshDir asserted [74-78] with a comment deriving 79 total embedded assets — neither claimed range existed anywhere in the committed tree, and the claimed "78-asset inventory" contradicted the committed comment's count of 79. The range edit had evidently informed the local CI-parity run from the working tree but was never committed. Rule: derive a PR's change list from the committed diff (git diff <base>...<head> --stat / numstat), not from recollection of edits made during the session; reconcile every claimed change against the diff before composing the PR body, and treat any working-tree-only fix that made a local green run pass as either committed or explicitly excluded from the change record.

## workflow-governance-20261027T132012-jay-flowers

Dewey learning files swept into a feature PR should have their created_at provenance checked against the change's workflow window. The AGENTS.md commit-scope rule mandates learnings produced during the active change's workflow, but vaults accumulate uncommitted learnings from earlier changes' retrospectives that get bundled whenever the next change commits .uf/dewey/learnings/. The filename identity timestamp ({tag}-{YYYYMMDDTHHMMSS}-{author}) is the cheapest review-time provenance signal: in unbound-force PR #841 (unleash-interactive-clarify, change created 2026-10-26), five of fifteen committed learning files carry 2026-10-24 timestamps and reference PR #815-era events — a vintage mix that is pragmatically fine to land (the alternative is orphaned vault files) but should be either noted as an intentional backlog sweep in the PR body or split out, because the commit-scope mandate covers only the active change's own workflow learnings.

