---
tier: draft
compiled_at: 2026-10-25T16:30:35Z
compiled_by: rits/zai-org/glm-5-3
sources:
  - run-plan-command-20260930T124153-jay-flowers
  - opsx-run-plan-command-20260930T124156-jay-flowers
  - uf-unleash-20261006T004544-jay-flowers
  - workflow-tier-guidance-20261012T140009-jay-flowers
  - workflow-tier-guidance-20261012T145517-jay-flowers
  - workflow-tier-simplification-20261012T151430-jay-flowers
  - uf-unleash-20261014T151916-jay-flowers
  - uf-unleash-20261015T164723-jay-flowers
  - uf-unleash-20261015T211805-jay-flowers
  - delegation-migration-20261017T123529-jay-flowers
  - task-planning-20261017T222143-jay-flowers
  - uf-unleash-20261017T234913-jay-flowers
  - opsxrouter-pattern-codification-2026-10-19-uf-unleash-20261019T212027-jay-flowers
  - unleash-pipeline-20261020T001109-jay-flowers
  - tier-routing-20261020T001118-jay-flowers
  - unleash-pipeline-20261020T114924-jay-flowers
  - unleash-pipeline-20261020T125036-jay-flowers
  - unleash-pipeline-20261020T172446-jay-flowers
  - unleash-pipeline-20261020T195858-jay-flowers
  - tier-routing-20261020T195906-jay-flowers
  - uf-unleash-20261022T192921-jay-flowers
  - uf-unleash-20261022T225004-jay-flowers
  - uf-unleash-20261023T145647-jay-flowers
  - uf-unleash-20261023T145701-jay-flowers
  - dispatch-stranding-20261029T061536-jay-flowers
  - opsxrouter-pattern-codification-2026-10-19-review-dispatch-20261019T212024-jay-flowers
  - uf-init-20261029T232441-jay-flowers
  - uf-unleash-20260814T174736-jay-flowers
  - uf-unleash-20261024T160642-jay-flowers
  - uf-unleash-20261025T122729-jay-flowers
  - uf-unleash-20261025T122734-jay-flowers
  - uf-unleash-20261025T145320-jay-flowers
  - uf-unleash-20261025T171523-jay-flowers
  - uf-unleash-20261028T202833-jay-flowers
  - uf-unleash-20261031T003104-jay-flowers
  - uf-unleash-20261031T003111-jay-flowers
  - uf-unleash-20261031T003601-jay-flowers
  - uf-unleash-20261031T003603-jay-flowers
  - uf-unleash-20261102T045844-jay-flowers
  - uf-unleash-20261102T055945-jay-flowers
  - uf-unleash-resume-20261102T230750-jay-flowers
  - uf-unleash-workflow-20261025T183516-jay-flowers
  - uf-workflow-20261026T182020-jay-flowers
  - uf-workflow-20261026T182050-jay-flowers
  - unleash-pipeline-20261025T122732-jay-flowers
  - unleash-resume-20261102T171709-jay-flowers
topic: uf-unleash
---

# UF Unleash

Compiled 2026-10-25 from 24 learnings (2026-09-30 to 2026-10-23) and the Oct 25
audit of .opencode/commands/uf.unleash.md (1,612 lines).

## Current State (October 2026)

### Pipeline Structure

- Sections 0/1/1a/2 + Steps 1-8 (retrospective = Step 7, demo = Step 8); the old
  10-step structure is gone. Exactly 2 CHECKPOINT: Call occurrences remain —
  indented iteration-data blockquotes inside the REQUEST CHANGES fix-loop.
- Speckit/openspec entry commands and implement run via delegation.
  /opsx-propose never commits: /uf.finale must commit the untracked
  openspec/changes/<name>/ artifacts alongside the implementation edit.
- Scaffold twins: mirror .opencode/commands/uf.<name>.md byte-identical to
  internal/scaffold/assets/opencode/commands/, register in expectedAssetPaths
  (alphabetical), bump the asset-comment and TestRunInit_FreshDir file counts;
  drop stray internal/scaffold/AGENTS.md.
- Contract hygiene: a command delegating a procedure to a skill must not restate
  its tool-call shapes and failure codes — else the contract lives in four
  synchronized copies (command, skill, both mirrors). Prose wiring a tool must
  enumerate every failure code its tests assert (ISSUE_RESOLVE_FAILED/_ERROR).
