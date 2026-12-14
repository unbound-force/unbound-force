---
tier: draft
compiled_at: 2026-12-14T10:15:17Z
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
  - uf-workflow-20261026T213500-jay-flowers
  - uf-workflow-20261027T135917-jay-flowers
  - uf-workflow-20261031T183154-jay-flowers
topic: uf-workflow
synthesis_model: gpt-6.2-sol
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
- When extending a JSON failure envelope, update the shared `ToolFailure` type in `.opencode/lib/uf-workflow-types.ts` or add a tool-specific subtype in the same change. [uf-workflow-20261030T212220-jay-flowers]
  Adding `child_session_id` only by spreading it into the `uf_delegate_command` `DELEGATE_FAILED` and `DELEGATE_CANCELLED` responses left the wire field untyped, forced structural casts in tests, and allowed a later rename or removal to compile. [uf-workflow-20261030T212220-jay-flowers]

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
- Checkpoint data is keyed by command and branch, but free-form data is shallow-merged with `Object.assign` across steps within that state: omitted flags survive, and two gates writing `data.iteration` can contaminate each other's resume decisions. [command-design-20261029T132009-jay-flowers, workflow-state-management-20261025T164505-jay-flowers]
  Clear a recovered flag atomically at the decision that consumes it: when granting a fresh budget, write `{"iteration": 0, "budget_exhausted": false}`, and include both fields at every increment. [command-design-20261029T132009-jay-flowers]
  In the `uf.fix-ci` review on PR 868, an increment that wrote only `iteration` would have left the exhaustion flag set, letting a mid-invocation resume mistake it for prior-invocation exhaustion and reset the budget. [command-design-20261029T132009-jay-flowers]
  Verify this by comparing every field that recovery branches on against every writer's recorded shape. [command-design-20261029T132009-jay-flowers]
- Unlike free-form checkpoint data, structured fields must survive both input validation and the persistence constructor: the `phase` schema declares only number, verdict, and inventory, and the constructor stores only verdict, inventory, and `recorded_at`, so a prescribed `phase.iteration` is silently lost even if the spec, command, and scaffold agree on it. [workflow-state-management-20261025T164505-jay-flowers]
  Verify the declared fields, the copied fields, and a write-then-read round trip before approving a structured call shape. [workflow-state-management-20261025T164505-jay-flowers]
- If earlier implementation or verification delivers work enumerated under a later OpenSpec task, reconcile that task's list and checkbox immediately: unchecked boxes drive `/uf.unleash` re-implementation planning, and stale enumerations conceal what actually remains. [openspec-workflow-20261031T213221-jay-flowers]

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
- The intended tasks.md exclusion can fail in production when an unstaged modification is the first porcelain entry: `defaultGitExec` trims stdout, turning `" M path"` into `"M path"`, and `porcelainEntryPath` then slices off the first character of the path, so `specArtifactsDirty` no longer recognizes tasks.md. [uf-workflow-20261031T151916-jay-flowers, uf-workflow-20261102T171705-jay-flowers, uf-workflow-resume-gotcha-20261028T230525-jay-flowers]
  Empty status and staged-only tasks.md status avoid this particular failure; tests that return verbatim porcelain fixtures miss it because they bypass production trimming. [uf-workflow-20261031T151916-jay-flowers]
  The resulting false `spec_review` can send resume back to spec review despite an approving artifact, and re-dispatch cannot clear the false negative while the dirty check still fails. [uf-workflow-20261102T171705-jay-flowers]
  The follow-up belongs in its own spec workflow: preserve porcelain whitespace in the exec path or repair the status prefix before extracting the path, and add coverage that exercises production-style output handling. [uf-workflow-20261031T151916-jay-flowers, uf-workflow-20261102T171705-jay-flowers]
- When resume detection contradicts the freshness contract, verify the latest current-branch specs-mode artifact and its approving verdict directly, check the recorded SHA with `git merge-base --is-ancestor`, and inspect raw `git status --porcelain -- <feature_dir>` for tasks.md-only changes. [uf-workflow-20261102T171705-jay-flowers, uf-workflow-resume-gotcha-20261028T230525-jay-flowers, uf-workflow-resume-20261102T060900-jay-flowers]
  Use the verified artifact and checkpoint claims, together with any explicit human instruction, to decide where to resume rather than blindly re-dispatching a review of unchanged specs. [uf-workflow-20261102T171705-jay-flowers, uf-workflow-resume-20261102T060900-jay-flowers]
- On resumed `/uf.unleash`, Step 6 code-review pre-flight can reuse a green phase checkpoint if it covers the same tree under review and any later changes are outside every check's scope. [uf-workflow-20261031T183152-jay-flowers]
  Verify freshness with short git status, commits since the checkpoint, and worktree HEAD SHA; cite the recorded verdict, failure inventory, timestamp, and freshness derivation in `pre_flight_results` for `dispatch_review_runs`, and rerun the checks on any mismatch. [uf-workflow-20261031T183152-jay-flowers]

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
- In a parented child session, the `gaze-reporter` invocation for review-council Phase 1b of `/uf.unleash` Step 6 fails with “Subagent depth limit reached (1).” [uf-workflow-20261031T183154-jay-flowers]
  Run `gaze report ./internal/scaffold ./cmd/unbound-force --format=json` directly to collect CRAP, quality, classification, and docscan results without an AI adapter. [uf-workflow-20261031T183154-jay-flowers]
  Pass plain package directories: the CRAP analyzer treats patterns such as `./internal/scaffold/...` as literal paths and silently returns an empty `crap` section. [uf-workflow-20261031T183154-jay-flowers]
  The combined JSON for two packages was about 9MB, so use a small Python script to extract `crap.summary`, `quality.quality_summary`, and per-test contract coverage for the changed tests rather than reading the whole file. [uf-workflow-20261031T183154-jay-flowers]
  Treat the report as informational review evidence: for example, `TestRun_ReviewerCapabilitiesPreservedOnRerun` showed 50% contract coverage of `Run`, with one P0 `ReturnValue` gap from the discarded first-run result. [uf-workflow-20261031T183154-jay-flowers]

