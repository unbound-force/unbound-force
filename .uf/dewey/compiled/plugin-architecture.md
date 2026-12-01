---
tier: draft
compiled_at: 2026-10-25T16:32:58Z
compiled_by: rits/zai-org/glm-5-3
sources:
  - plugin-scaffold-20261007T185850-jay-flowers
  - opencode-plugins-20261008T223708-jay-flowers
  - typescript-immutability-20261012T005044-jay-flowers
  - typescript-immutability-20261012T005400-jay-flowers
  - typescript-immutability-20261012T011814-jay-flowers
  - plugin-architecture-20261012T160738-jay-flowers
  - plugin-architecture-20261012T173159-jay-flowers
  - plugin-architecture-20261013T021611-jay-flowers
  - opencode-plugins-20261014T165544-jay-flowers
  - opencode-plugins-20261014T184609-jay-flowers
  - opencode-plugin-sdk-20261015T234420-jay-flowers
  - opencode-plugins-20261016T132709-jay-flowers
  - plugin-architecture-20261016T135615-jay-flowers
  - plugin-activation-20261016T152641-jay-flowers
  - plugin-staging-20261016T162806-jay-flowers
  - plugin-staging-20261016T223739-jay-flowers
  - plugin-architecture-20261017T123523-jay-flowers
  - plugin-activation-20261017T145231-jay-flowers
  - plugin-architecture-20261017T181137-jay-flowers
  - plugin-architecture-20261020T172441-jay-flowers
  - plugin-architecture-20261022T212018-jay-flowers
  - issue-triage-20261102T032155-jay-flowers
  - opencode-plugins-20261102T021350-jay-flowers
  - opencode-plugins-20261103T164609-jay-flowers
  - opencode-v2-migration-20261102T003408-jay-flowers
  - opencode-v2-migration-20261102T023542-jay-flowers
  - opencode-v2-migration-20261102T023545-jay-flowers
  - plugin-architecture-20261017T124831-jay-flowers
  - plugin-extraction-20261102T015044-jay-flowers
  - plugin-tooling-20261030T010344-jay-flowers
  - plugin-tooling-20261030T140011-jay-flowers
  - uf-workflow-20261102T013217-jay-flowers
topic: plugin-architecture
---

# Plugin Architecture

## Current State (October 2026)

### Factory & DI Conventions

- Tool factories follow `export function createXxxTool(exec: GitExec, cwd: string)` returning
  `tool({...})` — ~30 in uf-workflow, more in uf-finale; injection enables hermetic testing
  with mock executors and temp directories. `GitExec` is the args-array
  `(args: string[], cwd: string) => string` via `execFileSync`, no shell.
- `tool()` returns a complex framework-defined generic type; explicit return-type annotation
  is impractical, so inference is the sanctioned convention (CS-005 exception).
- The SDK recognizes only the `args` key (zod ZodRawShape); a `parameters` key is silently
  ignored — empty schemas, stripped runtime arguments. New tools MUST declare zod `args:`;
  parameterless tools omit the key; parameters arriving empty indicate wrong declaration style.
- Handler output must flow through the structured JSON result envelope — never
  `console.log`/`console.error`: handlers run in the opencode server process sharing the
  TUI's alternate-screen terminal; subprocess stdio piped and captured, never inherited.
- TypeScript immutability: prefer readonly/frozen inputs in tool schemas; extend factories
  (e.g., `makeProvenance()` for `InvocationProvenance`) to accept new fields rather than
  mutating readonly fields post-construction — TS readonly is compile-time only.
- Extract per-tool validation glue at the third verbatim copy (CS-004 threshold);
  `resolveRepoRelative` (repo-relative traversal-failure envelope) is the precedent —
  grep new sibling factories for the shared failure-message prefix.

### Shared Library & Envelope Types

- Shared envelope types (`ToolSuccess`/`ToolFailure`/`ToolResult`) live in
  `.opencode/lib/uf-workflow-types.ts`, re-exported from the uf-workflow and uf-finale
  barrels; invoke-agent and review-dispatch do not re-export them.
