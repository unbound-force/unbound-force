---
tier: draft
compiled_at: 2026-12-20T20:35:38Z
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
  - deterministic-execution-20261207T034705-jay-flowers
  - issue-triage-20261102T011857-jay-flowers
  - issue-triage-20261102T023701-jay-flowers
  - issue-triage-20261102T025752-jay-flowers
  - issue-triage-20261102T025755-jay-flowers
  - issue-triage-20261102T031641-jay-flowers
  - plugin-sdk-migration-security-20261016T172843-jay-flowers
  - review-dispatch-20261103T111059-jay-flowers
  - review-dispatch-20261103T111102-jay-flowers
  - review-dispatch-20261103T111107-jay-flowers
  - review-dispatch-20261103T164611-jay-flowers
  - scaffold-drift-20261108T180417-jay-flowers
  - spec-authoring-20261115T014032-jay-flowers
  - test-infrastructure-20261206T231413-jay-flowers
  - determinism-20261207T004845-jay-flowers
topic: plugin-architecture
synthesis_model: gpt-6.2-sol
---

# Plugin Architecture

## Current State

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
- The migration is complete: all 11 parameterized factories use zod `args`, eight in uf-workflow and three in uf-finale. [opencode-plugins-20261102T021350-jay-flowers]
  Check input-schema parity at the DE-007 registration seam: a stray `parameters:` key emits no registration error, leaving the tool callable but presenting an empty schema to the model. [opencode-plugins-20261102T021350-jay-flowers]
  Regression signatures include bash fallbacks for `git_push` or `uf_finale_create_pr` (as in PR #733), `uf_finale_ci_poll` returning `INVALID_PR_NUMBER` despite explicit arguments, and missing commit model-name attribution through `uf_finale_commit_context` or `normalize_model_name`. [opencode-plugins-20261102T021350-jay-flowers]
  See unbound-force/unbound-force#732 for the root cause, #740 for the docs gate, and unbound-force/website#310 for the cross-repo sync. [opencode-plugins-20261102T021350-jay-flowers]
- When reviewing a migration from `parameters:` to `args:`, verify that `execute` bodies are byte-identical, zod types and optionality exactly match the execute annotations, and no `.default()` changes semantics for direct execute callers. [plugin-sdk-migration-security-20261016T172843-jay-flowers]
  With those checks satisfied, the migration adds schema-based defense in depth without removing runtime guards. [plugin-sdk-migration-security-20261016T172843-jay-flowers]
- The host does not enforce the declared zod `args` shape for object-valued input before `execute()` runs, so revalidate destructured inputs through the shared `parseToolInput` seam. [opencode-plugins-20261103T164609-jay-flowers]
  For example, a checkpoint input of `phase: 5` should yield an `INVALID_INPUT` that names the expected shape, not a downstream error about a required step named `implement-phase-undefined`. [opencode-plugins-20261103T164609-jay-flowers]
- A new input field must be present in the internal Zod schema, the host-facing `args` shape, and the tool `description`: the host derives the model-facing schema from `args` and can strip undeclared fields even when direct execute tests pass. [review-dispatch-20261103T111059-jay-flowers, review-dispatch-20261103T111102-jay-flowers]
  Register the internal schema's shape directly (`args: XxxInputSchema.shape`), as the other schema-backed review-dispatch tools do, rather than duplicating it in an inline block. [review-dispatch-20261103T111102-jay-flowers]
  In PR #929, `consolidate_dispatch` declared `detail` internally but not in its inline `args` or description, so RD-FR-049 summary mode was unreachable through the host; `args: ConsolidateDispatchInputSchema.shape` prevents that registration drift. [review-dispatch-20261103T111059-jay-flowers, review-dispatch-20261103T111102-jay-flowers]
  Review the tool `description` and the argument `describe()` text as part of the contract: direct builder tests in `summary-retrieval.test.ts` passed while the registered description still said “returns the payload JSON,” leaving summary mode and the breaking compact-finalization shape undiscoverable outside the five updated commands. [review-dispatch-20261103T111107-jay-flowers]
- Handler output must flow through the structured JSON result envelope — never
  `console.log`/`console.error`: handlers run in the opencode server process sharing the
  TUI's alternate-screen terminal; subprocess stdio piped and captured, never inherited.
- TypeScript immutability: prefer readonly/frozen inputs in tool schemas; extend factories
  (e.g., `makeProvenance()` for `InvocationProvenance`) to accept new fields rather than
  mutating readonly fields post-construction — TS readonly is compile-time only.
- Extract per-tool validation glue at the third verbatim copy (CS-004 threshold);
  `resolveRepoRelative` (repo-relative traversal-failure envelope) is the precedent —
  grep new sibling factories for the shared failure-message prefix.
- The unleash-deterministic-tools increment added ten verbatim `Schema.safeParse(args)`-to-`INVALID_INPUT` prologues in uf-workflow; at the third copy, extract a shared `parseFailure(result)` helper so issue formatting, retryability, and the error code are maintained in one place. [plugin-architecture-20261017T124831-jay-flowers]
  To spot the duplication, grep for `code: "INVALID_INPUT"` and count distinct enclosing `execute` bodies with the same prologue. [plugin-architecture-20261017T124831-jay-flowers]
- Treat “Mirrors X” comments as duplication warnings: three source copies become six with the byte-identical scaffold mirror, so audit the change’s total new duplication even when it also extracts helpers, and count copies of blocks over roughly 10 lines, including the mirror. [plugin-tooling-20261030T010344-jay-flowers, plugin-tooling-20261030T140011-jay-flowers]
  In review-dispatch, adding `fetch_pr_checks` and `fetch_failed_run_logs` brought the shared gh availability/auth prologue to three copies even as the same change extracted a test harness under CS-004. [plugin-tooling-20261030T010344-jay-flowers, plugin-tooling-20261030T140011-jay-flowers]
  Extract a `validateGhCli()`-style helper at the second copy and preserve the thrown error’s `ghCode`: the copied catch incorrectly turned even transient `gh auth status` timeouts into non-retryable `gh_auth_failed`, while the main fetch path treated timeouts as retryable. [plugin-tooling-20261030T010344-jay-flowers]

### Shared Library & Envelope Types

- Shared envelope types (`ToolSuccess`/`ToolFailure`/`ToolResult`) live in
  `.opencode/lib/uf-workflow-types.ts`, re-exported from the uf-workflow and uf-finale
  barrels; invoke-agent and review-dispatch do not re-export them.
- Enriching a success envelope moves three documentation surfaces together: the factory's
  `description` string (machine-facing API doc), command templates under
  `.opencode/commands/` plus their scaffold mirrors, and unit tests asserting the field.
- When host-assembled finalization input carries provenance emitted by the plugin itself, use `z.preprocess` at the input boundary to strip exactly the known key before parsing with the strict schema; do not widen the persisted artifact contract. [review-dispatch-20261103T164611-jay-flowers]
  In unbound-force/unbound-force#931, `read_only` on dispatch runs triggered 54 rejections across 39 sessions when host-assembled input hit the same `.strict()` schema used for persisted artifacts. [review-dispatch-20261103T164611-jay-flowers]

### Plugin Split

- Shared primitives live in uf-workflow (git ops, model normalization, slug sanitization);
  command-specific composites in uf-finale (startup, stage, PR context, CI poll); both re-export.
- The uf.finale command template dropped 1,104 -> 333 lines (~70%) at extraction while
  preserving all LLM decision points; it has since regrown to 391 lines (base-sync step).
- At #741 triage, uf-workflow’s `index.ts` was 5,402 lines with 27 `tool({` registration sites, and all parser and artifact symbols named in the issue were present. [plugin-extraction-20261102T015044-jay-flowers]
- For cohesive extractions from plugin barrels, follow the shipped 12-module `.opencode/lib/` precedent: preserve the byte-identical `lib/` and `plugins/` scaffold mirrors checked by `scaffold_test.go`, update `plugin_activation.go` where applicable, maintain the 94% statements coverage floor for the `.opencode/` vitest suite, and use an OpenSpec change as required by `AGENTS.md`. [plugin-extraction-20261102T015044-jay-flowers]
- Verify extraction proposals against review-council run and dispatch correlation IDs, line counts, named symbols, and the proposed module pattern; related issues targeting different files, such as #741 and #769, are not duplicates, but should coordinate `.opencode/lib/` boundaries. [plugin-extraction-20261102T015044-jay-flowers]
- Recount against HEAD and record current numbers in the triage assessment: #769 was filed on 2026-10-19 citing a 5,992-line review-dispatch `index.ts` and seven local `withBun` helpers; by 2026-11-01 the file had grown to 8,634 lines. [issue-triage-20261102T011857-jay-flowers]
  By then, `.opencode/test/helpers/bun-runtime.ts` served two of the original suites and five newer ones, six local `withBun` copies remained, and the post-filing `read-diff-chunk.test.ts` had added its own `withBun` and `scratchProject` copies. [issue-triage-20261102T011857-jay-flowers]
  Split independent test-only work from production and scaffold-twin work, and link the issues to preserve shared provenance. [issue-triage-20261102T011857-jay-flowers]
- Before validating a tool-creation issue, grep `.opencode/plugins/` and `internal/scaffold/assets/opencode/plugins/` for shipped equivalents: later phases of the same epic can subsume child issues without linking them. [issue-triage-20261102T032155-jay-flowers]
  Phase 3 of epic #659 shipped the proposed `wait_for_ci` and `check_mergeability` capabilities together as `uf_finale_ci_poll` and closed the epic in the CHANGELOG without referencing #666, leaving that issue targeting prose procedures no longer present in `uf.finale.md`. [issue-triage-20261102T032155-jay-flowers]
- Search for the underlying logic as well as the proposed tool name: #673 proposed `classify_paths` in uf-workflow, but the change-profile computation feeding `plan_review_dispatch` in `.opencode/plugins/review-dispatch/index.ts` already covered security, cli-ux, test-quality, documentation, ci-cd, dependencies, and standard, plus `security_sensitive`, `user_facing`, and `tier`. [issue-triage-20261102T025752-jay-flowers, issue-triage-20261102T025755-jay-flowers]
  Treat “encode all patterns in the new tool” as a duplication warning: extract the existing classifier as a pure function in `.opencode/lib/` and wrap it with a thin tool, following `classifyBranch`, `matchTaskLine`, and `sanitizeSlug`. [issue-triage-20261102T025752-jay-flowers, issue-triage-20261102T025755-jay-flowers]
  When a member comment corrects the proposed implementation, update the issue body or acceptance criteria before implementation so a cold-start implementer does not follow the superseded design. [issue-triage-20261102T025755-jay-flowers]
- Before drafting impact, design, or tasks for changes to existing tools, grep for their names and follow matches to the implementation and registration. [spec-authoring-20261115T014032-jay-flowers]
  The harden-spec-review-gate artifacts guessed Go and omitted the plugins directory from research paths, but `consolidate_dispatch` and `dispatch_review_runs` live in `.opencode/plugins/review-dispatch/index.ts`, while `checkpoint` and `get_progress` live in `.opencode/plugins/uf-workflow/index.ts`; the Go matches were scaffold prose-pinning tests. [spec-authoring-20261115T014032-jay-flowers]
- Fact-check documentation issues without I/O against the live OpenCode session’s tool list when `uf init` has deployed the plugins: #710's 8 uf-finale tools and 10 uf-workflow git tools were all visible there, confirming they had shipped. [issue-triage-20261102T023701-jay-flowers]
  Read scope-update comments and the corresponding specs as part of the issue’s live scope: fix-tui-git-output-leak added envelope-only output and the `uf_finale_stage` return of `{fileCount, files}` to #710 by comment, and the original finale-token-reduction spec marked the superseded design points. [issue-triage-20261102T023701-jay-flowers]
  Keep per-change documentation gates distinct even when they update the same `/uf.finale` surface, as with #739's unleash-summary tooling and #810's `uf_finale_base_state`. [issue-triage-20261102T023701-jay-flowers]

### Dependency Pins

- `.opencode/package.json` pins @opencode-ai/plugin 1.19.0, zod 4.6.6 (with a zod
  override at 4.6.6 forcing nested copies); vitest 5.0.3 stays in this repo's
  devDependencies only — the scaffolded mirror ships none (lockless install, D2a).
- Four plugins are registered in `opencode.json` (invoke-agent, review-dispatch, uf-workflow,
  uf-finale); registration is by directory, so `index.ts` must remain the barrel entry point.
- Ship each new tool’s `server()` registration, smoke-test name-list update, and explicit presence assertion in `registration-surface.test.ts` in the same change, following the locks for `consolidate_dispatch` and the SYNTH seam parameters. [test-infrastructure-20261206T231413-jay-flowers]
  Dynamic enumeration sees only registered tools, and exact equality still passes if both the registry and the expected list omit the same names. [test-infrastructure-20261206T231413-jay-flowers]
  In unbound-force PR #1402, three review-thread factories, including `createResolveAcceptedReviewThreadsTool`, were unregistered even though both commands called the missing tools by name; the suite and the 94% coverage floor stayed green. [test-infrastructure-20261206T231413-jay-flowers]
  An unregistered factory also vanishes from `tool-inventory --seams`, so a seam report of `[]` when tool code changed is a signal to check for a registration gap. [determinism-20261207T004845-jay-flowers]

### OpenCode v2 Migration

- An unpinned `uf setup` can deliver v2 to hero repos before their v1 plugins are ready, and the two runtimes cannot be installed side by side because both claim `opencode`. [opencode-v2-migration-20261102T023542-jay-flowers]
  To avoid a forced cutover, export `{ ...Plugin.define({id, setup}), server() }` from one package: v2 uses `define` and `setup`, while v1 reads `server()` starting at 1.18.29. [opencode-v2-migration-20261102T023542-jay-flowers]
  Both `.opencode/package.json` and `internal/scaffold/assets/opencode/package.json` pin `@opencode-ai/plugin` at 1.19.0, already above the v1 compatibility floor. [opencode-v2-migration-20261102T023542-jay-flowers]
- Keep zod as the single source of truth for tool arguments and emit v2 JSON Schema with `z.toJSONSchema()`. [opencode-v2-migration-20261102T023542-jay-flowers]
  Capture `ctx.location.directory` during setup because v2 no longer supplies `directory` in the tool context. [opencode-v2-migration-20261102T023542-jay-flowers]
  Re-resolve the exact v2.0.x pin when work starts rather than relying on the tracking issue, and document rollback as a plain revert to v1-only behavior: `server()` remains functional and no state is stranded. [opencode-v2-migration-20261102T023542-jay-flowers]
- Under `make plugin-test`, exercise v1 `server()` with fake clients and v2 with a fake `ctx` and a domain-shaped client (`session.prompt/wait/context`), keeping the 94% statements coverage floor enforceable without a real runtime installed. [opencode-v2-migration-20261102T023545-jay-flowers]
  Use one real-binary smoke pass per major as one-time manual validation; continuous dual-compatibility verification is tracked separately by the CI v2-leg issue #800. [opencode-v2-migration-20261102T023545-jay-flowers]
- For dual-emission scaffolds (#801), inject or stub the `runtimeVersion` probe in `internal/scaffold/plugin_activation.go` so drift tests can assert both shapes deterministically in CI rather than relying on whichever runtime happens to be installed. [opencode-v2-migration-20261102T003408-jay-flowers]
  If the tracker does not name that seam, require it in the implementation spec rather than treating its omission as grounds to invalidate the issue. [opencode-v2-migration-20261102T003408-jay-flowers]
- Read maintainer decisions alongside the tracker: for #714, a maintainer redirected Decision 4 to Speckit spec #799 and corrected the stale 1.4.10 pin to 1.19.0. [opencode-v2-migration-20261102T023545-jay-flowers]
  The spec owns the Constitution-IV coverage strategy; the tracker remains the technical test-workstream reference and need not duplicate the measurable coverage criteria. [opencode-v2-migration-20261102T023545-jay-flowers]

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

### Router-Pattern Lifecycle Boundaries

- Triage of #757 corroborated that the `@opencode-ai/plugin` SDK client at 1.4.10 exposes no tool-invocation method, so Replicator MCP operations such as forge worktree creation, merge, cleanup, and comms reservations must be invoked by the LLM rather than by plugin code. [uf-workflow-20261102T013217-jay-flowers]
- Plugin code can spawn directory-scoped child sessions through `executeAgentSession` with `query.directory`, as used by `uf_delegate_command` and `dispatch_review_runs`. [uf-workflow-20261102T013217-jay-flowers]
  Bracket plugin-native execution with LLM-driven MCP calls, and keep intent-level tools at per-task or per-batch granularity: whole-phase tools exceed the 1,800,000 ms agent-run ceiling. [uf-workflow-20261102T013217-jay-flowers]
- Deterministic review-thread handoff now lives in `.opencode/lib/review-threads.ts` behind intent-level tools that resolve the authenticated user via `gh api user` and return the global unresolved count in one call. [deterministic-execution-20261207T034705-jay-flowers]
  The tools collapse the prose chain under DE-005, and per-tool locks in `registration-surface.test.ts` catch factories left out of the `server()` tool map. [deterministic-execution-20261207T034705-jay-flowers]
- A prose-to-tool migration that stops at pure functions in `.opencode/lib/` still violates DE-005: without a registered tool exposing those functions, command prose keeps reimplementing the fetch, filter, and match logic, and the two implementations can drift independently. [determinism-20261207T004845-jay-flowers]
  In PR 1402, `uf.address-feedback` §4.6b item 1 still derived backstop matches in prose while `findBackstopCandidates` had no call sites; the library fabricated `BackstopCandidate.approvalUrl` from `commitId`, while the prose carried the review’s `html_url`. [determinism-20261207T004845-jay-flowers]
  When a change adds both a library function and command prose implementing the same procedure, grep for call sites of the exported function; zero call sites means the extraction is incomplete. [determinism-20261207T004845-jay-flowers]
  Complete the migration in one increment by registering the tool factory in the plugin’s `server()` map, rewriting the command to call the tool, and testing all three DE-007 seam layers: registration surface, golden output shape, and write-to-read round-trip. [determinism-20261207T004845-jay-flowers]
- An intermediate migration can change which rule justifies an extraction without making the issue obsolete: #668 proposed `resolve_conflict` against `uf.finale.md` lines 625–953, but finale-token-reduction shrank the file to 399 lines and replaced the raw git prose in section 7b with `git_fetch → git_merge; if conflicted → git_merge_abort`. [issue-triage-20261102T031641-jay-flowers]
  The rationale shifted from DE-001 prose extraction to DE-005 collapse of a judgment-free chain; the strategy parameter carries the DE-006 judgment product while option selection stays at the human gate. [issue-triage-20261102T031641-jay-flowers]
  Find the replacement chain in the current command, confirm the proposed tool is absent from both `.opencode/plugins/uf-workflow/` and the scaffold mirror, and make sure the intent-level tool orchestrates rather than duplicates the existing git tools. [issue-triage-20261102T031641-jay-flowers]
  Refresh pre-migration token-savings estimates at plan time under DE-004 rather than rejecting the issue for stale estimates or line references. [issue-triage-20261102T031641-jay-flowers]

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
- Plan a command-prose extraction across at least five surfaces in one increment: the canonical command, its byte-identical scaffold mirror, the plugin that registers the tool, the plugin mirror, and the DE-007 seam tests. [scaffold-drift-20261108T180417-jay-flowers]
  For review-dispatch precedents such as `fetch_pr_review_context` and `fetch_pr_checks`, seam coverage includes the plugin-integration and scratch-smoke registered-tool lists, `golden-output-shape.test.ts`, and gh-spawn-mock round-trips. [scaffold-drift-20261108T180417-jay-flowers]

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
