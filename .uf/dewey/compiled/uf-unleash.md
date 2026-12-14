---
tier: draft
compiled_at: 2026-12-14T10:13:45Z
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
  - instruction-quality-20261116T091931-jay-flowers
  - opsx-extract-feedback-triage-artifact-tool-20261116T084340-jay-flowers
  - opsx-extract-feedback-triage-artifact-tool-20261116T084342-jay-flowers
  - review-dispatch-20261102T045847-jay-flowers
  - uf-unleash-20261115T043232-jay-flowers
  - uf-unleash-20261116T014930-jay-flowers
  - uf-unleash-20261116T014933-jay-flowers
  - uf-unleash-20261116T182126-jay-flowers
  - uf-unleash-20261124T193008-jay-flowers
  - uf-unleash-20261124T193010-jay-flowers
  - uf-unleash-20261124T193013-jay-flowers
  - uf-unleash-command-file-20261116T095502-jay-flowers
  - uf-unleash-environment-20261116T095501-jay-flowers
  - uf-unleash-orchestration-20261116T013654-jay-flowers
  - uf-unleash-orchestration-20261116T013708-jay-flowers
  - uf-unleash-pipeline-20261207T002842-jay-flowers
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
- When instruction prose allows an override of a tool-owned default, name the authorizing authority in the file's established vocabulary (“the human” or “the user”); a one-off term such as “the operator” lets the executing agent mistake itself for the authority and self-authorize an explicit `timeout` in place of the derived per-task budget [instruction-quality-20261116T091931-jay-flowers].
- On 2026-11-16, `.opencode/commands/uf.unleash.md` measured about 21.3k self tokens against its 8000-token IL-030 budget, up from 20.5k at merge-base `9c42f8f7`; keep additions small and record the measured instruction-text delta in the CHANGELOG per DE-004 rather than extracting prose as part of an unrelated change [uf-unleash-command-file-20261116T095502-jay-flowers]. The checkpoint tool renders the budget line as response-only `phase_checkpoint_line` via the exported pure `renderPhaseCheckpointLine` in `plugins/uf-workflow/index.ts`; it is not available through `get_progress` [uf-unleash-command-file-20261116T095502-jay-flowers]. The Go content gate in `internal/scaffold/scaffold_test.go` checks that neither the old prose template nor `timeout.kind` enumeration routing returns [uf-unleash-command-file-20261116T095502-jay-flowers].
- Step 1 gate: check-prerequisites.sh has no --require-spec and always requires
  plan.md; validate spec.md directly on fresh Speckit branches.
- [P] markers must audit shared evidence destinations: tasks appending to the
  same change-record file must be serialized or given distinct output files
  merged by a follow-up task.
- Bump the `TestRunInit_FreshDir` range by the number of new scaffold assets: commit `0176f61b` added `uf.fix-ci.md` as the 77th asset, raising the base to 72 and making the correct range [72-76] rather than [71-75] [uf-init-20261029T232441-jay-flowers]. The stale upper bound failed only when all four activation-gated probes succeeded, so less fully provisioned CI runners stayed green [uf-init-20261029T232441-jay-flowers]. A detached worktree at merge-base `09dda515` reproduced the failure with the same asset count as HEAD; the range and comment correction belonged on a separate quick-tier branch because the feature branch only modified existing assets [uf-init-20261029T232441-jay-flowers].
- Distinguish a stale scaffold pin from the environmental lock-file race: the 2026-11-16 `TestRunInit_FreshDir` result of 89 against [84-88] tracked a concurrent OpenCode host writing a gitignored `.opencode/package-lock.json` that the scaffold embed picked up [uf-unleash-command-file-20261116T095502-jay-flowers]. The same race can trip `make plugin-test`'s no-lock-shipped assertion; remove the stray lock file, not `node_modules`, and rerun [uf-unleash-command-file-20261116T095502-jay-flowers].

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
- An APPROVE WITH ADVISORIES can still block progression when escalated: on issue #1401, the ESCALATED verdict required presenting the advisory and recommended remediation through the question tool and capturing the `decision_id` with `record_human_decision` [uf-unleash-pipeline-20261207T002842-jay-flowers]. After the authorized delegated fix, a fresh dispatch with a new `correlation_id` and `existing_reviews` carrying the prior iteration's context returned a clean APPROVE without replanning [uf-unleash-pipeline-20261207T002842-jay-flowers].

