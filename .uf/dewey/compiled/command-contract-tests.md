---
tier: draft
compiled_at: 2026-12-02T19:41:48Z
compiled_by: dewey-distill-auto
sources:
  - command-contract-tests-20261014T173706-jay-flowers
  - command-contract-tests-20261017T033626-jay-flowers
  - command-contract-tests-20261017T123531-jay-flowers
  - command-contract-tests-20261017T145241-jay-flowers
  - command-contract-tests-20261017T181141-jay-flowers
  - command-contract-tests-20261020T114852-jay-flowers
  - command-contract-tests-20261020T165715-jay-flowers
  - acceptance-criteria-review-20260929T223348-jay-flowers
  - assertion-depth-20261025T183508-jay-flowers
  - command-contract-tests-20261029T060642-jay-flowers
  - command-contract-tests-20261029T115043-jay-flowers
  - command-contract-tests-20261029T154752-jay-flowers
  - command-contract-tests-20261029T154757-jay-flowers
  - command-contracts-20261102T045335-jay-flowers
  - command-design-20261029T154744-jay-flowers
  - composability-20261102T052134-jay-flowers
  - convention-packs-20261031T213220-jay-flowers
  - feedback-triage-20261029T132012-jay-flowers
  - gate-automation-20261102T041754-jay-flowers
  - gh-cli-20261101T213514-jay-flowers
  - gh-cli-contracts-20261101T213525-jay-flowers
  - golden-tests-20261031T003547-jay-flowers
  - golden-tests-20261031T003550-jay-flowers
  - issue-triage-20261102T031733-jay-flowers
  - issue-triage-20261102T041008-jay-flowers
  - issue-triage-20261102T043515-jay-flowers
  - pre-flight-scope-filter-20260817T195634-jay-flowers
  - review-dispatch-20261031T003537-jay-flowers
  - scaffold-pin-tests-20261025T124632-jay-flowers
  - scaffold-pin-tests-20261025T131744-jay-flowers
  - scaffold-pin-tests-20261025T131746-jay-flowers
  - scaffold-pin-tests-20261025T133549-jay-flowers
  - scaffold-pin-tests-20261025T133552-jay-flowers
  - scaffold-pin-tests-20261025T145327-jay-flowers
  - scaffold-pin-tests-20261025T145334-jay-flowers
  - scaffold-pin-tests-20261025T145340-jay-flowers
  - scaffold-pin-tests-20261025T171526-jay-flowers
  - scaffold-pins-20261025T131742-jay-flowers
  - schema-contracts-20261102T051816-jay-flowers
  - schema-contracts-20261102T051817-jay-flowers
  - spec-decomposition-20261017T124833-jay-flowers
  - spec-traceability-20261104T145213-jay-flowers
  - test-architecture-20261028T202245-jay-flowers
  - test-coverage-20261025T183506-jay-flowers
  - test-fixtures-20261031T145549-jay-flowers
  - test-maintainability-20261031T003533-jay-flowers
  - test-quality-20261024T160650-jay-flowers
topic: command-contract-tests
synthesis_model: gpt-6.2-sol
---

# Command Contract Tests

Go command-contract tests are the only guard for command-to-tool routing: TS-side tool tests
cover the tool contract but cannot see command prose.

## Current State (October 2026)

### What is pinned today

- `internal/scaffold/command_contract_test.go` pins command content for four command files via
  `assertCommandCopies`: `uf.review-council.md`, `uf.triage-issue.md`, `uf.address-feedback.md`,
  `speckit.testreview.md`. It loads embedded assets, so one assertion covers both canonical and
  mirror copies.
- `internal/scaffold/scaffold_test.go` (`TestUnleashCommand_*` subtests) pins `uf.unleash.md`
  tool routing. All 8 `write_unleash_summary` params are pinned (step-10 subtest): `change_name`,
  `tier`, `feature_dir`, `review_verdicts`, `learnings_stored`, `whatWasBuilt`, `howToVerify`,
  `testResults`.
- `resolve_base_ref` and `dispatch_review_runs` have Go pins (scaffold_test.go:613-657);
  `clear_progress` still does not.

