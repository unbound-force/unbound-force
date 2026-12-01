---
tier: draft
compiled_at: 2026-10-25T16:30:15Z
compiled_by: rits/zai-org/glm-5-3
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
---

# UF Workflow

## Current State (October 2026)

### Single-Source Grammars and Value Sets

- `WORKFLOW_TIERS = ["speckit", "openspec", "quick"] as const` in
  `.opencode/lib/unleash-templates.ts` is the single source for the
  tier value set; every surface derives from it (`UnleashTier`,
  `WorkflowTier`, `ExitTierSchema`, and DetectResumeInputSchema's
  zod enum, uf-workflow/index.ts:2410) — the former hand-maintained
  fourth surface is gone. Pattern: `as const` array, unions via
  `(typeof X)[number]`, feed the const to `z.enum()`, name derived
  sites in the doc comment (`UNLEASH_EXIT_VARIANTS` is the exemplar).
- `matchTaskLine` is the single tasks.md normalization point (folds
  CRLF and indentation); `countUncheckedCheckboxes` counts only
  column-0 task lines (`match.indent === ""`) — indented checkbox
  lines are continuation detail, not tasks.
- `countClarificationMarkers` is the shared clarification-marker
  grammar: colon, bare-with-text, and bare forms all extract as
  questions; pluralized/unterminated marker-like text is ignored by
  design. It is the systemic fix for the fallback-form probe loop.

### Artifact Contracts and Cross-Plugin Modules

- Consumer-first schema reconciliation: when a change finally writes
  an artifact an existing consumer reads, derive the field set from
  the consumer's merged spec and code — issue text is intent, merged
  consumer code is contract; path compatibility is not shape
  compatibility.
- `write_unleash_summary` (uf-workflow/index.ts:4611) is the summary
  writing tool; the `persist_unleash_summary` registration is removed
  (a compatibility factory absorbs the old name). Consumer contract:
  top-level camelCase fields (`whatWasBuilt`, `howToVerify`,
  `testResults`), no envelope nesting, pinned by the
  consumer-contract test; non-empty validation plus soft-fail keep
  the artifact an optimization, not a new gate.