- Step 1 gate: check-prerequisites.sh has no --require-spec and always requires
  plan.md; validate spec.md directly on fresh Speckit branches.
- [P] markers must audit shared evidence destinations: tasks appending to the
  same change-record file must be serialized or given distinct output files
  merged by a follow-up task.

### Tier Routing & Risk Floors

- Three tiers (speckit / openspec / quick), landed Oct 19-20. Quick routes to
  quick/<name>, created and switched by uf_unleash_route_decision;
  speckit/openspec branches are created afterward by the delegated entry
  command. Issue references resolve via gh (uf_unleash_resolve_issue).
- Risk floors: security-sensitive, auth, data-loss, and public-API-breaking
  changes never route to quick. MUST floors are enforced in the deterministic
  tool (risk_signals + table-driven tests), not in prose CI cannot fail.
- Governance alignment: a bypass's floors must subsume every class the mandate
  list requires ceremony for (agent, CI, data-model, signature-changing
  refactor, multi-function test changes), or the list must be amended in the
  same change (PR #784; divisor-guard MEDIUM).
- Branch-key hazard: uf_unleash_route_decision checkpoints the route decision
  (incl. issue_number) on the pre-routing branch; on speckit/openspec handoffs
  it lands under the old key where the branch-scoped /uf.finale never finds it
  (fails closed, linkage dropped). Write after the switch or key explicitly.

### Review Gates & Consent

- Review is consent-gated: every REQUEST CHANGES finding requires an explicit
  per-finding human choice; HIGH/CRITICAL are never auto-fixed. Autonomy
  survives only in the code-review fix loop. Spec Review carries a per-finding
  MANDATORY GATE (issue #777).
- Mid-step gates are bypassed by resume-from-step routing when an earlier
  auto-checkpoint marks the step done: every MUST-execute gate needs its own
  resumability step or durable completion record consulted by
  uf_unleash_detect_resume (quick-tier pre-flight gate).
- One-iteration fix-loop shape: pass all findings verbatim in ONE prompt-only
  uf_delegate_command to cobalt-crush-dev with the twin-sync obligation and
  fresh soft gate (make check) before re-dispatch, then re-dispatch every
  included reviewer with fresh pre-flight results; deferrable findings may be
  accepted as advisories.

### Dispatch & Resumability

- Direct dispatch: dispatch_review_runs is called exactly once per review — no
  child driver session (the 1,145-line council payload driver was eliminated Oct
  14, commit 877d5e7); consolidate_dispatch finalizes verdicts.
- uf_unleash_detect_resume is authoritative: envelope writtenAt ordering;
  dispatch artifacts beat checkpoint claims, and filesystem state alone (all
  tasks [x], tests green) overstates completeness. A review step is complete
  only when a passing current-branch artifact exists at or after the implemented
  head commit (recorded head_sha vs HEAD).
- Override gap: human resolutions recorded as overrides do not mark spec review
  complete — resume re-runs it and fresh findings must be reconciled against
  durable override records (no spec-defined matching key); such gates need
  explicit resume semantics.
- Stale-fork recovery (capture_review_diff base no longer an ancestor of HEAD;
  committed tree yields an empty fallback diff): fetch upstream; inspect gaps
  (git log HEAD..upstream/main); intersect changed files (comm -12 of both diff
  --name-only lists); merge upstream/main (merge, not rebase, when pushed);
  re-capture the diff; re-run make check on the merged tree.
- Verification-only phases: prove the tree byte-identical to the prior
  green-checkpoint state and reuse that make check evidence (explicit basis
  note) instead of re-running the suite.

### Delegation & Fallbacks

- uf_delegate_command delegates prompt-only to cobalt-crush-dev for
  speckit/openspec entry commands and implement; keep prompts self-contained and
  verify the expected artifact afterward.
- Known break: HOST_MODEL_UNAVAILABLE ("current assistant active variant is
  unavailable or invalid", retryable=true) never self-heals in-session; bounded
  retries do not clear it. Fallback: the task tool with subagent_type
  cobalt-crush-dev and the same self-contained prompt (context, files,
  constraints, verification, do-not-commit).
- Degraded convenience tools never gate completion: with delegation or the
  checkpoint tool broken, persisted artifacts (dispatch artifacts, feature-dir
  spec files, tasks.md checkboxes) plus idempotent clear_progress are
  authoritative; invoke_agent/dispatch kept working for divisor-* reviewers.
- Migration completeness: when a spec mandates migrating N call sites, enumerate
  them in tasks and verify with a negative grep for the legacy mechanism ("via
  the Task tool") — PR #745's fix-loop call site survived three review rounds.
- Worktree parallelism: workers in separate git worktrees cut from the branch
  point, each with an exclusive comms reservation on its target file, committing
  only that file; parent cherry-picks via replicator_forge_worktree_merge and
  scans residue with scan_conflict_markers (git diff --diff-filter=U cannot see
  markers after a cherry-pick completes).

## History

- Sep 30 (10-step era): OpenSpec mode skipped clarify/plan/tasks (owned by
  /opsx-propose); resume checked tasks.md markers; code review preceded
  retrospective.
- Oct 6: deterministic dispatch (plan_review_dispatch, parallel invoke_agent,
  consolidation) replaced LLM-orchestrated councils, whose intermediary driver
  burned context through the Task tool boundary.
- Oct 12 (two-tier era): WORKFLOW_TIER branching existed because tiers have
  different artifact locations (specs/NNN-*/ vs openspec/changes/*/); partially
  hardcoding /speckit.clarify silently regressed OpenSpec users.
- Oct 14 (determinism codification): dispatch artifacts proved durable when
  checkpoints broke — a spec review had exited REQUEST CHANGES (7 HIGH) with no
  confirming re-run while the filesystem looked complete. The 1,145-line council
  payload driver was eliminated (commit 877d5e7) for exactly-once
  dispatch_review_runs + consolidate_dispatch.
- Oct 15-17 (ceremony removal + delegation migration, PR #745): content
  descriptions plus tasks.md verbatim text are authoritative over prompt line
  numbers — indented iteration-data blockquotes are checkpoints, unindented
  "proceed" ones are transitions; the demo's clear_progress call was kept while
  its CHECKPOINT sentence was removed.
- Oct 19-20 (three-tier routing, PR #784): quick tier with risk floors, gh-based
  issue resolution, branch-keyed route checkpoints; floor enforcement moved from
  prose MUSTs into the tool.
- Oct 22-23 (per-finding consent, issue #777): every finding became an explicit
  human choice; the override-vs-verdict-artifact resume gap surfaced;
  worktree-parallel doc orchestration, stale-fork recovery, and the
  one-iteration fix-loop shape all proven in practice.
- Trajectory: 10-step autonomous -> 8-step consent-gated; invoke_agent fan-out
  -> exactly-once dispatch_review_runs; two-tier -> three-tier with risk floors;
  driver session -> direct dispatch.

## dispatch-stranding-20261029T061536-jay-flowers

During the opsx/uf-fix-ci pipeline (unbound-force repo, October 2026), repeated child delegations hit the 30-minute hard cap (uf_delegate_command and dispatch_agent_run runs are bounded to 1,800,000 ms), stranding the parent command mid-pipeline across several sessions. What made recovery cheap instead of catastrophic: every step tool checkpoints durably, and uf_unleash_detect_resume derives review-step completion from the dispatch artifacts under .uf/artifacts/dispatch/ with artifact evidence authoritative over checkpoint claims — so a resumed session re-anchored on get_progress plus parse_tasks plus detect_resume never re-ran green phases or re-verified completed tasks. When a dispatch is stranded specifically by failed children, the review-dispatch plugin carries the issue-751 recovery pair (discard_orphaned_submissions and redispatch_failed_runs) runnable from a fresh parent session. The operating discipline that mattered: budget remaining session time so partial work stays resumable, record budget-only checkpoint steps for fix loops so a mid-loop crash can never be mistaken for a passed gate, and never restart a pipeline that durable state says is nearly done.

## opsxrouter-pattern-codification-2026-10-19-review-dispatch-20261019T212024-jay-flowers

During the opsx/router-pattern-codification pipeline (2026-10-19), the Divisor review-dispatch session froze its immutable metadata at the FIRST dispatch_agent_run call of the session. Because /uf.unleash ran the spec review (mode specs, head 1bfd3637) before implementation moved HEAD, the later code review (mode code, head b81212b4) could not be finalized through consolidate_dispatch — it failed with "artifact commit must equal the immutable reviewed head SHA" even though all runs were valid. Recovery that worked: call consolidate_dispatch with no provenance to retrieve the stored payload, then call finalize_review_dispatch directly with the payload corrected to the true dispatch-time metadata (mode, input_context head_sha, change_profile, coverage) and a FRESH correlation_id so the earlier spec-review artifact is not clobbered. Two payload quirks: the finalize schema rejects the "read_only" key that dispatch_status returns inside runs entries (strip it from every run), and the provenance commit must equal the corrected payload input_context.head_sha. The final artifact then persists normally and uf_unleash_detect_resume can derive code-review completion from it.

## uf-init-20261029T232441-jay-flowers

make check on opsx/extend-fetch-pr-review-context (2026-10-29) failed at the test stage: cmd/unbound-force TestRunInit_FreshDir reported "expected files processed in [71-75], got 76". Root cause is pre-existing on main: commit 0176f61b (feat(commands): add /uf.fix-ci) added internal/scaffold/assets/opencode/commands/uf.fix-ci.md as the 77th embedded asset but did not bump the main_test.go file-count range, leaving the comment arithmetic (76 total assets, base count 71) and the [71-75] assertion stale by one. Correct model after the addition: 77 assets, base 72, range [72-76]. The failure is environment-gated: it manifests only when all four activation-gated plugin probes succeed (fully-provisioned dev machine: base 72 + 4 = 76 exceeds the stale 75 cap). CI runners complete fewer activation probes, so Local CI on main stays green and the stale range went unnoticed there. Runtime proof: the test fails identically in a detached worktree at the merge-base (09dda515); the branch modified two existing assets and added none (asset count 77 at merge-base and at HEAD). Remediation: bump the range and comment arithmetic in cmd/unbound-force/main_test.go on a separate quick-tier branch per the commit-scope rule (the asset-count growth came from main, not from the feature branch). Reinforces the plugin-scaffold learning: the TestRunInit_FreshDir range must be bumped by the number of new scaffold asset files added.

## uf-unleash-20260814T174736-jay-flowers

The /uf.unleash command requires strict autonomous execution through all 10 steps without pausing for human confirmation. The only valid exit points are: unanswerable clarification questions, HIGH/CRITICAL spec findings, build/test failures, merge conflicts, and 3 review iterations exhausted. After code review passes, the pipeline must write the code-review marker to tasks.md, then proceed directly to retrospective (Step 9) and demo (Step 10) without asking the user what to do next. The execution checklist in the command file should be maintained in-place using the Edit tool as each step completes.

## uf-unleash-20261024T160642-jay-flowers

Bounded retry loops specified in agent-command prose need durable iteration state. The /uf.unleash spec-review decision gate checkpoints its iteration counter ( {"iteration": N}) so its 3-iteration cap survives session resumes; the build/test fix loop added in PR #815 keeps its counter in conversation state only ("keep the iteration counter"), so each resumed session re-enters with a fresh 3-iteration budget and the advertised "exits after 3 iterations" guarantee holds per session only. When adding a retry loop to command prose, record the iteration count in checkpoint data at each iteration and define resume semantics against the remaining budget.

## uf-unleash-20261025T122729-jay-flowers

When a shared control-flow block is wired into multiple gates of a command template, each entry point must independently enforce the block's entry invariants — a general exclusion clause stated once is not self-enforcing at a call site that lacks the classification mechanism it presupposes. In PR #815's build/test fix loop, 'Pre-existing and environmental failures never enter the loop' was honored at the phase checkpoint (via the green-when-all-failures-pre-existing/environmental verdict rule) and at Step 6 (explicit branch-caused/unknown filter per the pre-flight skill's Phase 4b), but the quick-tier gate's 'If any check fails' entry invoked the loop unfiltered, and the CHANGELOG published the invariant as if all three gates enforced it. Gate-wiring checklist for shared loop/gate blocks: (1) enumerate every entry point that references the block, (2) for each, name the concrete mechanism that enforces the block's entry filter, (3) verify any CHANGELOG/behavioral claim against the weakest-wired gate, not the strongest, and (4) update the canonical template and its scaffold mirror byte-identically (go.md TC-007 drift contract).

## uf-unleash-20261025T122734-jay-flowers

Multi-gate invariant wiring in command prose: when a shared exclusion clause governs every gate that routes into a loop (e.g., "pre-existing and environmental failures never enter the loop"), each gate's entry condition must explicitly apply the filter the clause presupposes — the filter must exist at the gate, not only in the loop's text. In PR 815's /uf.unleash build/test fix loop, the phase checkpoint carried the causality filter structurally (verdict rule maps all-pre-existing/environmental failure sets to green) and Step 6 stated its branch-caused filter explicitly, but the quick-tier pre-flight gate routed on raw "If any check fails" — the invariant held at two of three gates and was unwired at the third, with the CHANGELOG repeating the unwired claim and the scaffold mirror inheriting it byte-identically. Compounding factor: hard-gate pre-flight mode has no causality-classification phase (Phase 4a/4b baseline-plus-classification belongs to soft-gate mode), so any gate running hard-gate mode needs its own classification wiring before an exclusion clause can take effect there. Review pattern: enumerate every gate an invariant governs and verify each gate's entry condition references the filter; a once-stated invariant does not wire itself, and when a gate's routing contradicts a loop's exclusion clause, the gate's literal routing wins operationally.

## uf-unleash-20261025T145320-jay-flowers

A universal durability claim must be verified at every gate it names, not only the gates that already have stores. In PR 815 round 3 (unleash-build-test-fix-loop), the fix loop's budget rule said the counter is kept "in the calling gate's durable checkpoint data" with "(total across sessions, never reset by a resume)" and explicitly extended the exhaustion rule to Step 6's code-review-preflight exit — but only the phase checkpoint and quick gate have stores; Step 6's section records none, so a resume mid-Step-6-loop silently grants a fresh 3-attempt budget, the exact outcome the claim forbids. The over-claim propagated to the CHANGELOG ("a durable budget recorded in the gate's checkpoint data, spanning sessions across resumes") and to the spec's universal budget language while its store enumeration named only two gates. Recipe: enumerate every gate named in a durability claim (command, spec, CHANGELOG), then read each gate's own section for the store field; a gate whose section records no store cannot honor the claim — wire the store or scope the claim to the gates that have one.

## uf-unleash-20261025T171523-jay-flowers

A bounded retry loop's mid-loop counter can only live in a checkpoint step whose resume-detection semantics are safe for partial state. In /uf.unleash's build/test fix loop (PR 815 iteration 3 review), loop step 4 directed the quick gate to persist its fixLoopQuick counter "in the calling gate's durable checkpoint data" after every delegated attempt — but the quick gate's only checkpoint step (quick-pre-flight) is a completion claim that uf_unleash_detect_resume pairs with the implement claim (auto-recorded by the preceding whole-change delegation) to mark implement done. Recording it mid-loop makes a resumed session skip the still-failing blocking gate (the exact bypass the quick-pre-flight claim was created to prevent, cf. learning unleash-pipeline-20261020T125036); deferring it to the gate's on-success rule leaves the budget undurable (fresh 3 attempts per resume, violating the spec's cross-session MUST). The phase checkpoint is safe for mid-loop counters because it is verdict-bearing (detect_resume re-enters on a "failed" verdict), and Step 6's code-review-preflight step is safe because it is resume-inert (code-review completion derives from dispatch artifacts). Rule: before wiring loop state into a gate's checkpoint, classify the checkpoint step by its resume-detection role — completion claim, verdict-bearing, or inert — and give completion-claim gates a dedicated inert or verdict-bearing step for mid-loop state (e.g. a budget-only step name detect_resume ignores), or extend detect_resume to read a verdict/counter from the claim's data before trusting it. A durability claim's store enumeration must verify not just that each gate has a data key, but that the key's recording trigger and step semantics survive a mid-loop crash.

## uf-unleash-20261028T202833-jay-flowers

uf.unleash review-step completion is derived from dispatch artifacts, not checkpoint claims. Verified on port-uf-rebase-pr (2026-10-28): the prior session consolidated the code-review council to APPROVE WITH ADVISORIES but ended before recording the code-review checkpoint step, so get_progress reported checkpoint_claims.code_review false with resume_from "code_review"; uf_unleash_detect_resume nonetheless reported every step complete because the dispatch artifact under .uf/artifacts/dispatch/ records the approving verdict with a head SHA equal to current HEAD (code-mode freshness rule). When resuming a pipeline, never re-run a completed review step solely because its checkpoint is missing — probe the dispatch artifacts first, since artifact evidence is authoritative and a missing checkpoint claim is not evidence of incomplete work. The inverse also holds: a checkpoint claim without a matching approving artifact reports the review step incomplete, so record the checkpoint after consolidation to keep both signals aligned.

## uf-unleash-20261031T003104-jay-flowers

During the opsx/review-dispatch-diff-manifest change (GitHub issue #877, resumed 2026-10-31), the previous /uf.unleash cycle was killed by the session delegation cap after consolidate_dispatch had finalized the code-review dispatch (artifact .uf/artifacts/dispatch/5ecb607d-5ed0-44c6-bd24-69c13030962c.json, verdict APPROVE WITH ADVISORIES) but before the code-review checkpoint was written, leaving durable state claiming every step except code review. The correct recovery, verified on this resume: uf_unleash_detect_resume derives code-review completion from the dispatch artifact itself (approving verdict plus recorded head SHA equal to current HEAD 4298b24f), so the resume recorded the missing checkpoint directly from the artifact's payload instead of re-dispatching five Divisor reviewers. Lesson: treat consolidation and checkpoint recording as one logical transaction — record the review-loop checkpoint immediately after consolidate_dispatch returns — and on any interrupted resume, treat the persisted dispatch artifact under .uf/artifacts/dispatch/ as the authoritative evidence of review completion over missing checkpoint state.

## uf-unleash-20261031T003111-jay-flowers

uf_unleash_detect_resume can report spec_review incomplete on a resume even though the spec review genuinely completed with an approving artifact: the specs-mode freshness check excludes tasks.md checkbox edits but not other new files appearing in the feature directory, and implement phase 8 of the review-dispatch-diff-manifest change had added an untracked verification log (openspec/changes/review-dispatch-diff-manifest/notes.md recording CI parity runs, openspec validation, and constitution checks). On the 2026-10-31 resume this produced step_statuses.spec_review false while checkpoint_claims.spec_review was true and the approving d2adc7f0 artifact existed. Safe disposition before acting on the incomplete reading: diff the feature directory against the reviewed HEAD — git status showed only checkbox flips in tasks.md plus the untracked notes.md, with proposal.md, design.md, and specs/ clean, so the approving artifact plus recorded checkpoint stood and spec review was not re-run. Lesson: after a completed implement phase, any untracked notes or verification file inside the feature dir will trip the spec-review freshness heuristic; verify what actually changed in the feature dir before re-dispatching a spec review on a resume.

## uf-unleash-20261031T003601-jay-flowers

uf_delegate_command's skill field must resolve to a real skill name or script path — Makefile targets and file references like "make plugin-test" or "Makefile" DO NOT resolve and fail with SKILL_NOT_FOUND, burning a delegation round-trip. For deterministic work whose procedure of record is a Makefile target or raw command, pass task_classification "deterministic" with a skill_absent_reason instead (kept under 512 chars — longer reasons are rejected with INVALID_INPUT). Verified 2026-10-30 on branch opsx/forward-aggregate-correlation-id: delegating "make plugin-test" with skill "make plugin-test" failed; re-delegating with skill_absent_reason describing the search (Makefile targets, .opencode/skills/, scripts/) succeeded.

## uf-unleash-20261031T003603-jay-flowers

A uf_delegate_command timeout (retryable DELEGATE_FAILED) may still have completed the delegated work — the child session can finish and write files after the parent's tool-call window dies. Before re-delegating, verify the working tree: git status/diff against the expected artifact. Verified 2026-10-30 on branch opsx/forward-aggregate-correlation-id (task 3.3, golden-output-shape label refresh): the delegation timed out but the edits had landed and were correct; re-delegating would have duplicated or conflicted. Pattern: on timeout, inspect the tree first; re-delegate only when the expected changes are absent.

## uf-unleash-20261102T045844-jay-flowers

Root-caused plugin gotcha from the /uf.unleash resume run on branch opsx/review-pr-consolidate-dispatch (2026-11-02): uf_unleash_detect_resume reported the spec-review step incomplete even though spec review had completed with an approving verdict (APPROVE WITH ADVISORIES, correlation 3179b3c6-a516-4ad0-98f2-708af6a18dfe, 2 iterations). The root cause is in defaultGitExec in .opencode/lib/uf-workflow-types.ts: it applies .trim() to raw git command output before parsing. Git status --porcelain encodes each entry's status in the first two characters ('XY <path>'), so trimming the whole output eats the leading space of the first line whenever its X column is blank (for example ' M path'), and porcelainEntryPath then mis-slices the entry path. The mis-parse makes specArtifactsDirty false-positive on a clean feature directory, which poisons the spec-review freshness probe and reports the step incomplete. The bug is pre-existing and remains unfixed as of this run — fixing it is outside the current change's scope (phase boundary). Workaround for future resumes: when the probe reports spec-review incomplete but durable checkpoint state records an approving verdict, manually verify the artifact chain (artifact branch matches the current branch, base-to-head ancestry holds, and the only tasks.md delta since the review is checkbox flips), then treat the review as done; do not re-run the review on the strength of the false-positive alone, and do not fix the plugin mid-change.

## uf-unleash-20261102T055945-jay-flowers

Running /uf.unleash end-to-end on init-override-stubs-gitignore-sync (branch opsx/init-override-stubs-gitignore-sync, 2026-11-02) surfaced three pipeline disciplines that kept a 25-task, 7-phase, two-issue changeset (unbound-force/unbound-force #903 + #902) on rails without human intervention. First, delegation prompts that carried the spec-review advisories forward as explicit "Reviewer advisory from the approved spec review" addenda produced code that honored the advisories on first pass — the code review later confirmed the failed-disposition error handling (A1) and CRLF normalization/comment-sentinel choices (A2) were correctly implemented, converting spec-phase findings into implementation-phase guarantees. Second, on a child DELEGATE_FAILED timeout (task 5.3), verifying the working tree and tasks.md checkbox before re-delegating revealed the child had completed all work before its final-report timeout — blindly re-delegating would have duplicated effort or clobbered a finished tree. Third, after an intervening auto-compaction left a compression summary claiming Phase 6 was unstarted, the durable-evidence re-anchor (checkboxes [x], git status showing the docs diffs, empty worktree list) proved the phase complete and the summary stale — compression summaries are navigation aids, never progress authorities. The general pattern: every mid-flight recovery question resolves by reading the durable artifact (tasks.md checkboxes, git status, checkpoint phases map, dispatch artifacts) rather than trusting any in-context narrative, including one's own summaries.

## uf-unleash-resume-20261102T230750-jay-flowers

When a spec-review gate closes with a human-adjudicated approving verdict plus consented post-dispatch spec fixes (the per-finding "Apply suggested fix" choice), record the adjudication in the checkpoint data (a gate_disposition field on the spec-review checkpoint) — because uf_unleash_detect_resume's artifact-freshness probe will report the spec-review step incomplete on the next resume: the consented fixes modified spec.md/tasks.md after the approving dispatch artifact, and the probe reconciles review completion by "most recent current-branch artifact with an approving verdict AND clean spec artifacts since that artifact". The recorded human adjudication in durable get_progress state governs over the mechanical probe result, so a resumed run honors "no further spec-review dispatch per adjudication" instead of re-dispatching a review the human already closed. Same applies after a delegation timeout kills the orchestrator late in the pipeline: re-anchor via get_progress (authoritative completed_steps and gate_disposition) rather than re-deriving gate state from artifact freshness alone. Learned resuming opsx/fix-uf-finale-ci-poll-gh-schema on 2026-11-02 after a delegation timeout killed the prior orchestrator between code-review round-2 consolidation and the demo step.

## uf-unleash-workflow-20261025T183516-jay-flowers

/uf.unleash workflow mechanics on unbound-force (learned on opsx/fix-init-speckit-sentinel, 2026-10-25): (1) uf_delegate_command's default 10-minute timeout is too short for /opsx-propose and multi-task implement batches — timed-out children still make partial progress on disk, so on retry tell the child which artifacts already exist ("keep them, produce the rest") and raise timeout to 1800000ms; (2) the Read tool's hashline #HL prefixes are display metadata, NOT file content — edit oldString/newString must be plain text or the edit fails with "oldString not found"; (3) the glob tool returned no files for .opencode/agents/divisor-*.md while bash ls worked — use bash ls for agent discovery; (4) consolidate_dispatch's finalized artifact JSON (.uf/artifacts/dispatch/<correlation>.json) does NOT carry the child lesson proposals — they appear only in the consolidate result's top-level proposals array; full tool outputs land in ~/.local/share/opencode/tool-output/ and can be re-parsed from there (python json.load) when the in-context result was truncated.

## uf-workflow-20261026T182020-jay-flowers

Orchestrator re-run protocols for paused pipelines must distinguish pre-branch pauses from mid-pipeline pauses. In /uf.unleash, the tier-routing-dirty-tree and tier-routing-missing-tooling variants exit inside uf_unleash_route_decision before any feature branch or durable checkpoint exists (the tool auto-checkpoints tier-routing only on success), so a re-run cannot "resume from durable state" — the child restarts tier routing on main and needs the work-item description and issue reference re-supplied in the delegation prompt (otherwise it falls back to asking the human "What do you want to build?"). Only mid-pipeline variants (clarify, spec-review, implement-*, code-review-*) have branch-scoped durable state to resume from. Reviewer check: when a paused-exit variant list mixes pre-branch and mid-pipeline variants, verify the re-run instruction's resume claim and prompt-content requirement against where each variant actually fires, and never let "no routing context" (meaning: no orchestrator-side tier/branch directives) be read as "omit the work-item description".

Correction (2026-10-27, PR #839 review council): planner-failure is also mid-pipeline — the tier's entry command creates the feature branch, and the plan step (/speckit.plan via uf_delegate_command, uf.unleash.md Steps 4/6) runs after the branch exists, so planner-failure fires with branch-scoped durable state available. The mid-pipeline class is: clarify, spec-review, implement-*, code-review-*, planner-failure.

## uf-workflow-20261026T182050-jay-flowers

When a uf_delegate_command delegation of a whole command pipeline (/uf.unleash) times out at the 30-minute cap, durable state tells you exactly how far the child got — re-anchor with get_progress (command uf.unleash, key opsx-<change>) + parse_tasks + git status and drive the remaining steps directly in the parent session instead of re-delegating. Verified on update-run-pipeline-plan (2026-10-26): two whole-pipeline delegations timed out (the first hung at the spec-review per-finding question gate — delegated children cannot surface question-tool prompts to the human; the second hung mid-implement after completing only task 1.1); the parent then completed the spec-review gate relay, all 10 implement tasks, phase checkpoints, and code review directly with zero re-work because mark_task_complete, checkpoint, and dispatch artifacts were authoritative. Granularity lesson: command_path delegations of bounded commands work fine; whole-pipeline delegations accumulate interactive gates and long tool chains that exceed the delegation cap. Per-task prompt-only delegations with task_classification remain the prescribed granularity for implement work.

## unleash-pipeline-20261025T122732-jay-flowers

When a shared procedural block carries an exclusion clause, every entry point that routes into the block must wire the classification the exclusion presupposes — the clause alone does not wire its own filter. In PR 815 (unleash-build-test-fix-loop), the /uf.unleash build/test fix loop's exclusion clause ("Pre-existing and environmental failures never enter the loop") landed alongside per-gate entry edits, but only two of three gates wired the causality classification (phase checkpoint via its verdict rule, Step 6 via an explicit branch-caused filter); the quick-tier pre-flight gate routed on "If any check fails" with no classification step, so the exclusion was unwired at that gate and an environmental failure could burn up to 3 delegated fix attempts. The unwired claim propagated verbatim into the CHANGELOG entry and the byte-identical scaffold mirror. Recipe: when adding a shared block that multiple gates route into, enumerate every entry point and verify each entry condition against the block's exclusion semantics; grep the exclusion claim's signature text across command files, scaffold mirrors, and the CHANGELOG (extends learning documentation-pipeline-20261019T202640); and update structural test pins that pin the entry-condition text.

## unleash-resume-20261102T171709-jay-flowers

Pattern from resuming the opsx/split-host-resolution-failure-classes pipeline (2026-11-02, fifth re-delegation after timeouts): when uf_unleash_detect_resume's artifact probe disagrees with durable checkpoint state and the orchestrator's handoff, do not follow resume_from blindly and do not immediately re-run the named step — first re-verify the probe's own freshness conditions directly against the repo. In that session detect_resume reported spec_review false while get_progress listed spec-review complete and the orchestrator had finalized the approving dispatch; running the plugin's actual code path in a small bun script (importing createUnleashDetectResumeTool and defaultGitExec from .opencode/plugins/uf-workflow/index.ts, wrapping the git exec with call logging) reproduced the false result and exposed exactly which git call returned what, converting a guess into a root cause (a defaultGitExec trim bug). The session-resume guard's precedence — get_progress and parse_tasks are authoritative and re-doing completed work is unsafe — plus a demonstrated probe bug meant the correct action was to continue from the orchestrator-indicated step. Re-dispatching a four-reviewer council to satisfy a buggy probe would have wasted a full review and, because the bug never clears on re-runs while tasks.md is unstaged, would have fixed nothing. General rule: instrument the real code path before acting on a resumability conflict, and record the defect as a retrospective learning rather than patching it mid-pipeline on a review-approved branch — phase boundaries forbid diff changes after an approving code-review verdict.

