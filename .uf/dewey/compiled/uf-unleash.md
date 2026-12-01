---
tier: draft
compiled_at: 2026-12-01T21:42:09Z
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

Compiled 2026-10-25 from 24 learnings (2026-09-30 to 2026-10-23) and the Oct 25 audit of `.opencode/commands/uf.unleash.md` (1,612 lines). Updated with field observations through November 2, 2026. [unleash-resume-20261102T171709-jay-flowers, uf-unleash-resume-20261102T230750-jay-flowers]

## Pipeline Structure & Contracts

- The Oct 25 audit found sections 0/1/1a/2 plus Steps 1–8, with retrospective at Step 7 and demo at Step 8. The old 10-step structure was gone. Exactly two `CHECKPOINT: Call` occurrences remained, both indented iteration-data blockquotes inside the REQUEST CHANGES fix loop.
- Speckit/OpenSpec entry commands and implementation run via delegation. `/opsx-propose` never commits: `/uf.finale` must commit the untracked `openspec/changes/<name>/` artifacts alongside the implementation edit.
- Scaffold twins: mirror `.opencode/commands/uf.<name>.md` byte-identically to `internal/scaffold/assets/opencode/commands/`, register the asset alphabetically in `expectedAssetPaths`, bump the asset comment and `TestRunInit_FreshDir` file counts, and drop the stray `internal/scaffold/AGENTS.md`.
- Bump `TestRunInit_FreshDir` by the number of **new** embedded assets, not the number of edited assets. Commit `0176f61b` added `uf.fix-ci.md` as the 77th asset, taking the base count from 71 to 72 and the valid range from `[71–75]` to `[72–76]`. The stale upper bound failed on a fully provisioned machine where all four activation-gated plugin probes succeeded, while CI ran fewer probes and stayed green. A detached worktree at merge-base `09dda515` reproduced the failure; both merge-base and feature HEAD had 77 assets. The prescribed remediation was a separate quick-tier change to the range and comment arithmetic in `cmd/unbound-force/main_test.go`, not an unrelated fix on the feature branch. [uf-init-20261029T232441-jay-flowers]
- Contract hygiene: a command delegating a procedure to a skill must not restate its tool-call shapes and failure codes; otherwise the contract lives in four synchronized copies (command, skill, both mirrors). Prose wiring a tool must enumerate every failure code its tests assert (`ISSUE_RESOLVE_FAILED` / `ISSUE_RESOLVE_ERROR`).
- Step 1 prerequisite gate: `check-prerequisites.sh` has no `--require-spec` and always requires `plan.md`; validate `spec.md` directly on fresh Speckit branches.
- Audit shared evidence destinations before assigning `[P]` markers. Tasks appending to the same change-record file must be serialized or write distinct files that a follow-up task merges.

## Tier Routing & Pause Boundaries

- The three tiers are Speckit, OpenSpec, and quick. `uf_unleash_route_decision` creates and switches to `quick/<name>`; the delegated entry command creates the Speckit or OpenSpec branch afterward. `uf_unleash_resolve_issue` resolves issue references via `gh`.
- Security-sensitive, auth, data-loss, and public-API-breaking changes never route to quick. Enforce MUST floors in the deterministic tool (`risk_signals` and table-driven tests), not in prose CI cannot fail.
- A bypass's floors must cover every class the governance mandate requires ceremony for—agent, CI, data-model, signature-changing refactors, and multi-function test changes—or the mandate must be amended in the same change (PR #784; divisor-guard MEDIUM).
- Branch-key hazard: `uf_unleash_route_decision` checkpoints the decision, including `issue_number`, on the pre-routing branch. On Speckit/OpenSpec handoffs that leaves it under the old key, where branch-scoped `/uf.finale` fails closed and drops linkage. Write after the switch or key explicitly.
- Distinguish **pre-branch restart** from **mid-pipeline resume**. `tier-routing-dirty-tree` and `tier-routing-missing-tooling` exit before a feature branch or checkpoint exists; routing checkpoints only on success. A rerun on `main` needs the work-item description and issue reference again, even when the orchestrator must not supply tier or branch directives. Clarify, spec review, `implement-*`, `code-review-*`, and planner failure are mid-pipeline and have branch-scoped state. In particular, `/speckit.plan` runs after the entry command creates the branch. [uf-workflow-20261026T182020-jay-flowers]

## Review Gates, Consent & Retry Budgets

