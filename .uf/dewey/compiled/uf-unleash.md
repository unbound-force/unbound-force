---
tier: draft
compiled_at: 2026-12-02T20:17:20Z
compiled_by: dewey-distill-auto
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
synthesis_model: gpt-6.2-sol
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
- Bump the `TestRunInit_FreshDir` range by the number of new scaffold assets: commit `0176f61b` added `uf.fix-ci.md` as the 77th asset, raising the base to 72 and making the correct range [72-76] rather than [71-75] [uf-init-20261029T232441-jay-flowers]. The stale upper bound failed only when all four activation-gated probes succeeded, so less fully provisioned CI runners stayed green [uf-init-20261029T232441-jay-flowers]. A detached worktree at merge-base `09dda515` reproduced the failure with the same asset count as HEAD; the range and comment correction belonged on a separate quick-tier branch because the feature branch only modified existing assets [uf-init-20261029T232441-jay-flowers].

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
- Dirty-tree and missing-tooling routing pauses occur before branch creation and before any successful tier-routing checkpoint, so restart routing on main and resupply the work-item description and issue reference without prescribing a tier or branch [uf-workflow-20261026T182020-jay-flowers]. Clarify, spec-review, implement, code-review, and planner-failure pauses are mid-pipeline and can use branch-scoped state; planner failure occurs after the delegated entry command has created the branch [uf-workflow-20261026T182020-jay-flowers].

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
- Carry approved spec-review advisories into implementation prompts as explicit reviewer-advisory addenda; on the init override-stub change, code review confirmed both the failed-disposition error handling and the CRLF normalization/comment-sentinel choices were implemented [uf-unleash-20261102T055945-jay-flowers].

### Build/Test Fix Loops

