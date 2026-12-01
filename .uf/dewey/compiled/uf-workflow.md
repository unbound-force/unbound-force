---
tier: draft
compiled_at: 2026-12-01T21:43:28Z
compiled_by: dewey-distill-auto
sources:
  - fix-ask-user-question-tool-name-20260814T174707-jay-flowers
  - fix-ask-user-question-tool-name-20260814T174722-jay-flowers
  - resolve-base-ref-20261008T223700-jay-flowers
  - shared-library-extraction-20261012T005046-jay-flowers
  - shared-library-extraction-20261012T005343-jay-flowers
  - shared-library-extraction-20261012T140007-jay-flowers
  - shared-library-reversal-20261012T151425-jay-flowers
  - uf-workflow-checkpoint-20261012T151614-jay-flowers
  - uf-workflow-checkpoint-20261012T151622-jay-flowers
  - uf-workflow-checkpoint-20261012T151629-jay-flowers
  - uf-workflow-checkpoint-20261012T151636-jay-flowers
  - uf-workflow-plugin-20261014T184910-jay-flowers
  - artifact-contracts-20261015T123100-jay-flowers
  - tool-extraction-20261015T150720-jay-flowers
  - uf-workflow-20261015T210002-jay-flowers
  - artifact-design-20261015T234400-jay-flowers
  - artifact-contracts-20261015T234418-jay-flowers
  - uf-workflow-20261016T135617-jay-flowers
  - uf-workflow-20261016T152643-jay-flowers
  - uf-workflow-20261016T152644-jay-flowers
  - uf-workflow-20261016T162814-jay-flowers
  - uf-workflow-20261016T202424-jay-flowers
  - uf-workflow-20261017T031848-jay-flowers
  - uf-workflow-20261017T033619-jay-flowers
  - uf-workflow-20261019T153503-jay-flowers
  - uf-workflow-20261019T153514-jay-flowers
  - uf-workflow-20261019T153516-jay-flowers
  - uf-workflow-20261019T161127-jay-flowers
  - progress-state-20261020T001115-jay-flowers
  - uf-workflow-20261020T165723-jay-flowers
  - checkpointing-20261022T121654-jay-flowers
  - command-design-20261029T132009-jay-flowers
  - openspec-workflow-20261031T213221-jay-flowers
  - uf-workflow-20261026T214950-jay-flowers
  - uf-workflow-20261026T214955-jay-flowers
  - uf-workflow-20261027T133936-jay-flowers
  - uf-workflow-20261027T133943-jay-flowers
  - uf-workflow-20261030T212220-jay-flowers
  - uf-workflow-20261031T151916-jay-flowers
  - uf-workflow-20261031T183152-jay-flowers
  - uf-workflow-20261102T171705-jay-flowers
  - uf-workflow-resume-20261102T060900-jay-flowers
  - uf-workflow-resume-gotcha-20261028T230525-jay-flowers
  - workflow-state-management-20261025T164505-jay-flowers
topic: uf-workflow
synthesis_model: gpt-6.2-sol
---

# UF Workflow

## Current State (November 2026)

### Single-Source Grammars and Value Sets

- `WORKFLOW_TIERS = ["speckit", "openspec", "quick"] as const` in `.opencode/lib/unleash-templates.ts` is the single source for the tier value set. Every surface derives from it: `UnleashTier`, `WorkflowTier`, `ExitTierSchema`, and `DetectResumeInputSchema`’s Zod enum (`uf-workflow/index.ts:2410`). The former hand-maintained fourth surface is gone. Pattern: use an `as const` array, derive unions via `(typeof X)[number]`, feed the constant to `z.enum()`, and name the derived sites in the doc comment. `UNLEASH_EXIT_VARIANTS` is the exemplar.
- `matchTaskLine` is the single `tasks.md` normalization point; it folds CRLF and indentation. `countUncheckedCheckboxes` counts only column-0 task lines (`match.indent === ""`); indented checkboxes are continuation detail, not tasks.
- `countClarificationMarkers` is the shared clarification-marker grammar: colon, bare-with-text, and bare forms all extract as questions. Pluralized or unterminated marker-like text is ignored by design. It is the systemic fix for the fallback-form probe loop.

### Artifact Contracts and Cross-Plugin Modules