- Every REQUEST CHANGES finding requires an explicit per-finding human choice; HIGH/CRITICAL findings are never auto-fixed. Review autonomy survives only in the code-review fix loop. Spec review carries a per-finding MANDATORY GATE (issue #777).
- One code-review fix iteration: pass all findings verbatim in **one** prompt-only `uf_delegate_command` to `cobalt-crush-dev`, include the twin-sync obligation, obtain a fresh soft gate (`make check`), and re-dispatch every included reviewer with fresh pre-flight results. Deferrable findings may be accepted as advisories.
- Carry approved spec-review advisories into implementation prompts as explicit “Reviewer advisory from the approved spec review” addenda. On `opsx/init-override-stubs-gitignore-sync`, code review confirmed that the implementation honored the failed-disposition error handling and CRLF normalization/comment-sentinel advisories on the first pass. [uf-unleash-20261102T055945-jay-flowers]
- An early auto-checkpoint can make resume skip a later MUST-execute gate in the same step. Give that gate a separate resumability step or a durable completion record consulted by `uf_unleash_detect_resume`; quick-tier pre-flight is the canonical example.
- **Wire the entry filter at every call site.** In PR #815, the build/test fix loop excluded pre-existing and environmental failures at the phase checkpoint through its verdict rule, and at Step 6 through the soft pre-flight Phase 4b branch-caused/unknown filter. Quick pre-flight instead routed on raw “If any check fails,” so an environmental failure could consume all three attempts. Hard-gate mode lacks the soft gate's Phase 4a/4b baseline and causality classification, so it needs its own classification wiring before it can enforce the exclusion. Enumerate entry points, identify the actual filter at each, check behavioral claims and CHANGELOG wording against the weakest entry, grep for repeated claims, and update structural test pins plus the byte-identical command/scaffold pair (go.md TC-007). [uf-unleash-20261025T122729-jay-flowers, uf-unleash-20261025T122734-jay-flowers, unleash-pipeline-20261025T122732-jay-flowers]
- **Persist attempts, not just outcomes.** Checkpoint the iteration count after each attempt and define resume against the remaining budget. Spec review persists `{"iteration": N}` for its three-iteration cap; the original PR #815 build/test loop kept the count in conversation, making its cap per-session. A later round claimed a cross-session budget for all three gates despite naming stores for only the phase checkpoint and quick gate, not Step 6. Audit the command, spec, and CHANGELOG against each gate's actual store and write trigger. [uf-unleash-20261024T160642-jay-flowers, uf-unleash-20261025T145320-jay-flowers]
- **Do not store partial work as a pass.** `quick-pre-flight` is a completion claim that resume pairs with the auto-recorded `implement` claim. Writing `fixLoopQuick` there mid-loop can cause resume to skip a still-failing gate; waiting until success loses the budget on a crash. The phase checkpoint is safe for partial state because a failed verdict forces re-entry. A Step 6 `code-review-preflight` record is resume-inert because code-review completion comes from dispatch artifacts. Use a dedicated budget-only step, or make resume inspect the verdict before trusting the completion claim. [uf-unleash-20261025T171523-jay-flowers, dispatch-stranding-20261029T061536-jay-flowers]

## Dispatch & Resumability

- Direct dispatch calls `dispatch_review_runs` exactly once per review, without a child driver session; `consolidate_dispatch` finalizes verdicts. The 1,145-line council payload driver was eliminated on Oct 14 (commit `877d5e7`).
- Re-anchor on `get_progress`, `parse_tasks`, `git status`, and `uf_unleash_detect_resume`. Use durable phase checkpoints, task checkboxes, tree diffs, and dispatch artifacts for the state each proves. Compaction summaries and handoffs are navigation aids, not progress evidence; in one resume, checked tasks, documentation diffs, and an empty worktree list disproved a summary claiming Phase 6 was unstarted. [dispatch-stranding-20261029T061536-jay-flowers, uf-workflow-20261026T182050-jay-flowers, uf-unleash-20261102T055945-jay-flowers]
- `uf_unleash_detect_resume` orders envelopes by `writtenAt`. Passing current-branch artifacts at or after the implemented head establish review completeness; all tasks checked and tests green can overstate completeness. For code mode, verify the recorded `head_sha` against current `HEAD`: a matching `APPROVE WITH ADVISORIES` artifact under `.uf/artifacts/dispatch/` proves completion even if `get_progress` says `code_review` is missing. Conversely, a checkpoint claim without a matching approving artifact does not prove the review passed. Treat consolidation and checkpointing as one logical transaction: record the checkpoint immediately after `consolidate_dispatch`, or reconstruct it from the persisted payload on resume rather than re-dispatching. [uf-unleash-20261028T202833-jay-flowers, uf-unleash-20261031T003104-jay-flowers]
- **Check spec freshness before re-dispatching.** Specs mode excludes `tasks.md` checkbox-only edits but can flag an untracked `notes.md` verification log in the feature directory. Compare the feature directory to the reviewed head and verify whether substantive inputs such as `proposal.md`, `design.md`, or `specs/` actually changed. An approving artifact plus its checkpoint stood in the Oct 31 case because only checkboxes and the verification log differed. [uf-unleash-20261031T003111-jay-flowers]
- A separate observed false positive comes from `.opencode/lib/uf-workflow-types.ts`: `defaultGitExec` trims raw `git status --porcelain` output, stripping the leading blank in the first `XY <path>` entry (e.g. ` M path`). `porcelainEntryPath` then mis-slices the path and `specArtifactsDirty` can flag a clean feature directory. If an approving checkpoint disagrees with the probe, verify the artifact branch, base-to-head ancestry, and actual spec deltas, including whether `tasks.md` changed only in checkboxes. If needed, instrument the actual `createUnleashDetectResumeTool`/`defaultGitExec` path to log Git calls before acting. The bug remained unfixed in the observed run; record it separately rather than changing the reviewed diff mid-pipeline. [uf-unleash-20261102T045844-jay-flowers, unleash-resume-20261102T171709-jay-flowers]
- **Distinguish general overrides from an explicitly closed gate.** Per-finding override records alone do not mark spec review complete; resume can re-run it, and fresh findings must be reconciled with durable overrides without a spec-defined matching key. When a human explicitly closes an approving gate and consents to post-dispatch edits, record that closure as `gate_disposition` in the spec-review checkpoint. Those edits can legitimately make the approving artifact stale under the mechanical probe; the durable human disposition in `get_progress` governs whether to re-dispatch. Do not infer a closed gate from an unexplained checkpoint/probe mismatch. [uf-unleash-resume-20261102T230750-jay-flowers]
- **Recover immutable dispatch metadata mismatches without overwriting prior reviews.** In the Oct 19 Divisor session, the first `dispatch_agent_run` froze metadata for specs mode at `1bfd3637`. After implementation, consolidation of valid code-mode runs at `b81212b4` failed with “artifact commit must equal the immutable reviewed head SHA.” Recovery: call `consolidate_dispatch` without provenance to retrieve the stored payload, correct it to the actual dispatch-time mode, `input_context.head_sha`, `change_profile`, and coverage, and invoke `finalize_review_dispatch` with a fresh `correlation_id`. Strip `read_only` from every run entry returned by `dispatch_status`; the finalize schema rejects it. The provenance commit must match the corrected `input_context.head_sha`. The new artifact then supports code-review resume without clobbering the spec-review artifact. [opsxrouter-pattern-codification-2026-10-19-review-dispatch-20261019T212024-jay-flowers]
- **Recover stranded dispatch from a fresh parent.** Both `uf_delegate_command` and `dispatch_agent_run` are capped at 1,800,000 ms. If failed children strand a dispatch, use the review-dispatch plugin's issue-751 pair, `discard_orphaned_submissions` and `redispatch_failed_runs`. Budget remaining session time so partial work stays resumable; preserve durable checks and do not restart green phases or re-verify completed tasks. [dispatch-stranding-20261029T061536-jay-flowers]
- Stale-fork recovery: if `capture_review_diff` finds that the base is no longer an ancestor of `HEAD` and a committed tree produces an empty fallback diff, fetch upstream, inspect `git log HEAD..upstream/main`, intersect the two changed-file lists with `comm -12`, merge `upstream/main` (merge, not rebase, when pushed), re-capture the diff, and rerun `make check` on the merged tree.
- For verification-only phases, prove the tree is byte-identical to the prior green-checkpoint state and reuse its `make check` evidence with an explicit basis note instead of rerunning the suite.

## Delegation, Fallbacks & Tooling

- `uf_delegate_command` delegates prompt-only to `cobalt-crush-dev` for Speckit/OpenSpec entry commands and implementation. Keep prompts self-contained and verify the expected artifact afterward.
- Prefer bounded `command_path` delegations and per-task prompt-only implementation delegations with `task_classification`, rather than delegating all of `/uf.unleash`. Whole-pipeline children cannot surface question-tool prompts to the human at per-finding gates and can run into the 30-minute cap even after the gate. After a whole-pipeline timeout, use `get_progress` for `uf.unleash` with the branch key (e.g. `opsx-<change>`), `parse_tasks`, and `git status`; drive the remaining steps and human gate relay directly in the parent. [uf-workflow-20261026T182050-jay-flowers]
- The default 10-minute delegation timeout proved too short for `/opsx-propose` and multi-task implementation batches; bounded long calls can use `1800000` ms. A retryable `DELEGATE_FAILED` timeout does **not** prove the child failed to land work. Check `git status`/`git diff`, the expected artifact, and the relevant `tasks.md` checkbox first. If work is complete, advance; if partial, name what already exists and tell the next child to preserve it and produce only the remainder. [uf-unleash-workflow-20261025T183516-jay-flowers, uf-unleash-20261031T003603-jay-flowers, uf-unleash-20261102T055945-jay-flowers]
- The `skill` field must resolve to a real skill name or script path. `"make plugin-test"` and `"Makefile"` produce `SKILL_NOT_FOUND`. For deterministic work governed by a Make target or raw command, use `task_classification: "deterministic"` with a `skill_absent_reason` describing the search. Keep the reason under 512 characters; longer reasons are rejected with `INVALID_INPUT`. [uf-unleash-20261031T003601-jay-flowers]
- `HOST_MODEL_UNAVAILABLE` (“current assistant active variant is unavailable or invalid”, `retryable=true`) never self-heals in-session; bounded retries do not clear it. Fall back to the task tool with `subagent_type: cobalt-crush-dev` and the same self-contained prompt: context, files, constraints, verification, and do-not-commit.
- Degraded convenience tools never gate completion. When delegation or checkpointing breaks, persisted dispatch artifacts, feature-dir spec files, and `tasks.md` checkboxes plus idempotent `clear_progress` are authoritative. `invoke_agent`/dispatch kept working for divisor-* reviewers.
- Migration completeness: when a spec mandates migrating N call sites, enumerate them in tasks and verify with a negative grep for the legacy mechanism (`"via the Task tool"`). PR #745's fix-loop call site survived three review rounds.
- For worktree parallelism, cut separate worktrees from the branch point, give each worker an exclusive comms reservation on its target file, and have each worker commit only that file. The parent cherry-picks via `replicator_forge_worktree_merge` and checks residue with `scan_conflict_markers`; `git diff --diff-filter=U` cannot see markers after a cherry-pick completes.
- `Read` tool `#HL` prefixes are display metadata, not file content; use plain text for Edit `oldString` and `newString`. If the glob tool misses `.opencode/agents/divisor-*.md`, shell `ls` worked for discovery. Child lesson proposals are in `consolidate_dispatch`'s top-level `proposals` array, not in the finalized dispatch artifact; when the in-context response is truncated, recover full tool output from `~/.local/share/opencode/tool-output/` and parse it with `json.load`. [uf-unleash-workflow-20261025T183516-jay-flowers]

## History

- Aug 14 (10-step autonomous era, superseded): the command ran without confirmation pauses except for unanswerable clarification questions, HIGH/CRITICAL spec findings, build/test failures, merge conflicts, or exhaustion of three review iterations. A passing code review wrote a marker to `tasks.md` and proceeded directly to retrospective (Step 9) and demo (Step 10); the command's in-place checklist was updated with Edit as each step completed. [uf-unleash-20260814T174736-jay-flowers]
- Sep 30 (10-step era): OpenSpec skipped clarify/plan/tasks, owned by `/opsx-propose`; resume checked `tasks.md` markers, and code review preceded retrospective.
- Oct 6: deterministic dispatch (`plan_review_dispatch`, parallel `invoke_agent`, consolidation) replaced LLM-orchestrated councils whose intermediary driver burned context through the Task tool boundary.
- Oct 12 (two-tier era): `WORKFLOW_TIER` branching accounted for different artifact locations (`specs/NNN-*/` vs. `openspec/changes/*/`). Partially hardcoding `/speckit.clarify` silently regressed OpenSpec users.
- Oct 14: dispatch artifacts proved durable when checkpoints broke. A spec review had exited REQUEST CHANGES with seven HIGH findings and no confirming rerun, even though the filesystem looked complete. Commit `877d5e7` eliminated the 1,145-line council payload driver in favor of exactly-once `dispatch_review_runs` plus `consolidate_dispatch`.
- Oct 15–17 (ceremony removal and delegation migration, PR #745): content descriptions and verbatim `tasks.md` text were authoritative over prompt line numbers. Indented iteration-data blockquotes were checkpoints; unindented “proceed” blockquotes were transitions. The demo retained `clear_progress` while dropping its CHECKPOINT sentence.
- Oct 19–20 (PR #784): three-tier routing added quick with risk floors, `gh`-based issue resolution, and branch-keyed route checkpoints. Floor enforcement moved from prose MUSTs into the tool.
- Oct 22–23 (issue #777): per-finding human consent replaced autonomous review decisions, and the override-vs-verdict-artifact resume gap surfaced. Worktree-parallel documentation orchestration, stale-fork recovery, and the one-iteration fix-loop shape were proven in practice.
- Trajectory: 10-step autonomous to 8-step consent-gated; `invoke_agent` fan-out to exactly-once `dispatch_review_runs`; two tiers to three with risk floors; driver session to direct dispatch.