### Build/Test Fix Loops

- Wire the exclusion for pre-existing and environmental failures at every entry to the shared loop: in PR #815 the phase checkpoint treated an all-pre-existing/environmental failure set as green and Step 6 filtered for branch-caused or unknown failures, but quick-tier pre-flight entered on “If any check fails,” allowing unrelated failures to consume the fix budget [uf-unleash-20261025T122729-jay-flowers, uf-unleash-20261025T122734-jay-flowers, unleash-pipeline-20261025T122732-jay-flowers]. Hard-gate pre-flight needs its own causality classification because baseline and classification in Phase 4a/4b belong to soft-gate mode [uf-unleash-20261025T122734-jay-flowers]. Enumerate every caller and its concrete filter, check CHANGELOG claims against the weakest caller, grep for the claim across the template, mirror, and CHANGELOG, and update structural test pins along with the byte-identical template and mirror (TC-007) [uf-unleash-20261025T122729-jay-flowers, uf-unleash-20261025T122734-jay-flowers, unleash-pipeline-20261025T122732-jay-flowers].
- Persist the iteration count after each attempt and resume with the remaining budget: spec review checkpoints `{"iteration": N}`, while the original PR #815 build/test loop kept the count in conversation state and silently granted another 3 attempts on resume [uf-unleash-20261024T160642-jay-flowers]. Audit every gate named in the command, spec, and CHANGELOG for an actual store and a write trigger; a later PR #815 revision promised a cross-session budget for Step 6 before its section recorded one [uf-unleash-20261025T145320-jay-flowers].
- Classify the checkpoint before storing partial state: a failed phase verdict can cause re-entry, and a Step 6 `code-review-preflight` record is resume-inert because dispatch artifacts determine code-review completion [uf-unleash-20261025T171523-jay-flowers]. Writing `fixLoopQuick` mid-loop to `quick-pre-flight` is unsafe: paired with the already-recorded implement claim, it can make resume skip the still-failing gate, while waiting until success loses the budget on interruption [uf-unleash-20261025T171523-jay-flowers]. Use a dedicated budget-only or verdict-bearing step for partial work, or make `uf_unleash_detect_resume` inspect the claim's verdict and counter before treating it as complete [uf-unleash-20261025T171523-jay-flowers, dispatch-stranding-20261029T061536-jay-flowers].
- Step 6 soft pre-flight must execute every detected check afresh in a single stream without stopping on the first failure, capture fresh exit codes, and apply Tier 1/Tier 2 classification to those results; even an immediately preceding hard-gate suite is not evidence that the soft gate ran [uf-unleash-20261124T193010-jay-flowers]. Classification evidence can be reused without borrowing execution evidence: on the quick-tier resume, matching check names and an identical baseline commit let the orchestrator reuse the prior inventory's pre-existing errcheck classification and AGENTS.md-documented environmental no-lock race without another baseline worktree [uf-unleash-20261116T182126-jay-flowers].
- Record only verified failure inventories, never entries reconstructed from memory [uf-unleash-20261124T193013-jay-flowers]. To correct unsupported green phase checkpoints, rerun every gate command, verify the claimed pre-existing failure by running the failing check in a Tier 2 worktree at the merge base, remove that worktree, and re-record the checkpoints with the verified inventory and required `human_decision_ref` citations [uf-unleash-20261124T193013-jay-flowers].
- Where council-approved `tasks.md` deliberately sequences a migration before its test migration, record interim change-caused failures as failed with the classified inventory and an explicit deferral to the remaining tasks; continue scoped delegations and require green at the later checkpoints rather than duplicating planned work in an unscoped fix loop [uf-unleash-orchestration-20261116T013654-jay-flowers]. On issue #1125 the failing rows went from 14 to 6 to 0 as the planned migration landed, and on resume the recorded deferral must prevent fix-loop re-entry for that failure [uf-unleash-orchestration-20261116T013654-jay-flowers].
- A deferred task can instead be completed inside the fix loop when it is the concrete fix for the failed gate: on issue #1401, the phase checkpoint recorded mirror drift as change-caused, a single delegated fix performed the scheduled mirror sync, and the checkpoint was re-recorded green with only pre-existing or environmental entries carried forward [uf-unleash-pipeline-20261207T002842-jay-flowers]. Mark that task complete based on the work already performed rather than delegating it again [uf-unleash-pipeline-20261207T002842-jay-flowers].

