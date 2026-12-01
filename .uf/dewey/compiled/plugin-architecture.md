---
tier: draft
compiled_at: 2026-12-01T21:29:48Z
compiled_by: dewey-distill-auto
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
synthesis_model: gpt-6.2-sol
---

# Plugin Architecture

## Current State (November 2026)

### Factory & DI Conventions

- Tool factories follow `export function createXxxTool(exec: GitExec, cwd: string)` and return `tool({...})`. There are roughly 30 in uf-workflow and more in uf-finale. Injection enables hermetic tests with mock executors and temporary directories. `GitExec` takes an args array, `(args: string[], cwd: string) => string`, and uses `execFileSync` without a shell.
- `tool()` returns a complex framework-defined generic type. Explicit return-type annotation is impractical, so inference is the sanctioned convention (CS-005 exception).
- Handler output must flow through the structured JSON result envelope, never `console.log` or `console.error`. Handlers run in the OpenCode server process, which shares the TUI's alternate-screen terminal; pipe and capture subprocess stdio rather than inheriting it.
- Prefer readonly or frozen inputs in tool schemas. Extend factories such as `makeProvenance()` for `InvocationProvenance` to accept new fields rather than mutating readonly fields after construction. TypeScript `readonly` is compile-time only.

### Tool Schemas & Runtime Validation

- The SDK recognizes only `args`, a Zod `ZodRawShape`. A plain `parameters:` key is silently ignored, leaving the tool callable but presenting an empty schema to the model and stripping runtime arguments. New parameterized tools MUST declare Zod `args:`; parameterless tools omit the key. If arguments arrive empty, check the declaration style first. The migration is complete: all 11 affected factories now use `args` (eight in uf-workflow and three in uf-finale). [opencode-plugins-20261102T021350-jay-flowers]
- Catch regressions with registration-surface tests that verify input-schema parity at the DE-007 seam. Symptoms include a bash fallback for `git_push`, `uf_finale_ci_poll` returning `INVALID_PR_NUMBER` despite explicit arguments, a bash fallback for `uf_finale_create_pr` as in PR #733, and missing commit model-name attribution from `uf_finale_commit_context` or `normalize_model_name`. The documentation trail is unbound-force/unbound-force#732 (root cause), #740 (docs gate), and unbound-force/website#310 (cross-repo sync). [opencode-plugins-20261102T021350-jay-flowers]
- Schema registration does not replace runtime validation: the host does not enforce the declared Zod `args` shape for object-valued inputs before `execute()`. Pass inputs through the shared `parseToolInput` seam before destructuring. For example, the checkpoint tool should reject `phase: 5` with an `INVALID_INPUT` error that identifies the expected shape, rather than letting it become `requires step "implement-phase-undefined"`. [opencode-plugins-20261103T164609-jay-flowers]

### Shared Validation & Envelope Types