## Delegation and Protocol Design

- When correcting scaffolded command protocol text, enumerate transcriptions from the diff rather than relying on the reviewer's sync list: check the canonical command, byte-identical scaffold mirror, spec delta requirements and scenarios, design decisions, and completed tasks text. [uf-workflow-20261026T214950-jay-flowers]
  On PR 839, the re-run wording had reached tasks 1.3 even though the reviewer's sync list omitted it; only the command–mirror pair is mechanically checked by `TestEmbeddedAssets_MatchSource`. [uf-workflow-20261026T214950-jay-flowers]
  When the docs gate has already been filed, sync its issue body with the command, mirror, spec delta, design, and other transcriptions in the same commit. [uf-workflow-20261026T214955-jay-flowers, uf-workflow-20261026T214950-jay-flowers]
- When reviewing a runtime capability claim, search the PR's own retrospective learnings first: a dated, specific observation outweighs an unsourced claim. [uf-workflow-20261026T213500-jay-flowers]
  On PR 839, the ADDED requirement, design D3, proposal, command, scaffold mirror, and CHANGELOG claimed parented children could surface human gates directly, but a whole-pipeline `/uf.unleash` delegation hung at the spec-review question gate until the 30-minute cap because `uf_delegate_command` children cannot surface question-tool prompts. [uf-workflow-20261026T213500-jay-flowers]
  Correct every artifact carrying a falsified claim in one pass, including the canonical command, byte-identical scaffold mirror checked by `TestEmbeddedAssets_MatchSource`, spec delta, design, proposal, and CHANGELOG; fixing only the reported location leaves the PR internally contradictory. [uf-workflow-20261026T213500-jay-flowers]
  Re-delegating after an interactive-gate timeout returns the child to the same gate; recover instead by re-anchoring on durable state with `get_progress`, `parse_tasks`, and `git status`, then driving the remaining steps in the parent session. [uf-workflow-20261026T213500-jay-flowers]
- In a fix-loop re-review, grep the changed files for every instance governed by each new retrospective rule, not just the locations named in the original finding. [uf-workflow-20261027T135917-jay-flowers]
  In PR #839, the timeout fix set `timeout: 1800000` for `/uf.unleash`, but the same command still omitted the timeout for `/uf.finale`, silently using the 600,000 ms default for a child expected to wait at a gate until timeout. [uf-workflow-20261027T135917-jay-flowers]
  The same review found that the proposal's What Changes item 5 and tasks.md task 1.4 still promised a PR URL after the expected outcome had been corrected to a commit-approval handoff elsewhere. [uf-workflow-20261027T135917-jay-flowers]
- Define any shorthand where it governs the delegation prompt: “no routing context” must not be read as “omit the work-item description,” which can trigger the fallback “What do you want to build?” question that a parented child cannot surface. [uf-workflow-20261026T214955-jay-flowers]
  Verify where each paused exit fires and distinguish durable resume from fresh restart: `tier-routing-dirty-tree` and `tier-routing-missing-tooling` fire before a feature branch or durable checkpoint exists, so the orchestrator selects the restart path from `[BLOCKED: <variant>]` and re-supplies the description and issue refs. [uf-workflow-20261026T214955-jay-flowers]
  Include a spec scenario for each class; an `implement-phase-checkpoint` scenario alone did not expose the unconditional resume claim in PR 839. [uf-workflow-20261026T214955-jay-flowers]
- State `timeout` alongside the other parameters a command prescribes or omits for `uf_delegate_command`, and compare the expected workload with both the default (600,000 ms) and the maximum. [uf-workflow-20261027T133936-jay-flowers]
  PR 839 recorded whole-pipeline `/uf.unleash` runs timing out at the 30-minute maximum, one at a question gate and one mid-implementation; use such evidence to choose an explicit timeout, document the overrun risk and recovery path, or both. [uf-workflow-20261027T133936-jay-flowers]
- For a child with an unconditional consent gate, frame the expected outcome as a handoff, not completion: `/uf.finale` can check the branch, stage changes, and prepare a commit message, but its Step 3 commit approval requires the human to resume interactively from the child's checkpoints, so a PR URL is not an outcome the delegation itself can promise. [uf-workflow-20261027T133943-jay-flowers]
  Route gate decisions through the orchestrator's own pause-relay question and limit direct-drive recovery to post-consent mechanical steps; a prohibition on re-delegation alone does not prevent wording that licenses a consent bypass. [uf-workflow-20261027T133943-jay-flowers]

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

## Open Conflicts

- **Porcelain parsing:** Multiple investigations attributed false `spec_review` results with unstaged tasks.md-only edits to `defaultGitExec` trimming the first porcelain entry before path extraction. [uf-workflow-20261031T151916-jay-flowers, uf-workflow-20261102T171705-jay-flowers, uf-workflow-resume-gotcha-20261028T230525-jay-flowers]
- **Running tool versus on-disk behavior:** In the issue #901 run, the live tool returned false with tasks.md-only changes, but a local replay over the durable artifacts and git probes returned `specReviewDone` true; that investigation attributed its result to a stale running tool instance rather than to the on-disk implementation. [uf-workflow-resume-20261102T060900-jay-flowers]