`TestEmbeddedAssets_MatchSource` and `TestAssetPaths_MatchExpected` check parity, not content: a matching edit that removes a required instruction from both copies can leave parity, registration, and count tests green. [test-architecture-20261028T202245-jay-flowers]

Drift parity plus manual validation has precedent for address-feedback compression guards, but structural pins are the stronger precedent for load-bearing instructions, including protection-block delimiters, resume guards, validation regexes, and force-with-lease and never-push-base rules. [test-architecture-20261028T202245-jay-flowers]

### Derivation rules

- Pin derivation is mechanical and complete or it is wrong.
- Parameter lists come from the tool's zod input schema, never the routing-critical subset.
  Every unpinned required parameter on a warn-and-continue path is a silent-regression window:
  a prose regression surfaces only at runtime INVALID_INPUT, where the fallback silently
  degrades the consumer (`/uf.finale` drops to no-artifact mode).
- Call sites come from the spec's enumerated union of MUST call sites at authoring time, not
  the span a review fix touched; feedback-driven pin extension systematically under-covers
  requirements that drew no feedback in the same diff.
- Prefer per-span negative assertions ("via the Task tool" absent between two anchors — the
  `between()` + `strings.Contains` pattern over `assetContent`) over command-wide greps, which
  dilute the check and false-positive on legitimately unchanged prose.

- Decompose an enumerated MUST into one task and one routing pin per site, then verify every site in the deployed artifact against both the mandated tool and the forbidden alternative rather than trusting task checkmarks. [spec-decomposition-20261017T124833-jay-flowers]
- Map each requirement's scenarios to concrete assertions or recorded, justified exemptions; a list of suites and test mechanisms is not a scenario inventory. [review-dispatch-20261031T003537-jay-flowers]
- Pin exact required user-visible guidance as well as error codes and  in PR 949, checking the code and quoted path did not protect the instruction to copy the path exactly rather than retype it. [spec-traceability-20261104T145213-jay-flowers]
- For replacements, pair a positive pin for every new MUST with an absence pin for each removed instruction, including sibling requirements outside the spec's enumerated test mandate; use distinctive old wording such as “exactly once WITHOUT provenance” to avoid matching surviving prose. [command-contracts-20261102T045335-jay-flowers]
- Compare candidate feedback fixes against existing pins to expose any change in tested behavior or review scope, but do not equate preserving those pins with testing the fix: re-derive the inventory from the post-fix design and command text and add bounded pins for new marker fields, checkpoint shapes, recovery branches, and early exits in the same change. [feedback-triage-20261029T132012-jay-flowers, command-contract-tests-20261029T154757-jay-flowers]

### Mechanical enumeration verification