- Wire the exclusion for pre-existing and environmental failures at every entry to the shared loop: in PR #815 the phase checkpoint treated an all-pre-existing/environmental failure set as green and Step 6 filtered for branch-caused or unknown failures, but quick-tier pre-flight entered on “If any check fails,” allowing unrelated failures to consume the fix budget [uf-unleash-20261025T122729-jay-flowers, uf-unleash-20261025T122734-jay-flowers, unleash-pipeline-20261025T122732-jay-flowers]. Hard-gate pre-flight needs its own causality classification because baseline and classification in Phase 4a/4b belong to soft-gate mode [uf-unleash-20261025T122734-jay-flowers]. Enumerate every caller and its concrete filter, check CHANGELOG claims against the weakest caller, grep for the claim across the template, mirror, and CHANGELOG, and update structural test pins along with the byte-identical template and mirror (TC-007) [uf-unleash-20261025T122729-jay-flowers, uf-unleash-20261025T122734-jay-flowers, unleash-pipeline-20261025T122732-jay-flowers].
- Persist the iteration count after each attempt and resume with the remaining budget: spec review checkpoints `{"iteration": N}`, while the original PR #815 build/test loop kept the count in conversation state and silently granted another 3 attempts on resume [uf-unleash-20261024T160642-jay-flowers]. Audit every gate named in the command, spec, and CHANGELOG for an actual store and a write trigger; a later PR #815 revision promised a cross-session budget for Step 6 before its section recorded one [uf-unleash-20261025T145320-jay-flowers].
- Classify the checkpoint before storing partial state: a failed phase verdict can cause re-entry, and a Step 6 `code-review-preflight` record is resume-inert because dispatch artifacts determine code-review completion [uf-unleash-20261025T171523-jay-flowers]. Writing `fixLoopQuick` mid-loop to `quick-pre-flight` is unsafe: paired with the already-recorded implement claim, it can make resume skip the still-failing gate, while waiting until success loses the budget on interruption [uf-unleash-20261025T171523-jay-flowers]. Use a dedicated budget-only or verdict-bearing step for partial work, or make `uf_unleash_detect_resume` inspect the claim's verdict and counter before treating it as complete [uf-unleash-20261025T171523-jay-flowers, dispatch-stranding-20261029T061536-jay-flowers].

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
- Treat consolidation and checkpoint recording as one logical transaction: write the review checkpoint immediately after `consolidate_dispatch` returns [uf-unleash-20261031T003104-jay-flowers]. If interrupted between them, an approving code-review artifact in `.uf/artifacts/dispatch/` with a reviewed SHA equal to current HEAD is enough to backfill the missing checkpoint without redispatch; the inverse is not true, as a checkpoint alone cannot establish completion [uf-unleash-20261028T202833-jay-flowers, uf-unleash-20261031T003104-jay-flowers].
- When a specs-mode freshness result conflicts with an approving artifact and checkpoint, verify the artifact's branch and base-to-head ancestry, then inspect the actual feature-directory changes against the reviewed HEAD before redispatching [uf-unleash-20261031T003111-jay-flowers, uf-unleash-20261102T045844-jay-flowers]. The probe ignores `tasks.md` checkbox flips but can reject an untracked verification file such as `notes.md`; in the observed case, the proposal, design, and specs were unchanged and the approval stood [uf-unleash-20261031T003111-jay-flowers]. A separate false positive came from `defaultGitExec` in `.opencode/lib/uf-workflow-types.ts`: `.trim()` stripped the first line's leading blank status column in `git status --porcelain` output, causing `porcelainEntryPath` to mis-slice the path and `specArtifactsDirty` to flag the wrong state [uf-unleash-20261102T045844-jay-flowers]. If the cause is unclear, instrument the real Git execution path to verify the probe's inputs; once the artifact chain and actual changes check out, continue without redispatching or patching the plugin mid-change, especially after an approving code-review verdict [uf-unleash-20261102T045844-jay-flowers, unleash-resume-20261102T171709-jay-flowers].
- For a human-adjudicated approval with consented post-dispatch spec fixes, record the final decision as `gate_disposition` in the spec-review checkpoint; on resume, honor that explicit disposition from `get_progress` rather than redispatching because the edits made the artifact mechanically stale [uf-unleash-resume-20261102T230750-jay-flowers].
- The dispatch session can freeze immutable metadata on its first `dispatch_agent_run`, so a specs review followed by a code review at a different HEAD can make consolidation reject otherwise valid runs [opsxrouter-pattern-codification-2026-10-19-review-dispatch-20261019T212024-jay-flowers]. Recover by calling `consolidate_dispatch` without provenance to retrieve the stored payload, correcting the mode, `input_context.head_sha`, `change_profile`, and coverage to the true dispatch-time values, then calling `finalize_review_dispatch` with a fresh `correlation_id` so the earlier artifact is not overwritten [opsxrouter-pattern-codification-2026-10-19-review-dispatch-20261019T212024-jay-flowers]. Strip `read_only` from each run entry returned by `dispatch_status`, and match the provenance commit to the corrected `input_context.head_sha` so finalization persists the artifact normally [opsxrouter-pattern-codification-2026-10-19-review-dispatch-20261019T212024-jay-flowers].
- If failed children strand a dispatch, a fresh parent session can use the issue-751 recovery pair, `discard_orphaned_submissions` and `redispatch_failed_runs` [dispatch-stranding-20261029T061536-jay-flowers]. Budget remaining session time to leave resumable partial work, and use `get_progress`, `parse_tasks`, and `uf_unleash_detect_resume` rather than restarting or re-verifying work already supported by durable state [dispatch-stranding-20261029T061536-jay-flowers]. Treat compaction summaries as navigation aids only; check task checkboxes, Git status, the checkpoint phases map, and dispatch artifacts before accepting any claim about progress [uf-unleash-20261102T055945-jay-flowers].
- Capture child lesson proposals from the top-level `proposals` array in the consolidation result, not the finalized dispatch JSON; if the displayed result was truncated, recover the full output from `~/.local/share/opencode/tool-output/` [uf-unleash-workflow-20261025T183516-jay-flowers].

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
- The default 10-minute delegation timeout can be too short for `/opsx-propose` or a multi-task batch; for a bounded retry, identify the artifacts the child should keep and what remains to produce, and raise the timeout as needed up to 1,800,000 ms [uf-unleash-workflow-20261025T183516-jay-flowers]. Both `uf_delegate_command` and `dispatch_agent_run` have a hard cap of 1,800,000 ms [dispatch-stranding-20261029T061536-jay-flowers]. After a retryable `DELEGATE_FAILED` timeout, inspect Git status and diff against the expected outputs and check any applicable `tasks.md` checkbox before retrying: the child may have finished the edits even though its report timed out [uf-unleash-20261031T003603-jay-flowers, uf-unleash-20261102T055945-jay-flowers].
- Use `command_path` for bounded command delegations, not for an entire `/uf.unleash` run: long tool chains can hit the 30-minute cap, and a delegated child cannot surface question-tool prompts to the human at the spec-review consent gate [uf-workflow-20261026T182050-jay-flowers]. After a whole-pipeline timeout, re-anchor with `get_progress`, `parse_tasks`, and Git status, then relay any pending consent choice and drive the remaining steps from the parent; use per-task prompt-only delegations with `task_classification` for implementation [uf-workflow-20261026T182050-jay-flowers].
- The delegation `skill` field must name a real skill or script path; `make plugin-test` and `Makefile` fail with `SKILL_NOT_FOUND` [uf-unleash-20261031T003601-jay-flowers]. For deterministic work whose procedure is a Makefile target or raw command, set `task_classification` to `deterministic` and provide a `skill_absent_reason` under 512 characters to avoid `INVALID_INPUT` [uf-unleash-20261031T003601-jay-flowers].
- Strip Read-tool `#HL` display prefixes from `oldString` and `newString` before editing, and fall back to `bash ls` if glob discovery returns no files for `.opencode/agents/divisor-*.md` [uf-unleash-workflow-20261025T183516-jay-flowers].

## History

- August (10-step autonomous era): confirmation was not allowed between steps; valid exits were unanswerable clarification questions, HIGH/CRITICAL spec findings, build/test failures, merge conflicts, or exhaustion of 3 review iterations [uf-unleash-20260814T174736-jay-flowers]. After code review passed, the command wrote its marker to `tasks.md` and proceeded directly to retrospective (Step 9) and demo (Step 10), updating the command's checklist in place as steps completed [uf-unleash-20260814T174736-jay-flowers].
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