- Shared envelope types (`ToolSuccess`, `ToolFailure`, `ToolResult`) live in `.opencode/lib/uf-workflow-types.ts` and are re-exported from the uf-workflow and uf-finale barrels. invoke-agent and review-dispatch do not re-export them.
- When enriching a success envelope, update three surfaces together: the factory's `description` string (the machine-facing API doc), command templates under `.opencode/commands/` and their scaffold mirrors, and unit tests asserting the field.
- Extract per-tool validation glue at the third verbatim copy (the CS-004 threshold). `resolveRepoRelative`, which centralizes the repo-relative traversal-failure envelope, is the precedent; grep new sibling factories for the shared failure-message prefix.
- The unleash-deterministic-tools increment added ten copies of the `Schema.safeParse(args)` → `INVALID_INPUT` prologue: `uf_delegate_command`, `uf_unleash_detect_resume`, `scan_clarifications`, `resolve_clarification`, `parse_tasks`, `mark_task_complete`, `scan_conflict_markers`, `format_unleash_exit`, `format_unleash_demo`, and `write_unleash_summary`. Extract a helper such as `parseFailure(result)` when the third copy appears: issue formatting, retryability, and the error code are shared envelope policy. To find candidates, grep for `code: "INVALID_INPUT"` and count distinct `execute` bodies containing the same prologue. [plugin-architecture-20261017T124831-jay-flowers]
- Audit the change's total new duplication, not just the helpers it extracts. A new `Mirrors X` comment flags duplication debt, not an exemption. Count call sites for copied blocks longer than roughly ten lines, including the scaffold mirror: three copies in live source are six maintained copies. [plugin-tooling-20261030T140011-jay-flowers]
- Extract shared CLI preflights at the second copy. In `extend-fetch-pr-review-context`, `fetch_pr_checks` and `fetch_failed_run_logs` duplicated the roughly 30-line `gh` availability/auth preflight (`which gh` via `Bun.spawn` with a 5-second `AbortSignal`, then `gh auth status` via `runGhCommand`), bringing it to three copies in the same change that extracted a shared test harness. In a `validateGhCli()`-style helper, classify failures by the thrown error's `ghCode`: the copied catch mislabeled even transient timeouts as non-retryable `gh_auth_failed`, while the main fetch path correctly treated timeouts as retryable. [plugin-tooling-20261030T010344-jay-flowers, plugin-tooling-20261030T140011-jay-flowers]

### Plugin Split, Extraction & Issue Triage

- Shared primitives live in uf-workflow (git operations, model normalization, slug sanitization); command-specific composites live in uf-finale (startup, stage, PR context, CI poll). Both barrels re-export their respective functionality.
- Extracting the finale composites reduced the `uf.finale` command template from 1,104 to 333 lines (~70%) without removing LLM decision points. It later grew to 391 lines with the base-sync step.
- `uf-workflow/index.ts` grew rather than splitting in October. Triage for #741 subsequently verified 5,402 lines, 27 `tool({` registration sites, and the presence of all parser and artifact symbols named by the issue. The mirror-sync constraints still apply. [plugin-extraction-20261102T015044-jay-flowers]
- Extract cohesive modules into `.opencode/lib/`, following the 12-module precedent (`branch-classification.ts`, `review-dispatch-artifact.ts`, `uf-workflow-types.ts`, among others). Each extraction must preserve a byte-identical scaffold mirror for the affected `lib/` and `plugins/` files, pass `scaffold_test.go` drift detection, update `plugin_activation.go` where applicable, and maintain the governance-controlled 94% statements coverage floor for the `.opencode/` Vitest suite. Moving code between modules requires an OpenSpec change under `AGENTS.md`. [plugin-extraction-20261102T015044-jay-flowers]
- Validate refactor issues against the shipped tree: provenance (review-council run ID and dispatch correlation ID), measurable structure claims, named symbols, and a concrete extraction pattern made #741 objectively verifiable. Adjacent work targeting different files, such as #769's review-dispatch test helpers, is related rather than duplicate; coordinate `.opencode/lib/` boundaries when both land. [plugin-extraction-20261102T015044-jay-flowers]
- Before validating an issue proposing a new tool, grep both `.opencode/plugins/` and `internal/scaffold/assets/opencode/plugins/`. A later phase of the same epic can ship the capability without linking the earlier issue: Phase 3 of epic #659 combined #666's proposed `wait_for_ci` and `check_mergeability` capabilities into the shipped `uf_finale_ci_poll` tool. The CHANGELOG recorded the epic as complete and closed, but #666 was never referenced and still targeted prose procedures already removed from `uf.finale.md`. [issue-triage-20261102T032155-jay-flowers]

### Dependency Pins & OpenCode v2 Migration