- Never trust bucket naming or a spec's "remaining X" claim: grep every `Call \`` occurrence
  out of the command markdown, collect pinned tool names from the Go suites, and diff the sets.
  This settles whether a universal clause ("every invocation the command depends on MUST be
  pinned") matches the tasks that operationalize it before the spec lands with an unmet
  normative claim.

- A tool-name census is only the first pass: census each wiring site and pin a phrase unique to that site, since shared phrases let sibling sites mask deletions and changes in capitalization or hyphenation can hide sites from a literal search. [test-quality-20261024T160650-jay-flowers, scaffold-pin-tests-20261025T124632-jay-flowers]
- Verify each literal fragment with single-line grep; if wrapping hides the intended occurrence, choose a shorter site-unique phrase such as “never 3 more per resume” or give the site a unique single-line marker. [scaffold-pin-tests-20261025T145327-jay-flowers, scaffold-pin-tests-20261025T145334-jay-flowers]
- Derive count pins from the semantic inventory and verify that each site matches after normalization: `strings.Fields` collapses whitespace but retains blockquote `>` markers, so a wrapped site can escape the pin until a harmless reflow changes the count. [command-contract-tests-20261029T154752-jay-flowers]
- For multi-gate loops, audit added prose by entry, body, exit, and summary; independently guard failure classification, each exhaustion exit, green supersession at the checkpoint site, and behavior restated in Guardrails, which a span ending at that heading cannot see. [scaffold-pin-tests-20261025T171526-jay-flowers]

### Value pinning

- Phrase-presence pins cannot detect numeric bounds or classification rules embedded in prose.
  When a command rewrite introduces governance-relevant limits — retry bounds ("at most twice"),
  default-deny failure classification — pin the exact bound and classification language
  explicitly, mirroring the one-call mandate and detached-HEAD fail-closed pins. Gate-protected
  values (review retry limits per AGENTS.md) otherwise drift silently.

- Derive exact CLI invocation pins from the spec's normative strings, not the task list; `gh pr checks <PR_NUMBER> --json name,state,bucket,link` is a data contract because downstream steps derive run IDs from `link`, just as readiness fields drive path selection. [command-contract-tests-20261029T060642-jay-flowers]
- In `opsx/uf-fix-ci`, `TestCommandContracts_FixCiCommandStructure` pinned the run-ID regex and exact rerun invocation but missed both FR-002 fetch invocations slated for rewiring in issue #861. [command-contract-tests-20261029T060642-jay-flowers]
- For forbidden operations, census all syntactic forms, including raw shell and indirect equivalents: banning `git_merge` and obvious PR verbs does not ban `git merge` or `gh pr update-branch`, and an unbounded substring for `git merge` can reject legitimate `git merge-base` prose. [command-contract-tests-20261029T115043-jay-flowers]

### Baseline readings

- When multiple command files document an identical tool-output contract sentence, a single
  golden test executing one site's documented inputs pins the shared field set but leaves the
  other sites' documented input variants unexercised. State which reading the drift baseline
  uses: "N sites pinned" can mean N per-site executions or one execution per distinct contract
  sentence.
- Prefer one golden case per documented input shape, or phrase requirement and baseline as
  contract-sentence-scoped. Current baseline: 44-of-48 with 4-per-variant coverage.

Line labels in `.opencode/test/golden-output-shape.test.ts` and `.opencode/test/dispatch-review-runs.test.ts` are documentation, not assertions; a green suite verifies call shapes, not cited locations. [golden-tests-20261031T003547-jay-flowers, golden-tests-20261031T003550-jay-flowers, test-maintainability-20261031T003533-jay-flowers]

When command markdown changes, grep each referenced tool in the current files and remap every affected label and census entry to its actual call site, including unchanged regions; old labels can mix refresh epochs, so applying a uniform line offset is unreliable. [golden-tests-20261031T003547-jay-flowers, golden-tests-20261031T003550-jay-flowers, test-maintainability-20261031T003533-jay-flowers]

## Delegation and checkpoint pins

Give each prompt-only `uf_delegate_command` call a dedicated heading-bounded subtest in `internal/scaffold/scaffold_test.go`: require the tool, `prompt:`, and required `task_classification:`, and reject `command_path:` and “via the Task tool” within that call's span. [scaffold-pins-20261025T131742-jay-flowers, test-quality-20261024T160650-jay-flowers]

Check omitted parameters by their colon-suffixed labels, including `checkpoint_step:` if pinned, rather than banning bare names that valid omission instructions mention. [scaffold-pin-tests-20261025T131744-jay-flowers, scaffold-pin-tests-20261025T131746-jay-flowers]

Before adding a parameter mention or narrowing a negative, census mentions in the extracted span at base and head, and census every call in the old span; give each previously covered call its own bounded guard in the same diff and record the inventory in the narrowing comment. [scaffold-pin-tests-20261025T133549-jay-flowers, scaffold-pin-tests-20261025T133552-jay-flowers, scaffold-pin-tests-20261025T145340-jay-flowers]

In PR 815, the Step 5 quick-tier, per-task, and fix-loop prompt-only calls shared a broad negative; narrowing it to per-task and re-guarding only the fix loop left the quick-tier call exposed. [scaffold-pin-tests-20261025T145340-jay-flowers] Before narrowing, the fix loop already inherited the broad negative, but that coverage could not detect its call being dropped or its classification being stripped. [scaffold-pin-tests-20261025T131746-jay-flowers]

Pin repeated checkpoint fields separately at each writer using unique continuation text, and pin the resume/read-back and budget semantics independently of the fields themselves. [scaffold-pin-tests-20261025T145334-jay-flowers, scaffold-pin-tests-20261025T145327-jay-flowers]

When a shape changes, grep every writer of the same `command`/`step` pair, including completion markers that claim parity with iteration writers; marker presence cannot prove that every writer overwrites all fields of shallow-merged state. [command-design-20261029T154744-jay-flowers]

Verify recovery in the design, the actual reset transitions, and the terminal guidance: in PR 868, the promised fresh-budget reinvocation was unreachable while exhausted stops persisted the capped counter and `clear_progress` ran only on success. [feedback-triage-20261029T132012-jay-flowers]

## Choose the test that observes the contract

- **Prompt behavior versus script behavior.** Acceptance-criteria evaluation lives in markdown agent instructions and needs prompt-based fixtures rather than Go unit tests; the council pipeline's `test-pipeline.sh` instead checks `build-prompt.sh` and `run-review.sh` behavior with `grep -qF` against files, avoiding piped `echo` assertions under `set -o pipefail`. [acceptance-criteria-review-20260929T223348-jay-flowers]
- **Registered descriptions.** In issue #872, scenario RD-CF-002's forwarding guidance was not enforced by mirror identity, a string-type check, or command-file phrase pins; lock the actual registered description with a content assertion such as `expect(toolDef.description).toContain(...)`. [review-dispatch-20261031T003537-jay-flowers]
- **External CLI schemas.** Verify field names against the exact subcommand at authoring time, derive mocks from its documented or captured real response, and run a real exact-field smoke test where feasible. [gh-cli-20261101T213514-jay-flowers, gh-cli-contracts-20261101T213525-jay-flowers]
- **External CLI failure example.** In gh 2.91.0, `gh pr checks --json` exposes `name`, `state`, `bucket`, and `link`; the fabricated `conclusion` and `detailsUrl` fixtures for `uf_finale_ci_poll` hid a deterministic unknown-field failure that sent `/uf.finale` to manual polling despite green tests. [gh-cli-20261101T213514-jay-flowers, gh-cli-contracts-20261101T213525-jay-flowers] Correct the spec, command prose, and tool together when the external contract proves wrong, using the schema-aligned `fetch_pr_checks` implementation as a reference. [gh-cli-20261101T213514-jay-flowers]
- **Consumer observability.** For gate wiring, verify the harness can distinguish exit codes 0 pass, 1 check failure, and 2 internal error, and can parse the command's JSON; command-local tests, configuration, and hook documentation alone do not meet the integration acceptance bar. [gate-automation-20261102T041754-jay-flowers]
- **Recorded invocations.** A “not invoked” guard should match stable command identity, such as `strings.HasPrefix(call, "specify init")`, not today's full argument string; leave exact flags to positive assertions so adding `--force` cannot make the negative silently pass. [assertion-depth-20261025T183508-jay-flowers]
- **Adjacent branches.** When a no-op becomes visible, test the branch state together with each upstream no-result gate: for the SpecKit sentinel, a present sentinel plus a missing binary distinguishes the required `LookPath` ordering from wrongly reporting “already configured.” [test-coverage-20261025T183506-jay-flowers]
- **Runtime versus usage failures.** For Cobra `RunE` errors, verify that runtime failure suppresses `Usage:` while help and invalid flags preserve usage output; capture output through the command's injected writers so the test distinguishes a runtime-only suppression from blanket root `SilenceUsage`. [issue-triage-20261102T043515-jay-flowers]
- **Fixture preconditions.** When appending YAML to a deployed file in `TestRun_ReviewerCapabilitiesPreservedOnRerun`, assert the trailing newline before appending or stop claiming the fixture is well-formed; byte preservation alone does not establish YAML validity. [test-fixtures-20261031T145549-jay-flowers]
- **Producer conformance.** Round-trip real writer output through the versioned schema and keep requiredness in one source of truth: in issue #557, curated fixtures all included `context`, but `WriteArtifact` passed nil and the writer's `omitempty` omitted the required provenance key. [schema-contracts-20261102T051816-jay-flowers, schema-contracts-20261102T051817-jay-flowers] Reconcile the spec, schema documentation, schema, and writer by emitting the required field rather than weakening the spec-mandated contract. [schema-contracts-20261102T051816-jay-flowers]

## Related authoring and triage checks

- **Extracting prose into tools.** Reconcile a proposed tool signature with existing gather-tool outputs and the current command span: issue #667 sketched template detection for `generate_pr_body` despite `uf_finale_pr_context` already supplying `templateSections`, and omitted Known Issues and How-to-Test/Demo inputs consumed by the prose. [issue-triage-20261102T031733-jay-flowers] Recheck stale issue line ranges in the working tree and identify the target prose with text anchors. [issue-triage-20261102T031733-jay-flowers]
- **Scope tables.** Compare entries against tools actually detected, check analogous dependency-file coverage across ecosystems, and justify different scope breadth among tools in the same ecosystem; standalone entries for CI-discovered commands, missing Python dependency files, and inconsistent Go tool scopes were independently found in review. [pre-flight-scope-filter-20260817T195634-jay-flowers]
- **Convention changes.** Check both `AGENTS.md` and the applicable pack before accepting a guidance-gap claim; `go.md` encourages table-driven tests, but the reported gap was guidance to extend existing tables rather than duplicate logic, and Go-specific additions can live in `go-custom.md` instead of always-loaded guidance. [issue-triage-20261102T041008-jay-flowers]
- **New convention packs.** Plan the pack file and both registry paths together: add the filename to `knownNonEmbeddedFiles` in `internal/scaffold/scaffold_test.go`, and for governance-style packs follow the `review-voice.md` skip precedent in `TestValidateConventionPack_AllPacksValid` in `internal/schemas/packvalidator_test.go`. [convention-packs-20261031T213220-jay-flowers]
- **Installability.** Separate runtime independence and graceful fallback from intentional shared-contract coupling: `alwaysDeployedPacks` co-deploys core conventions used by writers and reviewers, so confirm current install granularity from the `uf init` flags rather than inferring it from runtime fallback behavior or a proposed flag. [composability-20261102T052134-jay-flowers]

## History

- **2026-10-14**: Phrase-presence pins miss numeric bounds and classification rules in prose;
  pin exact governance-relevant values.
- **2026-10-17 (PR 745 r2)**: Step-10 `write_unleash_summary` pin checked 5 of 8 params; the
  demo-body params (`whatWasBuilt`/`howToVerify`/`testResults`), required by
  `WriteUnleashSummaryInputSchema` and read back by `/uf.finale` from the persisted artifact,
  were unpinned across the entire Go prose-contract suite. Later fixed: all 8 pinned.
- **2026-10-17 (PR 745 r4)**: Per-call-site pins added in response to feedback inherit the
  feedback's blind spots — the spec enumerated four migration surfaces (Steps 2/3 plan/tasks,
  per-task implement, Step 6 code-fix) but only the feedback-named fix-loop site was pinned;
  the Step 8 call site was missed across three rounds.