### Dispatch & Resumability

- Direct dispatch: dispatch_review_runs is called exactly once per review — no
  child driver session (the 1,145-line council payload driver was eliminated Oct
  14, commit 877d5e7); consolidate_dispatch finalizes verdicts.
- uf_unleash_detect_resume is authoritative: envelope writtenAt ordering;
  dispatch artifacts beat checkpoint claims, and filesystem state alone (all
  tasks [x], tests green) overstates completeness. A review step is complete
  only when a passing current-branch artifact exists at or after the implemented
  head commit (recorded head_sha vs HEAD).
- On a quick-tier resume, `get_progress` provided the completed steps and gate inventory, `uf_unleash_detect_resume` derived implementation completion from the paired `implement` and `quick-pre-flight` claims, and an approving dispatch artifact at current HEAD established code-review completion without repeating completed work [uf-unleash-20261116T182126-jay-flowers].
- Override gap: human resolutions recorded as overrides do not mark spec review
  complete — resume re-runs it and fresh findings must be reconciled against
  durable override records (no spec-defined matching key); such gates need
  explicit resume semantics.
- Stale-fork recovery (capture_review_diff base no longer an ancestor of HEAD;
  committed tree yields an empty fallback diff): fetch upstream; inspect gaps
  (git log HEAD..upstream/main); intersect changed files (comm -12 of both diff
  --name-only lists); merge upstream/main (merge, not rebase, when pushed);
  re-capture the diff; re-run make check on the merged tree.
- For an uncommitted review, `capture_review_diff` includes tracked changes and untracked files under the feature directory, so new implementation files elsewhere can silently disappear from the council's input [uf-unleash-20261116T014930-jay-flowers]. Use `git add -N <paths>` to expose those files without committing before `/uf.finale`, and verify the captured file list includes every new implementation file, its tests, and any scaffold mirror before dispatch [uf-unleash-20261116T014930-jay-flowers].
- Verification-only phases: prove the tree byte-identical to the prior
  green-checkpoint state and reuse that make check evidence (explicit basis
  note) instead of re-running the suite.