- Cross-plugin contracts are pinned by connecting tests: run the real
  producer against mocked `node:fs`, then serve the exact bytes and
  path to the real consumer (write_unleash_summary →
  uf_finale_pr_context, #707); mirrored fixtures cannot catch
  field-path drift. Command-content tests pin distinguishing
  parameters (`review_verdicts`, `learnings_stored`), not tool names.
- Cross-plugin filesystem/state contracts belong in `.opencode/lib/`
  shared modules pinned by drift tests. Open instance: progress
  state — uf-finale/index.ts:560 reconstructs the `.uf/progress/...`
  path rather than importing a shared module.

### Checkpoint and Progress State

- `checkpoint`/`get_progress`/`clear_progress` are factory-built with
  injected dependencies (GitExec, cwd): hermetic mkdtempSync-fixture
  tests, mocked git, real symlink fixtures for defense branches
  (symlink tests lifted branch coverage 74%→91%).
- Filesystem markers (tasks.md checkboxes, dispatch artifacts) are
  authoritative for resumability; they kept /uf.unleash compliant
  when the MCP tools failed schema plumbing — deterministic, so skip
  rather than retry.
- State is keyed by git branch at write time: a checkpoint recorded
  before a mid-workflow branch switch strands under the pre-switch
  key; re-record after the switch.
- Sharp edge: implement-phase checkpoints append `implement-phase-<N>`
  to `completed_steps` regardless of verdict; consumers must consult
  `phases[<N>].verdict` for pass/fail truth. Payload step keys are
  underscore while reconciliation matches hyphenated names.

### Resumability Ordering

- Dispatch-artifact recency is ordered by the envelope timestamp
  field (`writtenAt`, epoch-0 fallback) with filename tie-break — not
  file mtime.
- GitExec contracts (uf_unleash_detect_resume): merge-base
  --is-ancestor exit 0 = ancestor-or-equal, exit 1 (via `.status`) =
  diverged, else fail-closed RESUME_DETECT_ERROR; specs dirty check
  is porcelain over featureDir (only tasks.md excluded; untracked
  dirs DIRTY); code-mode freshness is a pure head_sha string compare.
- Fakes: `readDir` returns bare file names; state I/O tests use the
  `vi.mock("node:fs")` pattern (lstatSync ENOENT default). The
  clarify probe substring-matches "[NEEDS CLARIFICATION" — backticked
  prose in completed specs counts (fail-safe).

### Fallback Semantics

- Fork base refs resolve upstream/main → origin/main → main; fork
  `origin/main` can lag upstream by thousands of commits, making
  `git diff main...HEAD` report phantom files. The closed literal
  candidate set doubles as a command-injection invariant.
- Fallback-form markers (completely bare or colon-empty) extract the
  raw marker text as the question; resolve_clarification logs it
  verbatim into `## Clarifications`, re-matching the grammar, so
  tool-mediated resolution never terminates (`remaining` never
  reaches 0). Terminating paths: manual removal of the marker syntax
  or the human clarify exit; other forms terminate normally.
- Prose-to-tool migrations: the tool's tests are the source of truth
  (normalize_model_name's digit-guard preserves `claude-sonnet-4`);
  claim "behavior pinned to the tested tool," not "zero behavioral
  change."
- `uf_delegate_command` HOST_MODEL_UNAVAILABLE is not locally
  repairable (no model-override parameter): fall back to the task
  tool with subagent_type cobalt-crush-dev plus manual bookkeeping
  (mark_task_complete, checkpoint, format_unleash_exit
  `implement-worker-failed`); the worktree path also works.

## History

- 2026-08: AskUserQuestion→question rename across 24 files — parallelize by file group, scaffold
  assets in lockstep (TestEmbeddedAssets_MatchSource), grammar-check articles after bulk renames.
- 2026-10-08: resolve_base_ref introduced (three-level fork fallback chain, injectable GitExec).
- 2026-10-12: checkpoint plugin replaced static checklists in 4 of 6 command files; agent-executor
  shared-lib extraction (and reversal) taught revert reconciliation and design justification.
- 2026-10-14: MCP checkpoint tools failed deterministically (empty schema object → "input.replace"
  TypeError); filesystem markers kept the pipeline compliant.
- 2026-10-15: consumer-first contract lessons from #716/#707.
- 2026-10-16: grammar disagreement found — countUncheckedCheckboxes counted any-indentation boxes
  while parse_tasks treated indented lines as detail, making skip-to-retrospective unreachable
  (each tool's tests passed while disagreeing). Fixed via the shared matchTaskLine normalization
  point (column-0 counting). Connecting tests established; review-dispatch parsing flagged as a
  fail-open drift risk lacking one.
- 2026-10-17: WORKFLOW_TIERS introduced (PR 745) but initially missed the hand-maintained
  DetectResumeInputSchema z.enum — a fourth validation surface falsifying the drift-impossibility
  claim at birth (fix: grep-sweep and classify every literal). Now derived (index.ts:2410); the
  value set grew two-tier ("speckit"/"openspec") → three-tier with "quick".
- 2026-10-19: fallback-form marker log treadmill documented and pinned by a resume-suite probe
  test over a log-mention-only steady state.
- 2026-10-20/22: branch-key stranding identified; delegate-failure fallback codified;
  implement-phase verdict sharp edge documented.
- Still open: extracting the progress-state filesystem contract into `.opencode/lib/`.

## command-design-20261029T132009-jay-flowers

In uf command checkpoint state (checkpoint/get_progress, keyed by command+branch), the data object is shallow-merged on every write (Object.assign, per openspec/changes/uf-workflow-checkpoint design D3): recording {"iteration": N} over a prior {"iteration": 3, "budget_exhausted": true} yields {"iteration": N, "budget_exhausted": true} — the unmentioned flag survives the write. Any command that branches on a discriminating flag in recovered checkpoint data (exhaustion markers, terminal-state records, gate-passed flags) must clear the flag atomically at the decision point that consumes it — record the full shape ({"iteration": 0, "budget_exhausted": false}) when granting the fresh budget — and every increment site must record the full shape, because a partial-shape increment cannot overwrite a field it does not name. Observed assessing the uf.fix-ci iteration-budget feedback (unbound-force PR 868, October 2026): the proposed exhaustion-marker design relied on "the marker is overwritten at first increment," which the merge semantics do not provide; a mid-invocation resume would have misread the stale marker as prior-invocation exhaustion and reset the budget, violating the command's never-reset-by-resume guardrail. Verification technique: diff every field a checkpoint consumer branches on against every writer's recorded shape.

## openspec-workflow-20261031T213221-jay-flowers

OpenSpec tasks.md checkbox state is consumed by /uf.unleash resume detection — unchecked boxes drive re-implementation planning. When implementation front-loads a later task's enumerated deliverable (e.g., comprehensive unit tests landing as per-task verification under an earlier task's label), the later task's enumeration and checkbox must be reconciled immediately: a stale unchecked box whose enumerated list is already satisfied misleads a resumed implementer into redoing work, while a stale enumeration hides what actually remains.

## uf-workflow-20261026T214950-jay-flowers

When reviewer feedback corrects protocol text in a scaffolded command, enumerate every artifact that transcribes the protocol before scoping the fix: the canonical command file, its byte-identical scaffold mirror (the only mechanically enforced pair, via TestEmbeddedAssets_MatchSource), the OpenSpec spec delta (requirement text and scenarios), design.md decisions, and the completed tasks.md task text. Verified on PR 839 feedback item 4 (2026-10-26): the re-run phrase 'no routing context — the child resumes from its durable state' was transcribed in five places (.opencode/commands/uf.run-pipeline-plan.md:225, the scaffold mirror, the spec delta's ADDED requirement step 4 and its re-run scenario, design D4, and tasks 1.3), while the reviewer's sync list named three (spec req 4, design D4, mirror) — the tasks.md transcription would have silently retained the superseded semantics. Only the mirror pair fails CI on drift; spec, design, and tasks transcription drift is caught by review alone, so the fix surface must be enumerated from the diff, not inherited from the reviewer's list.

## uf-workflow-20261026T214955-jay-flowers

Instruction text that gates delegation prompt contents on a shorthand phrase must define the phrase at the decision point it controls, and resume claims over a paused-exit variant list must be split by where each variant actually fires. Verified on update-run-pipeline-plan PR 839 review (2026-10-26, feedback item 4): the command, spec delta, design D4, and byte-identical scaffold mirror all carried "delegate /uf.unleash again with the same command_path and no routing context — the child resumes from its durable state" unconditionally across all eleven paused-exit variants. Two defects compound: (1) "no routing context" is undefined in the user-facing command and is misreadable as "omit the work-item description," which sends the re-run child into uf_unleash_route_decision's fallback human question ("What do you want to build?") that cannot surface from a parented child session — the delegation hangs until timeout; (2) tier-routing-dirty-tree and tier-routing-missing-tooling exit before any feature branch or durable checkpoint exists (tier-routing checkpoints only on success), so "resumes from durable state" is false for them — the re-run is a fresh restart needing description + issue refs re-supplied, with the orchestrator selecting the path from its [BLOCKED: <variant>] annotation. A spec scenario that exercises only one variant class (implement-phase-checkpoint) hid the over-broad claim from spec review. Authoring-side recipe (complement to the reviewer-check in uf-workflow-20261026T182020-jay-flowers): when command/spec/design text references a tool's exit variants, (a) define every shorthand inline where it gates behavior, (b) state resume/restart semantics per variant class, verified against where each variant fires in the tool source, and (c) include at least one spec scenario per class so an unconditional claim cannot survive review; sync the correction across command, mirror, spec delta, design, and the filed docs-gate issue body in the same commit (compiled/documentation-pipeline).

## uf-workflow-20261027T133936-jay-flowers

A command that prescribes uf_delegate_command delegations must state the timeout parameter alongside every parameter it names or omits: the tool's default (600,000 ms) is far below whole-pipeline runtimes, and silence ships the default invisibly. Verified on update-run-pipeline-plan (PR 839 council review, 2026-10-27): the rewritten /uf.run-pipeline-plan delegation contract enumerated the parameters to omit (task_classification, checkpoint_step, expected_artifact) but never mentioned timeout, while the same PR's learning uf-workflow-20261026T182050 recorded two whole-pipeline /uf.unleash delegations timing out — one at a question gate, one mid-implement — even at the 30-minute maximum. Reviewer check: for every prescribed delegation in a command under review, compare the delegated workload's expected duration against the delegation tool's timeout contract (default and maximum); an unstated timeout on a long-running delegation is an undocumented trade-off requiring an explicit parameter, a design-risk acknowledgment naming the overrun failure mode and its recovery path, or both. Same-PR learnings recording delegation timeouts are the nearest evidence for expected duration.

## uf-workflow-20261027T133943-jay-flowers

When a delegation-based orchestrator routes a child command whose consent gates are unconditional (e.g., /uf.finale's Step 3 commit approval, which fires on every run), the delegation's stated expected outcome must be framed as the wedge/handoff point — the child drives the mechanical pre-work (branch check, staging, commit-message preparation) and wedges at the first consent gate, and the human completes the child command interactively, resuming from the child's checkpoints — not as the child's completion. Two rules follow: (1) a delegation whose child crosses an unconditional question gate can never return the child's end-state artifact, so an "expected outcome: PR URL" style claim is unsatisfiable by the delegation itself; (2) recovery paths for gate wedges must not license the orchestrator to perform the child's consent-gated steps directly, because the orchestrator's question scope excludes those gates — gate decisions must route through the orchestrator's own pause-relay question, and direct-drive must be bounded to post-consent mechanical steps. Observed in the update-run-pipeline-plan review: the two-path gate-timeout recovery ("human clears the gate... or the orchestrator drives the remaining steps directly") is grammatically parsed as licensing consent bypass for the routine finale wedge, since the MUST NOT clause binds only re-delegation.

## uf-workflow-20261030T212220-jay-flowers

uf-workflow envelope extensions: when a plugin tool adds a field to its JSON result envelope (e.g., child_session_id on uf_delegate_command's DELEGATE_FAILED/DELEGATE_CANCELLED envelopes), extend the shared ToolFailure type in .opencode/lib/uf-workflow-types.ts — or introduce a tool-narrowed subtype — in the same change. Spreading the field in at the call site (`{ ...envelope, child_session_id }` in plugins/uf-workflow/index.ts) leaves the wire contract undocumented in the type system, forces tests into `(result as { child_session_id?: string })` structural casts, and removes compiler protection: a later rename or removal compiles cleanly and is caught only by specific runtime assertions. Observed on branch quick/sibling-evidence-agent-guidance (2026-10-30).

## uf-workflow-20261031T151916-jay-flowers

defaultGitExec (.opencode/lib/uf-workflow-types.ts:64-68) applies .trim() to ALL git command output. Porcelain v1 status lines for worktree-modified files begin with a space (" M path"); trim eats that leading space, so porcelainEntryPath's slice(3) (which assumes the "XY path" 2-status-chars-plus-space prefix) cuts one byte into the path ("penspec/...") — the result never equals the excluded tasks.md path, so specArtifactsDirty (uf-workflow index.ts:2635-2643) returns true for ANY worktree-modified file in the feature dir, including pure tasks.md checkbox edits the exclusion is designed to allow. Under this bug the only dirty-check-passing feature-dir states are an empty porcelain or staged/committed tasks.md-only changes ("M  path" survives trim). Symptom: uf_unleash_detect_resume derives spec_review false and every /uf.unleash re-delegation re-runs the ~15-min spec review despite an approving current-branch artifact with matching head SHA. Production-only: unit-test fakes (unleash-resume.test.ts:300, uf-finale.test.ts, sibling-evidence.test.ts) return porcelain fixtures verbatim without trim, so the exclusion tests stay green while production corrupts; golden-output-shape.test.ts:794-797 documents prior awareness of the trim interaction. Found during issue #884 orchestration (2026-10-31): round-2 detection TRUE (clean feature dir, empty status early-return), round-3 detection FALSE (tasks.md checkbox flips). Fix (defaultGitExec must not trim porcelain output, or porcelainEntryPath must tolerate the corrupted prefix) requires its own spec workflow — phase-boundaries rule.

## uf-workflow-20261031T183152-jay-flowers

On a resumed /uf.unleash run (opsx/reviewer-capabilities-init-survival, 2026-10-31), the Step 6 code-review pre-flight soft gate can adopt a recorded green phase checkpoint as its PASS evidence instead of re-running the full aggregate: the implement-phase-3 checkpoint recorded make check fully green (empty failure inventory) at 17:23:29Z on the exact working tree under review, the only subsequent commit flipped tasks.md checkboxes (outside every check's scope), and git status confirmed the identical six-file modification set. The freshness policy that makes this sound: verify tree identity cheaply (git status short list, git log of commits since the checkpoint timestamp, worktree HEAD SHA), cite the checkpoint's recorded verdict, inventory, and timestamp as the evidence, and document the derivation in the pre_flight_results string passed to dispatch_review_runs. This honors the session-resume guard's never-re-run-green principle and the zero-waste behavioral rule without weakening the gate — any mismatch between the recorded state and the current tree falls back to actually running the checks.

## uf-workflow-20261102T171705-jay-flowers

uf_unleash_detect_resume returns a false negative for spec_review whenever the feature dir's tasks.md has unstaged-only checkbox edits — the normal state of an OpenSpec pipeline mid-implementation (observed on branch opsx/split-host-resolution-failure-classes, 2026-11-02). Root cause: defaultGitExec in .opencode/lib/uf-workflow-types.ts applies String.prototype.trim() to every git command's output, which strips the leading space of the porcelain status line " M openspec/changes/<name>/tasks.md"; porcelainEntryPath in .opencode/plugins/uf-workflow/index.ts then runs line.slice(3) on the trimmed "M openspec/..." string and misparses the path (reading "penspec/..." instead of "openspec/..."), so specArtifactsDirty reports the feature directory dirty even though tasks.md checkbox edits are exactly the case the check explicitly excludes. The unit suite (unleash-resume.test.ts) cannot catch this because its fake GitExec returns the porcelain fixture untrimmed while production always trims. Symptom: step_statuses.spec_review false with resume_from "spec_review" even when an approving specs artifact exists under .uf/artifacts/dispatch/, its recorded input_context.head_sha is an ancestor-or-equal of HEAD, and git status --porcelain -- <feature_dir> shows tasks.md as the only entry. A spec-review re-dispatch can never clear the false negative because the dirty check runs regardless of artifact recency — the pipeline would loop forever on resume. Workaround: verify the freshness legs directly (parse the artifact, run git merge-base --is-ancestor <head_sha> HEAD, run the porcelain status and confirm tasks.md is the only entry), then trust the approving artifact plus get_progress completed_steps and continue the pipeline instead of re-dispatching the council. A follow-up change should fix the parsing — either stop trimming porcelain output in the exec path or make specArtifactsDirty re-derive the XY prefix before porcelainEntryPath slices — and extend the fake-exec tests to trim output like production.

## uf-workflow-resume-20261102T060900-jay-flowers

During the opsx/host-fallback-provenance /uf.unleash resume (2026-11-02, the issue #901 pipeline), uf_unleash_detect_resume reported spec_review false while every input of its documented specs-mode freshness rule verified true: the most recent current-branch specs-mode artifact under .uf/artifacts/dispatch (correlation eac48ce9, verdict APPROVE WITH ADVISORIES) recorded head SHA fa51ebed, an ancestor of current HEAD 9e1ff855 (git merge-base --is-ancestor exits 0), and git status --porcelain over the feature directory showed only tasks.md checkbox edits, which the rule explicitly excludes. Re-executing the documented algorithm directly — a node simulation of parseReviewDispatchArtifact and mostRecentArtifact over the real artifact store, plus the two git probes — proved the on-disk uf-workflow plugin code computes specReviewDone true, so the running tool instance's false was stale-tool behavior inconsistent with its own contract (code mode passed only because its recorded head SHA equaled HEAD exactly). The working rule: when a resume-detection tool's output contradicts its documented freshness contract, do not blindly re-run the blocked gate — re-verify each documented input against the durable artifacts (parse the store, run the git probes yourself) and let artifact evidence plus checkpoint claims plus explicit human instruction decide. This avoided a full five-agent council re-review of already-approved, committed, unchanged spec artifacts.

## uf-workflow-resume-gotcha-20261028T230525-jay-flowers

uf_unleash_detect_resume falsely reports spec_review: false mid-implementation on opsx/uf-fix-ci (and any branch) when the ONLY spec-dir dirtiness is an uncommitted tasks.md checkbox edit. Root cause: specArtifactsDirty in .opencode/plugins/uf-workflow/index.ts runs `git status --porcelain` through defaultGitExec, whose .trim() strips the leading space of the first porcelain line (" M path" becomes "M path"); porcelainEntryPath's line.slice(3) then misparses the path so it never equals the excluded tasks.md path and the tree reads as dirty. The approving dispatch artifact (.uf/artifacts/dispatch/6dd7da39-*.json, specs mode, APPROVE WITH ADVISORIES, head SHA 13f6e6a6 ancestor of HEAD) is the authoritative record: spec review for uf-fix-ci is complete and fresh. Workaround for resumed /uf.unleash sessions: verify the dispatch artifact directly (branch + mode + approving verdict + merge-base --is-ancestor) and confirm `git status --porcelain -- <feature_dir>` shows only the tasks.md line, then resume at implement instead of re-running the spec council. Do not re-run the review on unchanged artifacts.

## workflow-state-management-20261025T164505-jay-flowers

Structured sub-objects in tool input schemas persist only their declared fields, while free-form parameters (like the checkpoint tool's ` JSON string) persist anything. In uf-workflow, the `phase:` object's Zod schema declares only number/verdict/inventory and the state-writing constructor copies only {verdict, inventory, recorded_at} — so a spec, command template, and scaffold pins can all agree on a field (phase.iteration) that the tool silently strips at the seam (Zod strips undeclared keys by default). The failure signature: all artifacts quote each other consistently, yet the prescribed call shape diverges from the tool contract. Before approving a change that prescribes a structured tool-call shape, verify three things against the tool source: (1) the input sub-schema's declared fields, (2) the persistence constructor's copied fields, and (3) a write-then-read round-trip test proving the field survives storage and reload. Also remember that free-form ` merges are state-global (Object.assign across all steps), not step-scoped — two gates writing the same data key (e.g. data.iteration) will contaminate each other on resume.