- Enriching a success envelope moves three documentation surfaces together: the factory's
  `description` string (machine-facing API doc), command templates under
  `.opencode/commands/` plus their scaffold mirrors, and unit tests asserting the field.

### Plugin Split

- Shared primitives live in uf-workflow (git ops, model normalization, slug sanitization);
  command-specific composites in uf-finale (startup, stage, PR context, CI poll); both re-export.
- The uf.finale command template dropped 1,104 -> 333 lines (~70%) at extraction while
  preserving all LLM decision points; it has since regrown to 391 lines (base-sync step).
- `uf-workflow/index.ts` is now 4,902 lines — it grew rather than split, so the
  mirror-sync constraints below remain live.

### Dependency Pins

- `.opencode/package.json` pins @opencode-ai/plugin 1.19.0, zod 4.6.6 (with a zod
  override at 4.6.6 forcing nested copies); vitest 5.0.3 stays in this repo's
  devDependencies only — the scaffolded mirror ships none (lockless install, D2a).
- Four plugins are registered in `opencode.json` (invoke-agent, review-dispatch, uf-workflow,
  uf-finale); registration is by directory, so `index.ts` must remain the barrel entry point.

### Cross-Plugin Contracts

- Filesystem/state contracts between plugins (one writes under `.uf/`, another reads) belong in
  `.opencode/lib/` shared modules — single-sourced path constants, type discriminators, typed
  accessors — drift-test-pinned; precedents: `uf-workflow-types.ts`, `branch-classification.ts`.
- Duplicated contracts fail open silently: a producer-side relocation or envelope change
  makes the consumer report "not done" with no error, re-running expensive workflows (full
  review councils); register consumers in the artifact-type registry (schemas/README.md).