- Treat consolidation and checkpoint recording as one logical transaction: write the review checkpoint immediately after `consolidate_dispatch` returns [uf-unleash-20261031T003104-jay-flowers]. If interrupted between them, an approving code-review artifact in `.uf/artifacts/dispatch/` with a reviewed SHA equal to current HEAD is enough to backfill the missing checkpoint without redispatch; the inverse is not true, as a checkpoint alone cannot establish completion [uf-unleash-20261028T202833-jay-flowers, uf-unleash-20261031T003104-jay-flowers].
- When a specs-mode freshness result conflicts with an approving artifact and checkpoint, verify the artifact's branch and base-to-head ancestry, then inspect the actual feature-directory changes against the reviewed HEAD before redispatching [uf-unleash-20261031T003111-jay-flowers, uf-unleash-20261102T045844-jay-flowers]. The probe ignores `tasks.md` checkbox flips but can reject an untracked verification file such as `notes.md`; in the observed case, the proposal, design, and specs were unchanged and the approval stood [uf-unleash-20261031T003111-jay-flowers]. A separate false positive came from `defaultGitExec` in `.opencode/lib/uf-workflow-types.ts`: `.trim()` stripped the first line's leading blank status column in `git status --porcelain` output, causing `porcelainEntryPath` to mis-slice the path and `specArtifactsDirty` to flag the wrong state [uf-unleash-20261102T045844-jay-flowers]. If the cause is unclear, instrument the real Git execution path to verify the probe's inputs; once the artifact chain and actual changes check out, continue without redispatching or patching the plugin mid-change, especially after an approving code-review verdict [uf-unleash-20261102T045844-jay-flowers, unleash-resume-20261102T171709-jay-flowers].
- For a human-adjudicated approval with consented post-dispatch spec fixes, record the final decision as `gate_disposition` in the spec-review checkpoint; on resume, honor that explicit disposition from `get_progress` rather than redispatching because the edits made the artifact mechanically stale [uf-unleash-resume-20261102T230750-jay-flowers].
- Before re-entering spec review on resume, call `relay_spec_review_gate`: after a crash, `uf_unleash_detect_resume` reported `spec_review` incomplete even though the checkpoint and persisted artifact showed APPROVE WITH ADVISORIES, and the relay reported `gate_paused` false with no `undecided_finding_ids` [opsx-extract-feedback-triage-artifact-tool-20261116T084340-jay-flowers]. Trust the decided gate and approving artifact over the conflicting step boolean; redispatching the same reviewed inputs wastes a council run and can manufacture a contradictory verdict and unnecessary consent gate [opsx-extract-feedback-triage-artifact-tool-20261116T084340-jay-flowers].
- The dispatch session can freeze immutable metadata on its first `dispatch_agent_run`, so a specs review followed by a code review at a different HEAD can make consolidation reject otherwise valid runs [opsxrouter-pattern-codification-2026-10-19-review-dispatch-20261019T212024-jay-flowers]. Recover by calling `consolidate_dispatch` without provenance to retrieve the stored payload, correcting the mode, `input_context.head_sha`, `change_profile`, and coverage to the true dispatch-time values, then calling `finalize_review_dispatch` with a fresh `correlation_id` so the earlier artifact is not overwritten [opsxrouter-pattern-codification-2026-10-19-review-dispatch-20261019T212024-jay-flowers]. Strip `read_only` from each run entry returned by `dispatch_status`, and match the provenance commit to the corrected `input_context.head_sha` so finalization persists the artifact normally [opsxrouter-pattern-codification-2026-10-19-review-dispatch-20261019T212024-jay-flowers].
- If failed children strand a dispatch, a fresh parent session can use the issue-751 recovery pair, `discard_orphaned_submissions` and `redispatch_failed_runs` [dispatch-stranding-20261029T061536-jay-flowers]. Budget remaining session time to leave resumable partial work, and use `get_progress`, `parse_tasks`, and `uf_unleash_detect_resume` rather than restarting or re-verifying work already supported by durable state [dispatch-stranding-20261029T061536-jay-flowers]. Treat compaction summaries as navigation aids only; check task checkboxes, Git status, the checkpoint phases map, and dispatch artifacts before accepting any claim about progress [uf-unleash-20261102T055945-jay-flowers].
- If a whole-pipeline timeout kills the parent mid-dispatch, re-anchor on `get_progress` and `parse_tasks`, then query `dispatch_status` by `correlation_id`; run state survives in `.uf/artifacts/dispatch/` [review-dispatch-20261102T045847-jay-flowers]. Use `redispatch_failed_runs` only for killed runs, reusing their persisted prompts and retaining successful reviewers' work, then call `consolidate_dispatch` once with the branch, 40-character head SHA, and workflow ID `uf.review-council` as provenance [review-dispatch-20261102T045847-jay-flowers]. Checkpoint code review from the persisted approving artifact [review-dispatch-20261102T045847-jay-flowers].
- After a context-thrash abort, keep the orchestrator's context lean without shrinking the council: delegate remaining implementation and review fixes to `cobalt-crush-dev` with prompt-only, judgment-classified requests quoting findings verbatim; redirect soft-gate output to `/tmp/opencode` logs and retain only tails; page artifacts through `read_dispatch_artifact` instead of using a file reader that truncates long lines [opsx-extract-feedback-triage-artifact-tool-20261116T084342-jay-flowers]. Document any skipped informational phases; this allowed the full Step 6 loop, including regression-tested fixes, a fresh soft gate, and redispatch of all seven reviewers, to finish in the resumed session [opsx-extract-feedback-triage-artifact-tool-20261116T084342-jay-flowers].
- Gaze Phase 1b is conditional and non-blocking: when the Task tool hits “Subagent depth limit reached (1)” in a parented session, read `.opencode/agents/gaze-reporter.md`, run its documented command directly via Bash when context permits, capture the output, and record the mechanism deviation in review context [uf-unleash-orchestration-20261116T013708-jay-flowers, uf-unleash-20261124T193008-jay-flowers]. The observed fallbacks used `gaze report --format=markdown ./...` for full mode or the procedure's `gaze crap/quality/analyze --format=json` commands for the relevant package; a failed report does not block dispatch [uf-unleash-20261124T193008-jay-flowers, uf-unleash-orchestration-20261116T013708-jay-flowers]. If running Gaze directly would risk another context storm, document the omission and proceed with the full council [opsx-extract-feedback-triage-artifact-tool-20261116T084342-jay-flowers].
- A single retryable reviewer `context_thrash` abort need not invalidate a verdict when other reviewers succeed; a clean redispatch can recover the excluded orphaned findings [uf-unleash-environment-20261116T095501-jay-flowers]. Treat `empty_coverage_attestation` warnings for missing Files Reviewed text as advisory quality signals, not findings or verdict changes [uf-unleash-environment-20261116T095501-jay-flowers].
- Capture child lesson proposals from the top-level `proposals` array in the consolidation result, not the finalized dispatch JSON; if the displayed result was truncated, recover the full output from `~/.local/share/opencode/tool-output/` [uf-unleash-workflow-20261025T183516-jay-flowers].
- If `dewey_store_learning` reports that persistent storage requires `--vault`, the existence of `.uf/dewey/` on disk does not mean the MCP server is vault-configured [uf-unleash-environment-20261116T095501-jay-flowers]. Track stranded proposals in a session note, then write proposal and retrospective learning files directly to `.uf/dewey/learnings/` with the vault's tag, author, category, created_at, identity, and `tier: draft` frontmatter so the daily `chore/dewey-learnings-*` PR can pick them up [uf-unleash-environment-20261116T095501-jay-flowers].