- `.opencode/package.json` pins `@opencode-ai/plugin` 1.19.0 and Zod 4.6.6, with a Zod override at 4.6.6 forcing nested copies. Vitest 5.0.3 remains a devDependency in this repo only; the scaffold mirror ships no Vitest dependency (lockless install, D2a).
- Four plugins are registered in `opencode.json`: invoke-agent, review-dispatch, uf-workflow, and uf-finale. Registration is by directory, so `index.ts` must remain the barrel entry point.
- `uf setup` installs the latest OpenCode unpinned, which can deliver v2 to hero repos before their v1-only plugins can run on it. The two majors cannot coexist on one machine because both claim the `opencode` command. Avoid a forced cutover with a dual-entry package exporting `{ ...Plugin.define({id, setup}), server() }`: v2 reads `define`/`setup`, and v1 ≥ 1.18.29 reads `server()`. The verified 1.19.0 SDK pin in both the live and scaffold `package.json` satisfies the v1 floor. This packaging removes the rollout-order dependency. [opencode-v2-migration-20261102T023542-jay-flowers]
- For the gated pin change, retain Zod as the single source of truth for tool args and emit v2 JSON Schema with `z.toJSONSchema()`. Capture `ctx.location.directory` at setup because v2 removes `directory` from tool context. Document rollback as a plain revert: `server()` continues to work, so reverting restores v1-only behavior without stranded state. Re-resolve the exact v2.0.x pin when work starts rather than copying the version from the tracking issue. [opencode-v2-migration-20261102T023542-jay-flowers]
- Keep automated dual-path plugin tests runtime-agnostic under `make plugin-test`. Exercise v1 `server()` with fake clients and v2 with a fake `ctx` and a domain-shaped client (`session.prompt`, `session.wait`, `session.context`), so the 94% statements floor remains enforceable with no real runtime installed. Run one real-binary smoke pass per major as one-time manual validation; continuous dual-compatibility verification is tracked separately in CI issue #800. [opencode-v2-migration-20261102T023545-jay-flowers]
- For dual-emission scaffold drift tests (#801, Phase 2), make the `runtimeVersion` probe in `internal/scaffold/plugin_activation.go` injectable so tests can assert both emission shapes deterministically. Depending on installed runtimes would make the tests environment-dependent and unable to enforce both shapes in one CI environment. If the issue omits the seam, flag it as a spec-phase requirement, not a reason to invalidate the issue. [opencode-v2-migration-20261102T003408-jay-flowers]
- Read maintainer comments and the superseding spec during triage. For Phase 1 (#714 under umbrella #797), the maintainer redirected Decision 4 to Speckit spec #799 and corrected the stale 1.4.10 pin to 1.19.0. The spec owns the Constitution-IV coverage strategy; the tracking issue's test workstream remains the technical reference and does not need to duplicate measurable coverage criteria. [opencode-v2-migration-20261102T023545-jay-flowers]

### Cross-Plugin Contracts & Lifecycle Boundaries

- Filesystem and state contracts between plugins (one writes under `.uf/`, another reads) belong in shared `.opencode/lib/` modules with single-sourced path constants, type discriminators, and typed accessors, pinned by drift tests. Precedents include `uf-workflow-types.ts` and `branch-classification.ts`.
- Duplicated contracts fail open silently: a producer relocation or envelope change can make the consumer report “not done” with no error and rerun expensive workflows such as full review councils. Register consumers in the artifact-type registry (`schemas/README.md`).
- **Open — progress-state pair:** uf-workflow writes `.uf/progress/<sanitized-branch>/uf.unleash.json`; uf-finale independently reconstructs the path and reimplements the `completed_steps` and positive-integer guards (`uf-finale/index.ts:560`). The pair is pinned end to end (#707 precedent), but the shared-module extraction has not happened.
- When an extraction touches scaffold mirrors, keep the live and mirrored copies byte-identical and verify identity with drift tests in the same increment.
- The Router-Pattern feasibility review (#757) documented a boundary on the SDK client surface it assessed (1.4.10, not the current dependency pin): no tool-invocation method, so Replicator MCP calls for forge worktree creation, merge, cleanup, and comms reservations remain LLM-driven rather than plugin-native. Plugin code can spawn directory-scoped child sessions through `executeAgentSession` with `query.directory`, as `uf_delegate_command` and `dispatch_review_runs` do. Keep intent-level tools at per-task or per-batch granularity under the 1,800-second (1,800,000 ms) run ceiling; bracket plugin-native batches with LLM-driven MCP calls instead of collapsing a whole phase into one tool. [uf-workflow-20261102T013217-jay-flowers, opencode-v2-migration-20261102T023545-jay-flowers]

### Mirror-Sync Constraints

- Adding a plugin requires six scaffold updates: the `scaffold.go` constant; `isActivationGatedAsset()`; the plugin JSON registration loop and `hasPlugins` check; `isToolOwned()` and `isDivisorAsset()`; the `plugin_activation.go` staging and activation lists; and tests (`expectedAssetPaths`, `task42CanonicalAssets`, `TestRunInit_FreshDir`).
- A new `.opencode/lib/` module imported by activation-gated plugins requires three lockstep Go registrations:
  1. `stageReviewPluginSources`: the probe imports staged plugins through `file://` URLs, and ESM resolves `../../lib/*.js` strictly inside the stage root.
  2. `isToolOwned`: unregistered modules are created once but never refreshed, causing version-skew import failures at startup.
  3. `isDivisorAsset`: unregistered modules are omitted from DivisorOnly deployments.
- Existing guards can miss staging drift. Faked-probe unit tests never execute the staged imports; `TestRunInit_FreshDir`'s count range and D12's partial-run-exits-0 behavior can mask activation failures. `make check` alone proves neither probe success nor registration completeness.
- Closure tests must walk the transitive import graph, derive the expected set from observable staging output rather than reasserting copied lists, and assert every sibling registration list, not just staging.
- Splitting a mirrored plugin file requires lockstep updates to four surfaces: the canonical `.opencode/` tree, the byte-identical `internal/scaffold/assets/` mirror, `expectedAssetPaths`, and `task42CanonicalAssets`. The closure test's import grammar understands only the flat `opencode/lib` layout; extend it before splitting a plugin internally.

## History

- **Oct 7 — Scaffold gating.** Established the six-location activation checklist; omissions surface as SCFR003 test failures.
- **Oct 8 — Inference exception.** Sanctioned inference for framework-wrapped `tool()` returns (CS-005).
- **Oct 12 — DI hardening.** Established injected-`GitExec` factories; moved from shell-mode `(cmd: string, cwd: string)` to args-array execution without a shell (commit `f2d9143`); recorded the `makeProvenance()` readonly-mutation lesson (advisory MEDIUM).
- **Oct 13 — Two-plugin split.** Finale token reduction moved primitives into uf-workflow and composites into uf-finale; the template shrank from 1,104 to 333 lines while preserving LLM decision points.
- **Oct 14 — Output discipline.** Fixed TUI corruption from `console.log` (18 + 32 calls, duplicated in the scaffold tree) and codified the envelope-field documentation surfaces after the `files` gap.
- **Oct 15–16 — SDK defect.** `parameters:` vs. `args:` broke checkpoint and `get_progress`. The “14 legacy tools” count was corrected to eight plus three affected parameterized factories; six parameterless factories were already correct. Grep-verify enumerations. `detect_resume`'s duplicated store motivated shared `lib/` contracts. The 11-factory migration is now complete. [opencode-plugins-20261102T021350-jay-flowers]
- **Oct 16–17 — Staging closure.** Hardened import-closure tests to be transitive, derived, and lockstep. PR #745's 11 factories exposed glue duplication (envelope ×8, CRLF ×3), yielding the third-copy heuristic and `resolveRepoRelative`.
- **Oct 17 — Mirror-sync enumeration.** Recorded the four-surface split requirements, barrel constraint, and flat import grammar when `uf-workflow/index.ts` was 3,860 lines.
- **Oct 20–22 — State contracts.** Flagged silent drift in the progress-state writer/reader pair; pinned it end to end and deferred extraction pending the spec workflow.
- **Oct 25 — Audit.** `uf-workflow/index.ts` was 4,902 lines (grown, not split); `uf.finale` was 391 lines; progress-state extraction remained open.