- Reconcile schemas consumer-first. When a change starts writing an artifact an existing consumer reads, derive the field set from the consumer’s merged spec and code. Issue text describes intent; merged consumer code defines the contract. Path compatibility is not shape compatibility.
- `write_unleash_summary` (`uf-workflow/index.ts:4611`) is the summary writing tool. The `persist_unleash_summary` registration is removed; a compatibility factory absorbs the old name. The consumer-contract test pins top-level camelCase fields (`whatWasBuilt`, `howToVerify`, `testResults`) with no envelope nesting. Non-empty validation and soft-fail keep the artifact an optimization, not a new gate.
- Pin cross-plugin contracts with connecting tests: run the real producer against mocked `node:fs`, then serve the exact bytes and path to the real consumer (`write_unleash_summary` → `uf_finale_pr_context`, #707). Mirrored fixtures cannot catch field-path drift. Command-content tests pin distinguishing parameters (`review_verdicts`, `learnings_stored`), not tool names.
- Put cross-plugin filesystem and state contracts in shared `.opencode/lib/` modules and pin them with drift tests. Progress state is still an open instance: `uf-finale/index.ts:560` reconstructs the `.uf/progress/...` path instead of importing a shared module.
- When adding a JSON envelope field, extend `ToolFailure` in `.opencode/lib/uf-workflow-types.ts` or introduce a tool-specific subtype in the same change. For example, spreading `child_session_id` into `uf_delegate_command`’s `DELEGATE_FAILED` and `DELEGATE_CANCELLED` results without typing it left the wire contract undocumented, forced structural casts in tests, and allowed a rename or removal to compile. [uf-workflow-20261030T212220-jay-flowers]

### Checkpoint and Progress State

- `checkpoint`, `get_progress`, and `clear_progress` are factory-built with injected `GitExec` and `cwd`. Tests use hermetic `mkdtempSync` fixtures, mocked git, and real symlinks for defense branches; the symlink tests lifted branch coverage from 74% to 91%.
- Filesystem markers (`tasks.md` checkboxes and dispatch artifacts) are authoritative for resumability. They kept `/uf.unleash` compliant when the MCP tools failed schema plumbing: the failure was deterministic, so skip rather than retry.
- State is keyed by git branch at write time. A checkpoint recorded before a mid-workflow branch switch is stranded under the pre-switch key; re-record after the switch.
- Checkpoint `data` is shallow-merged with `Object.assign` across all steps for the same command and branch, not scoped to the writing step. Omitted keys survive, and two gates that reuse a key such as `data.iteration` can contaminate each other on resume. Audit every field a consumer branches on against every writer’s recorded shape. Clear a discriminator in the same write that consumes it: when granting a fresh budget, record `{"iteration": 0, "budget_exhausted": false}`, and have every increment record both fields. An iteration-only write cannot clear a stale `budget_exhausted: true`; on PR 868, that would have let a mid-invocation `/uf.fix-ci` resume reset its budget. [command-design-20261029T132009-jay-flowers, workflow-state-management-20261025T164505-jay-flowers]
- Structured checkpoint input does not have the same persistence behavior as the free-form `data` JSON string. The `phase` Zod schema declares only `number`, `verdict`, and `inventory`; the state writer uses the number as the key and stores `verdict`, `inventory`, and `recorded_at`. A field such as `phase.iteration` is silently stripped even if the spec, command, and scaffold all prescribe it. Before approving a structured tool call, check the input schema and the persistence constructor, and require a write-then-read round trip for the field. [workflow-state-management-20261025T164505-jay-flowers]
- Implement-phase checkpoints append `implement-phase-<N>` to `completed_steps` regardless of verdict. Consumers must consult `phases[<N>].verdict` for pass/fail truth. Payload step keys use underscores, while reconciliation matches hyphenated names.
- When earlier implementation or verification satisfies a deliverable enumerated under a later OpenSpec task, reconcile that later task’s deliverable list and checkbox immediately. `/uf.unleash` uses unchecked boxes to plan remaining implementation: a stale unchecked box can trigger duplicate work, and a stale list obscures what is actually left. [openspec-workflow-20261031T213221-jay-flowers]

### Resumability Ordering and Freshness

- Dispatch-artifact recency is ordered by the envelope’s `writtenAt` timestamp (epoch-0 fallback), with a filename tie-break—not file mtime.
- `uf_unleash_detect_resume` GitExec contract: `merge-base --is-ancestor` exit 0 means ancestor-or-equal; exit 1 (via `.status`) means diverged; anything else fails closed with `RESUME_DETECT_ERROR`. Specs-mode dirtiness is checked via porcelain status over `featureDir`, with only `tasks.md` excluded; untracked directories are dirty. Code-mode freshness is a pure `head_sha` string comparison.
- Fakes: `readDir` returns bare filenames; state I/O tests use the `vi.mock("node:fs")` pattern with `lstatSync` defaulting to `ENOENT`. The clarify probe substring-matches `"[NEEDS CLARIFICATION"`; backticked prose in completed specs counts as a fail-safe.
- **Known specs-mode false negative:** `defaultGitExec` (`.opencode/lib/uf-workflow-types.ts:64–68`) trims all git output. A first porcelain v1 line of ` M openspec/.../tasks.md` becomes `M openspec/.../tasks.md`; `porcelainEntryPath` then applies `slice(3)` and reads `penspec/...`, defeating the explicit `tasks.md` exclusion. Clean output and staged-only `M  path` do not hit that failure. The resume fixtures return porcelain verbatim, so the exclusion tests stay green while the production path can report `spec_review: false`. Re-dispatching the spec review cannot clear a false dirty result because the dirty check runs regardless of artifact recency. A separate spec workflow should preserve porcelain whitespace at the exec boundary or repair parsing, and add regression coverage that exercises production output handling. [uf-workflow-resume-gotcha-20261028T230525-jay-flowers, uf-workflow-20261031T151916-jay-flowers, uf-workflow-20261102T171705-jay-flowers]
- **When the detector disagrees with durable evidence:** Parse the dispatch store, select the latest current-branch specs-mode artifact, verify its approving verdict and recorded `head_sha` with `git merge-base --is-ancestor <head_sha> HEAD`, and run `git status --porcelain -- <feature_dir>` directly to confirm no changes other than `tasks.md` checkbox edits. If those checks pass, use the artifact and `get_progress` checkpoint evidence, together with any explicit human instruction, to decide where to resume rather than re-running the council on unchanged specs. [uf-workflow-resume-gotcha-20261028T230525-jay-flowers, uf-workflow-20261102T171705-jay-flowers, uf-workflow-resume-20261102T060900-jay-flowers]
- Step 6 code-review pre-flight can reuse a recorded green implement-phase checkpoint when the checked tree still matches. Verify the worktree HEAD, status, and commits since the checkpoint; establish that any intervening change is outside all checks’ scope. In the recorded case, phase 3 had a green `make check` and empty failure inventory, the only later commit flipped `tasks.md` checkboxes, and status showed the same six-file modification set. Cite the verdict, inventory, timestamp, and freshness derivation in `dispatch_review_runs`’s `pre_flight_results`; if the evidence does not match the current tree, run the checks. [uf-workflow-20261031T183152-jay-flowers]

### Delegation and Protocol Design

- Define shorthand inline at the point where it controls the delegation prompt. In PR 839, “no routing context” could be read as omitting the work-item description, sending a parented `/uf.unleash` child into the fallback “What do you want to build?” question that cannot surface and leaves the delegation waiting for timeout. Verify each paused-exit class against where it fires in the tool source: `implement-phase-checkpoint` can resume durable state, but `tier-routing-dirty-tree` and `tier-routing-missing-tooling` fire before a feature branch or durable checkpoint exists. For those early exits, use the `[BLOCKED: <variant>]` annotation to choose a fresh restart and re-supply the description and issue refs. Include a spec scenario per class; a checkpoint-only scenario did not catch the unconditional claim across eleven variants. [uf-workflow-20261026T214955-jay-flowers]
- For protocol corrections, enumerate transcriptions from the diff rather than relying on the reviewer’s sync list. Sync the canonical command, byte-identical scaffold mirror, spec delta requirements and scenarios, design decisions, completed `tasks.md` text, and any filed docs-gate issue body that repeats the protocol. PR 839’s reviewer list missed task 1.3; only the command/mirror pair is mechanically enforced by `TestEmbeddedAssets_MatchSource`. [uf-workflow-20261026T214950-jay-flowers, uf-workflow-20261026T214955-jay-flowers]
- State `timeout` alongside the other named or deliberately omitted `uf_delegate_command` parameters. Compare expected workload duration with the 600,000 ms default and 30-minute maximum. In PR 839, whole-pipeline `/uf.unleash` delegations timed out even at the maximum, once at a question gate and once mid-implementation. Use same-change runtime evidence to choose an explicit timeout, document the overrun and recovery path, or do both. [uf-workflow-20261027T133936-jay-flowers]
- For a child with an unconditional consent gate, describe the expected delegation outcome as the handoff, not child completion. `/uf.finale` can check the branch, stage files, and prepare the commit message, but always reaches Step 3 commit approval; a PR URL is not an achievable result of that delegation alone. Relay the pause through the orchestrator’s own question and let the human complete the child interactively from its checkpoints. Any direct-drive recovery must be limited to post-consent mechanical work; forbidding re-delegation alone does not prevent consent bypass. [uf-workflow-20261027T133943-jay-flowers]

### Fallback Semantics

- Fork base refs resolve `upstream/main` → `origin/main` → `main`. A fork’s `origin/main` can lag upstream by thousands of commits, making `git diff main...HEAD` report phantom files. The closed literal candidate set doubles as a command-injection invariant.
- Fallback-form markers (completely bare or colon-empty) extract the raw marker text as the question. `resolve_clarification` logs it verbatim into `## Clarifications`, where it re-matches the grammar, so tool-mediated resolution does not terminate (`remaining` never reaches 0). Manually remove the marker syntax or use the human clarify exit; other forms terminate normally.
- In prose-to-tool migrations, the tool’s tests are the source of truth. For example, `normalize_model_name`’s digit guard preserves `claude-sonnet-4`. Claim “behavior pinned to the tested tool,” not “zero behavioral change.”
- `uf_delegate_command`’s `HOST_MODEL_UNAVAILABLE` is not locally repairable because there is no model-override parameter. Fall back to the task tool with `subagent_type: cobalt-crush-dev` and manual bookkeeping (`mark_task_complete`, `checkpoint`, `format_unleash_exit` with `implement-worker-failed`); the worktree path also works.

## Open Conflicts

- **Cause of a specs-mode false negative with only `tasks.md` changes:** The porcelain reports attribute the failure to the production `defaultGitExec` trim and `slice(3)` interaction and describe it as reproducible across branches when the tasks file is the only unstaged change. [uf-workflow-resume-gotcha-20261028T230525-jay-flowers, uf-workflow-20261031T151916-jay-flowers, uf-workflow-20261102T171705-jay-flowers]
- **Different finding on issue #901:** On `opsx/host-fallback-provenance`, artifact `eac48ce9` had `APPROVE WITH ADVISORIES`, its SHA `fa51ebed` was an ancestor of `9e1ff855`, and direct porcelain showed only checkbox edits. A simulation using the on-disk artifact selection and freshness logic returned `specReviewDone: true`, while the running tool returned false. That report attributes the discrepancy to stale running-tool behavior rather than the on-disk algorithm. [uf-workflow-resume-20261102T060900-jay-flowers]

## History

- 2026-08: AskUserQuestion → `question` rename across 24 files. Parallelize by file group, keep scaffold assets in lockstep (`TestEmbeddedAssets_MatchSource`), and grammar-check articles after bulk renames.
- 2026-10-08: `resolve_base_ref` introduced the three-level fork fallback chain and injectable `GitExec`.
- 2026-10-12: The checkpoint plugin replaced static checklists in four of six command files. The agent-executor shared-lib extraction and reversal taught revert reconciliation and design justification.
- 2026-10-14: MCP checkpoint tools failed deterministically (empty schema object → `input.replace` `TypeError`); filesystem markers kept the pipeline compliant.
- 2026-10-15: Consumer-first contract lessons from #716/#707.
- 2026-10-16: `countUncheckedCheckboxes` counted boxes at any indentation while `parse_tasks` treated indented lines as detail, making skip-to-retrospective unreachable even though each tool’s tests passed. The shared `matchTaskLine` normalization point fixed the disagreement with column-0 counting. Connecting tests were established; review-dispatch parsing was flagged as a fail-open drift risk without one.
- 2026-10-17: `WORKFLOW_TIERS` arrived in PR 745 but initially missed the hand-maintained `DetectResumeInputSchema` `z.enum`, a fourth validation surface that falsified the drift-impossibility claim at birth. Fix: grep-sweep and classify every literal. The enum is now derived (`index.ts:2410`), and the value set grew from two tiers (`speckit`, `openspec`) to three with `quick`.
- 2026-10-19: The fallback-form marker log treadmill was documented and pinned by a resume-suite probe test over a log-mention-only steady state.
- 2026-10-20/22: Branch-key stranding was identified, the delegate-failure fallback codified, and the implement-phase verdict sharp edge documented.
- Still open: Extract the progress-state filesystem contract into `.opencode/lib/`.