### Delegation & Fallbacks

- uf_delegate_command delegates prompt-only to cobalt-crush-dev for
  speckit/openspec entry commands and implement; keep prompts self-contained and
  verify the expected artifact afterward.
- Known break: HOST_MODEL_UNAVAILABLE ("current assistant active variant is
  unavailable or invalid", retryable=true) never self-heals in-session; bounded
  retries do not clear it. Fallback: the task tool with subagent_type
  cobalt-crush-dev and the same self-contained prompt (context, files,
  constraints, verification, do-not-commit).
- For a retryable `DELEGATE_FAILED` with `child_message_error` caused by model-matrix resolution to an unreachable provider endpoint, retry with an explicit model already known to work in the session rather than repeating the same resolution [uf-unleash-orchestration-20261116T013708-jay-flowers].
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
- For [P] tasks that depend on uncommitted implementation, `replicator_forge_worktree_create` checks out HEAD, leaving workers without the code they must extend or test and risking conflicts when their edits are cherry-picked back [uf-unleash-20261115T043232-jay-flowers, uf-unleash-20261116T014933-jay-flowers]. Until the needed base is committed, announce the actual routing reason rather than claiming worktrees are unavailable, and use sequential `uf_delegate_command` calls in the shared tree, following `tasks.md` order for [P] tasks after the non-[P] tasks [uf-unleash-20261115T043232-jay-flowers, uf-unleash-20261116T014933-jay-flowers].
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