- **2026-10-17 (opsx/unleash-deterministic-tools)**: 4 delegation sites + 2 formatter
  invocations were pinned from earlier feedback while 7 of 8 `format_unleash_exit` variants and
  6 other enumerated tools (`uf_unleash_branch_gate`, `uf_unleash_detect_resume`,
  `scan_clarifications`, `resolve_clarification`, `parse_tasks`, `mark_task_complete`,
  `scan_conflict_markers`) remained unpinned until review caught the gap.
- **2026-10-17 (re-review protocol)**: A learning in observational tense with no fix in the
  diff and no tracking-issue reference marks an accepted-as-documented residual — a finding for
  the next round, not a re-raise of a dispositioned item.
- **2026-10-20 (issue #765)**: Bucket-based enumeration silently omitted `dispatch_review_runs`
  (Steps 5/9), the Step 6 forge worktree family, `resolve_base_ref`, and `clear_progress` from
  `uf.unleash.md`; `resolve_base_ref` and `dispatch_review_runs` have since gained pins
  (scaffold_test.go:613-657), `clear_progress` remains unpinned. Same issue: the 47/47/0
  baseline counted four `dispatch_review_runs` sites (identical seven-field sentence across
  `uf.triage-issue.md`, `uf.review-council.md`, `uf.review-pr.md`, `uf.address-feedback.md`) as
  pinned by the single #735 triage-input golden test while the spec requirement read per-site;
  re-scoped to 44-of-48 + 4-per-variant.