- OPEN — progress-state pair: uf-workflow writes `.uf/progress/<sanitized-branch>/uf.unleash.json`
  while uf-finale independently reconstructs the path and re-implements the
  completed_steps / positive-integer guards (uf-finale/index.ts:560); test-pinned
  end-to-end (issue #707 precedent), but the shared-module extraction has not happened.
- When an extraction touches scaffold mirrors, live and mirrored copies must remain
  byte-identical, with drift tests verifying identity in the same increment.

### Mirror-Sync Constraints

- Adding a new plugin requires six scaffold updates: scaffold.go constant,
  `isActivationGatedAsset()`, plugin JSON registration loop and hasPlugins check,
  `isToolOwned()`/`isDivisorAsset()`, plugin_activation.go staging and activation
  lists, and tests (expectedAssetPaths, task42CanonicalAssets, TestRunInit_FreshDir).
- A new `.opencode/lib/` module imported by the activation-gated plugins requires three
  lockstep Go registrations: (1) `stageReviewPluginSources` asset list — the probe imports
  staged plugins via file:// URLs and ESM resolves `../../lib/*.js` strictly inside the
  stage root; (2) `isToolOwned` — unregistered modules are created once but never
  refreshed (version-skew import failures at startup); (3) `isDivisorAsset` —
  unregistered modules drop from DivisorOnly deployments.
- Existing guards miss staging drift: faked-probe unit tests never execute staged imports,
  and TestRunInit_FreshDir's count range plus D12's partial-run-exits-0 mask activation
  failures — `make check` proves neither probe success nor registration completeness.
- Closure tests must walk the import graph transitively, derive the expected set from
  observable staging output (not re-asserted copied lists), and assert every sibling
  registration list — not just staging.
- Splitting a mirrored plugin file requires lockstep updates to four surfaces: the canonical
  `.opencode/` tree, the byte-identical `internal/scaffold/assets/` mirror,
  `expectedAssetPaths`, and `task42CanonicalAssets`; the closure test's import grammar
  understands only the flat `opencode/lib` layout — extend it before any plugin-internal split.

## History

- **Oct 7 — scaffold gating.** Six-location activation checklist; misses surface as SCFR003 test failures.
- **Oct 8 — inference exception.** Framework-wrapped `tool()` returns: inference sanctioned (CS-005).
- **Oct 12 — DI hardening.** Injected-GitExec factories established; `GitExec` moved from
  shell-mode `(cmd: string, cwd: string)` to args-array, no shell (commit f2d9143);
  `makeProvenance()` readonly-mutation lessons (advisory MEDIUM).
- **Oct 13 — two-plugin split.** finale-token-reduction moved primitives to uf-workflow,
  composites to uf-finale; template cut ~70% (1,104 -> 333 lines), LLM decision points kept.
- **Oct 14 — output discipline.** TUI corruption from console.log fixed (18 + 32 calls,
  duplicated in scaffold tree); envelope-field doc surfaces codified (`files` gap).
- **Oct 15-16 — SDK defect.** `parameters:` vs `args:` broke checkpoint/get_progress; "14
  legacy tools" corrected to 8 + 3 parameterized factories (6 parameterless, correct) —
  grep-verify enumerations; detect_resume's duplicated store motivated lib/ contracts.
- **Oct 16-17 — staging closure.** Import-closure tests hardened (transitive, derived,
  lockstep); PR 745's 11 factories exposed glue duplication (envelope x8, CRLF x3),
  yielding the third-copy heuristic and `resolveRepoRelative`.
- **Oct 17 — mirror-sync enumeration.** Four-surface split lockstep enumerated at
  uf-workflow/index.ts 3,860 lines; barrel and flat-grammar constraints recorded.
- **Oct 20-22 — state contracts.** Progress-state writer-reader pair flagged as silent-drift
  risk; test-pinned end-to-end, extraction deferred pending spec ceremony.
- **Oct 25 — audit.** uf-workflow/index.ts at 4,902 lines (grew, not split); uf.finale at
  391 lines; progress-state extraction still OPEN.

## issue-triage-20261102T032155-jay-flowers

Triage tool-creation issues against shipped plugin code before validating them: epic #659's finale-token-reduction change (Phase 3) implemented issue #666's proposed wait_for_ci/check_mergeability capability as the merged uf_finale_ci_poll tool in the uf-finale plugin — completing and closing the epic in CHANGELOG — without ever referencing #666, leaving the child issue stale with a false premise (the uf.finale.md prose procedures it targets no longer exist). When an issue proposes creating new tools, grep .opencode/plugins/ and internal/scaffold/assets/opencode/plugins/ for an existing implementation first; same-epic later-phase changes routinely subsume earlier-phase issues without linking them.

## opencode-plugins-20261102T021350-jay-flowers

The fix-tool-args-schema-mismatch migration is complete: all 11 tool factories in .opencode/plugins/uf-workflow/index.ts (8) and .opencode/plugins/uf-finale/index.ts (3) now declare parameters via zod `args`, closing the "legacy tools need migration" state recorded in learning opencode-plugin-sdk-20261015T234420-jay-flowers. Runtime symptom signatures that indicate this failure class has regressed (all silent at the registration site, since @opencode-ai/plugin emits no error for a plain `parameters:` key): the model falls back to bash for git_push; uf_finale_ci_poll returns INVALID_PR_NUMBER despite explicit args; uf_finale_create_pr requires a bash fallback (as PR #733 did); and commit model-name attribution (uf_finale_commit_context / normalize_model_name) goes missing. Detection belongs in registration-surface tests verifying input-schema parity (the DE-007 seam) because the tools remain callable while presenting empty schemas to the model. Documentation trail: unbound-force/unbound-force#732 (root cause), #740 (docs gate record), unbound-force/website#310 (cross-repo sync).

## opencode-plugins-20261103T164609-jay-flowers

The OpenCode plugin host does not enforce a tool's declared zod `args` shape before `execute()` runs — the declaration is documentation-grade for object-valued args. An arg that execute() destructures (e.g., the uf-workflow checkpoint tool's `phase`) must be re-validated inside execute through the plugin's shared `parseToolInput` seam; otherwise malformed input such as a bare `phase: 5` surfaces as downstream type garbage (`requires step "implement-phase-undefined"`) instead of a shape-naming `INVALID_INPUT` error.

## opencode-v2-migration-20261102T003408-jay-flowers

Testability constraint for dual-emission scaffolds under the OpenCode v2 migration (discovered triaging unbound-force#801, Phase 2): v1 and v2 cannot be installed side by side — both claim the `opencode` command (umbrella #797 verified fact) — so drift tests asserting BOTH emission shapes cannot rely on real runtimes being present in CI. The runtimeVersion probe (unbound-force: internal/scaffold/plugin_activation.go) must be an injectable/stubbed seam so each shape is asserted deterministically under a simulated runtime version; without that seam, the done-when criterion "drift tests enforce both shapes" is satisfiable only via environment-dependent e2e on machines running one major or the other, violating the repo testability principle (tests must not depend on external environment state). Triage check for dual-emission migration issues: does the issue or its spec name the probe-injection seam? If not, flag it as a spec-phase requirement — the gap does not block issue validity, but the spec that implements it must define the seam for the dual-shape assertions to be CI-enforceable.

## opencode-v2-migration-20261102T023542-jay-flowers

When a distribution channel installs a platform's new major version unpinned (e.g., `uf setup` installing latest opencode, delivering v2 binaries to hero repos while v1 plugin implementations cannot run there) and the two majors cannot coexist on one machine (v1/v2 both use the `opencode` command), a forced-cutover migration is avoidable via dual-entry plugin packaging: one package exporting `{ ...Plugin.define({id, setup}), server() }` loads on v2 (reads define+setup) and on v1 >= 1.18.29 (reads server()), making rollout order irrelevant across the fleet. Verified during #714 triage (umbrella #797 verified facts): `@opencode-ai/plugin` is pinned at 1.19.0 in both `.opencode/package.json` and `internal/scaffold/assets/opencode/package.json`, satisfying the v1 floor, so the dual form works on v1 as-is. Operational prerequisites for the accompanying gatekept pin change: keep zod as the single source of truth for tool args and emit v2 JSON Schema via `z.toJSONSchema()`; capture `ctx.location.directory` at setup (v2 removes `directory` from tool context); document rollback as plain revert — `server()` keeps working, so reverting restores v1-only behavior without stranded state; and re-resolve the exact v2.0.x pin at work start rather than trusting the version quoted when the tracking issue was filed.

## opencode-v2-migration-20261102T023545-jay-flowers

Dual-form plugin port test design (validated triaging unbound-force#714, Phase 1 of the opencode v2 migration umbrella #797): because the v1 and v2 runtimes cannot coexist on one machine (both claim the `opencode` command), the automated dual-path suite must be runtime-agnostic — v1-path tests exercise `server()` with fake clients while v2-path tests use a fake `ctx` with a domain-shaped client (session.prompt/wait/context), both under `make plugin-test` — so the 94% statements coverage floor stays enforceable in CI with no real runtime present. Real-binary E2E smoke (one v1 pass, one v2 pass) is correctly scoped as one-time manual validation; continuous dual-compat verification is carried by a separate CI v2-leg issue (#800). Triage corollary: when a maintainer comment supersedes a tracking issue's decisions (on #714, Decision 4 was redirected to Speckit spec #799 and the stale 1.4.10 pin corrected to the verified 1.19.0), the Constitution-IV coverage-strategy requirement is owned by the spec artifact of record; the issue's test workstream remains the technical reference and does not itself need measurable coverage criteria to be a valid tracker. Assessing the body in isolation would both use stale pin data and misattribute a missing-coverage-strategy finding to an issue whose spec now carries that responsibility.

## plugin-architecture-20261017T124831-jay-flowers

Plugin tool factories that validate input via Schema.safeParse(args) plus a hand-rolled issues-to-failure(INVALID_INPUT) envelope replicate that block once per new tool. The unleash-deterministic-tools increment added ten verbatim copies to plugins/uf-workflow/index.ts (uf_delegate_command, uf_unleash_detect_resume, scan_clarifications, resolve_clarification, parse_tasks, mark_task_complete, scan_conflict_markers, format_unleash_exit, format_unleash_demo, write_unleash_summary), violating CS-004's more-than-two-locations extraction rule and doubling every future envelope-policy edit through the byte-identical scaffold mirror. Rule of thumb: when a plugin's third tool factory opens with the same safeParse-to-failure prologue as its siblings, extract a shared parseFailure(result) helper in that same change — the block encodes envelope policy (issue formatting, retryability, error code), which is exactly the kind of knowledge that must not live in N places. Detection heuristic: grep the plugin for `code: "INVALID_INPUT"` and count distinct enclosing execute bodies; each occurrence beyond two is a CS-004 violation that a mirror sync will later double.

## plugin-extraction-20261102T015044-jay-flowers

Plugin module extraction in unbound-force (verified while triaging #741, uf-workflow index decomposition): extracting cohesive modules from .opencode/plugins/*/index.ts into .opencode/lib/ follows the shipped 12-module lib precedent (branch-classification.ts, review-dispatch-artifact.ts, uf-workflow-types.ts, ...) and carries four per-extraction obligations the implementing change must hold: (1) a byte-identical scaffold mirror under internal/scaffold/assets/opencode/ (lib/ and plugins/ subtrees) enforced by scaffold_test.go drift detection; (2) registration in plugin_activation.go where applicable; (3) the 94% statements coverage floor on the .opencode/ vitest suite (governance-controlled); (4) an OpenSpec change, since moving code between modules requires a spec workflow per AGENTS.md. Refactor follow-up issues that cite provenance (review-council run ID + dispatch correlation ID), quantify structure claims (line counts, named symbols), and name the target extraction pattern triage as objectively VALID — every #741 claim verified at triage time (5,402-line index.ts, 27 tool({ registration sites, all named parser/artifact symbols present). Adjacent-scope issues targeting different files (#769, review-dispatch test helpers) are related, not duplicates; coordinate .opencode/lib/ module boundaries when both land.

## plugin-tooling-20261030T010344-jay-flowers

When adding sibling tools to an OpenCode plugin, a comment reading "Mirrors X's prologue" marks DRY debt, not an exemption from it. In extend-fetch-pr-review-context, the gh availability/auth prologue (~30 lines: `which gh` Bun.spawn with 5s AbortSignal + `gh auth status` via runGhCommand) was copied verbatim into fetch_pr_checks and fetch_failed_run_logs, producing three near-identical copies in the same change that extracted a shared test harness citing CS-004's more-than-two-locations rule. The copying also tripled the blast radius of a pre-existing classification quirk: any `gh auth status` failure, including a transient timeout, is rebranded gh_auth_failed (retryable: false) by the prologue's catch, while the main fetch path correctly classifies timeouts as retryable. Extract shared prologues into a validateGhCli()-style helper at the second copy, and classify failures by the thrown error's ghCode annotation rather than rebranding in the catch.

## plugin-tooling-20261030T140011-jay-flowers

In a repo whose plugin source carries a byte-identical scaffold mirror, every duplication is doubled: a 3-copy prologue in .opencode/plugins/review-dispatch/index.ts is 6 copies once the internal/scaffold/assets mirror is counted, so DRY thresholds are effectively crossed earlier than they appear. When a change both extracts shared helpers (citing the DRY convention pack) and simultaneously adds new verbatim copies elsewhere in the same file, audit the change's TOTAL new-duplication footprint — planned consolidations and unplanned copies routinely co-occur. Review signal: "Mirrors X" comments in newly added code mark duplication debt, not exemption from it; count call sites of any copied block over ~10 lines, including mirror copies, before approving.

## uf-workflow-20261102T013217-jay-flowers

Feasibility boundary for Router-Pattern lifecycle collapse in the uf-workflow plugin suite (corroborated while triaging unbound-force/unbound-force#757): the @opencode-ai/plugin SDK (1.4.10) exposes no tool-invocation method on its client — Replicator MCP tools (forge worktree create/merge/cleanup, comms reservations) can only be invoked by the LLM, never from plugin code. Plugin code CAN spawn directory-scoped child sessions (executeAgentSession with query.directory — the mechanism behind uf_delegate_command and dispatch_review_runs). Agent runs are bounded by a 1,800s (1,800,000 ms) timeout ceiling, so intent-level tools must stay at per-task or per-batch granularity; whole-phase mega-tools exceed the ceiling. Any lifecycle-collapse design must therefore bracket LLM-driven MCP calls around plugin-native batch execution rather than absorbing the full lifecycle into one tool.

