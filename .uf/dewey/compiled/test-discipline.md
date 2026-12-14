---
tier: draft
compiled_at: 2026-12-14T10:09:24Z
compiled_by: dewey-distill-auto
sources:
  - testing-20261006T004550-jay-flowers
  - testing-patterns-20261008T223713-jay-flowers
  - test-coverage-strategy-20261009T171038-jay-flowers
  - test-quality-removal-changes-20261011T022009-jay-flowers
  - test-quality-removal-changes-20261011T023755-jay-flowers
  - security-review-removal-changes-20261011T193236-jay-flowers
  - gaze-artifact-hygiene-20261011T193237-jay-flowers
  - gaze-baseline-hygiene-20261011T193238-jay-flowers
  - test-coverage-bundled-fixes-20261011T193240-jay-flowers
  - test-quality-revert-patterns-20261012T140011-jay-flowers
  - test-quality-defense-in-depth-20261012T145522-jay-flowers
  - test-quality-defense-in-depth-20261012T151432-jay-flowers
  - test-coverage-20261014T151547-jay-flowers
  - test-coverage-20261014T165450-jay-flowers
  - regression-testing-20261014T171110-jay-flowers
  - regression-testing-20261014T182418-jay-flowers
  - contract-testing-20261016T222930-jay-flowers
  - test-coverage-20261019T153517-jay-flowers
  - test-coverage-20261019T171729-jay-flowers
  - test-coverage-20261019T171731-jay-flowers
  - test-quality-20261020T161834-jay-flowers
  - test-infrastructure-20261020T165710-jay-flowers
  - test-quality-20261020T172448-jay-flowers
  - test-infrastructure-20261020T182844-jay-flowers
  - test-infrastructure-20261020T193536-jay-flowers
  - test-infrastructure-20261020T194153-jay-flowers
  - test-infrastructure-20261020T194155-jay-flowers
  - test-quality-20261020T195910-jay-flowers
  - test-quality-20261022T130004-jay-flowers
  - test-coverage-20261022T225002-jay-flowers
  - test-quality-20261022T225012-jay-flowers
  - test-quality-20261022T225019-jay-flowers
  - review-dispatch-20261101T192323-jay-flowers
  - test-architecture-20261028T214435-jay-flowers
  - test-architecture-20261101T011208-jay-flowers
  - test-fixtures-20261031T195245-jay-flowers
  - test-infrastructure-20261102T212355-jay-flowers
  - test-quality-20261027T182852-jay-flowers
  - test-quality-20261027T190751-jay-flowers
  - test-quality-20261029T131605-jay-flowers
  - test-quality-20261029T132814-jay-flowers
  - test-quality-20261031T231021-jay-flowers
  - test-quality-20261101T134639-jay-flowers
  - test-quality-20261102T055934-jay-flowers
  - test-quality-20261102T133018-jay-flowers
  - address-feedback-20261207T223811-jay-flowers
  - coverage-strategy-20261206T231415-jay-flowers
  - determinism-20261115T210919-jay-flowers
  - documentation-pipeline-20261107T190531-jay-flowers
  - instruction-quality-20261108T194951-jay-flowers
  - instruction-quality-20261114T234921-jay-flowers
  - instruction-quality-20261207T132756-jay-flowers
  - review-dispatch-20261104T143125-jay-flowers
  - test-architecture-20261107T184105-jay-flowers
  - test-architecture-20261108T185719-jay-flowers
  - test-coverage-20261105T162930-jay-flowers
  - test-coverage-20261105T162936-jay-flowers
  - test-isolation-20261107T175329-jay-flowers
  - test-quality-20261025T124634-jay-flowers
  - test-quality-20261025T124637-jay-flowers
  - test-quality-20261025T185044-jay-flowers
  - test-quality-20261027T211149-jay-flowers
  - test-quality-20261101T210124-jay-flowers
  - test-quality-20261105T162928-jay-flowers
  - test-quality-20261105T162938-jay-flowers
  - test-quality-20261106T194051-jay-flowers
  - test-quality-20261107T160213-jay-flowers
  - test-quality-20261107T171704-jay-flowers
  - test-quality-20261107T172402-jay-flowers
  - test-quality-20261107T173756-jay-flowers
  - test-quality-20261107T180029-jay-flowers
  - test-quality-20261107T191450-jay-flowers
  - test-quality-20261110T231548-jay-flowers
  - test-quality-20261116T012917-jay-flowers
  - test-quality-20261125T040028-jay-flowers
  - test-quality-20261207T014721-jay-flowers
  - test-quality-20261207T014723-jay-flowers
  - testability-20261207T002446-jay-flowers
  - testing-20261207T012900-jay-flowers
  - zero-waste-20261104T224936-jay-flowers
topic: test-discipline
synthesis_model: gpt-6.2-sol
---

# Test Discipline

## Current State (October 2026)

### Go Test Conventions

Standard library `testing` only (no testify): `t.Errorf`/`t.Fatalf` directly, 
`TestXxx_Description` names, `t.TempDir()` isolation, CI-enforced `-race -count=1`. Go tests 
may walk the real repo tree (`findProjectRoot`, `internal/scaffold/scaffold_test.go`) to pin 
real-repo invariants the plugin fixture suite cannot reach.

For doctor checks, assert result presence with a comma-ok map lookup before checking severity: `Pass` is the Go zero value, so a missing result can look like a passing one. [test-quality-20261027T190751-jay-flowers] Also iterate over every result to enforce group-wide invariants, so newly added sub-checks inherit the assertion. [test-quality-20261027T190751-jay-flowers] To verify JSON visibility, serialize with `FormatJSON`, unmarshal into the report type, locate the result by group name and then result name, and compare severity by its lowercase wire string (`Severity.String()`), not just its in-memory Go value. [test-quality-20261027T190751-jay-flowers]

When rewriting or renaming a diagnostic, enumerate every distinct return path at head by severity and message, including remediation hints and the parse-failure path for each file, then compare that list with both the design outcomes and the named test cases in `tasks.md` before marking the task complete. [test-quality-20261105T162928-jay-flowers, test-coverage-20261105T162930-jay-flowers, test-coverage-20261105T162936-jay-flowers, test-quality-20261105T162938-jay-flowers] PR 957's `checkManifestInstallConsistency` matrix tested the unparseable installed manifest but missed the carried-over malformed source manifest warning, even though design D4 named it. [test-coverage-20261105T162930-jay-flowers, test-coverage-20261105T162936-jay-flowers, test-quality-20261105T162938-jay-flowers]

### TypeScript Plugin Suite and Coverage Floors

`.opencode/test/*.test.ts` runs vitest 5.0.3 + `@vitest/coverage-v8` 5.0.3 (v8 provider, Node 
environment). Node engines floor `^22.22.2 || ^24.15.0 || >=26.0.0` (transitive `ini@7.0.0`); 
CI node 22 resolves v22.23.3. Floors in `.opencode/vitest.config.ts`: statements 94 percent 
(governance-controlled, changed only via a spec-workflow governance change), branches 85 
percent. Every plugin test runs against a `mkdtemp` scratch fixture, never the real repo root: 
they verify mechanisms, not real-repo artifact inclusion -- adding a repo pack cannot break a 
plugin golden. Real-tree scenarios need a real-tree Go test or compositional verification 
(fixture mechanism test plus drift-test presence walk). Unpinned doc invariants: AGENTS.md pack 
listing vs `.opencode/uf/packs` set equality; `.opencode/skills/*/SKILL.md` frontmatter (doctor 
runtime only). Verification rationales must match actual command scope: `make lint` is Go-only 
(markdownlint via MegaLinter in CI); `make plugin-test` never verifies real-repo artifacts (PR 
#723).

An aggregate floor does not tell you whether a particular branch or a never-imported module is covered. [review-dispatch-20261104T143125-jay-flowers, testing-20261207T012900-jay-flowers] Verify claims that both implementations are tested by checking what the tests actually import; for plugin privilege-boundary helpers, exercise allowlists, human and ownership guards, pagination bounds and fail-closed behavior, text fallback, and 404/422 no-op handling with an injected fake `gh` executor rather than network calls. [testing-20261207T012900-jay-flowers, test-quality-20261207T014723-jay-flowers]

### Coverage Gating

Scope-based Go gate: `make coverage-gate` (`cmd/coverage-gate`, `coverage-gate.json`) applies 
per-package thresholds to changed packages; `make check` depends on it plus `plugin-test`. 
Removals delete scope entries but never change threshold values. Percentages recorded in change 
artifacts (design risk notes) enforce nothing -- convert deferrals into tracked follow-up 
issues cited in the risk note. Quality-gate and CI-only changes are documentation-gate exempt 
but must show the four-artifact provenance pattern: gate-config provenance comment, 
CHANGELOG.md entry, AGENTS.md convention bullet (value plus governance control), and an 
explicit documentation-issue exemption claim in proposal/tasks.

At OpenSpec plan approval, require a Coverage Strategy in the proposal or design that names the unit, integration, and end-to-end targets, and check that the tasks carry it through before implementation starts; it is a Constitution IV Testability requirement, not a section to add retrospectively. [testability-20261207T002446-jay-flowers]

Before adding a Go package to `coverage-gate.json`, search the module for real importers of its package path, and put coverage for behavior reached through TypeScript plugin tools in the plugin suite. [test-quality-20261207T014721-jay-flowers, test-quality-20261207T014723-jay-flowers] In PR #1402, the green gate covered `internal/reviewthreads`, which had no importers, while the plugin executed the untested `.opencode/lib/review-threads.ts`; the Go suite did not catch the runtime violation of RTH-FR-004 on empty author type. [coverage-strategy-20261206T231415-jay-flowers, test-quality-20261207T014723-jay-flowers]

### Regression-Test Discipline

A regression test must reproduce the original failure; a test passing under old and new code is 
not a regression test (TC-006: bug fixes MUST include a test that fails without the fix). 
Deletion-fixes use negative assertions: spy the whole API family that can produce the forbidden 
side effect (six console methods plus stdout/stderr writes), assert zero calls, `mockRestore` 
in `finally`, `vi.resetAllMocks` in `beforeEach`. Defense-in-depth layers are tested 
independently (export or bypass the outer sanitization). Source-scan guards counting regex 
literals are representation-dependent -- pair each with a behavioral test pinning the 
historical bug mode. Audit advertised properties for vacuity (name the input mutation that 
would fail them); identity pass-through "parity" comparisons (PR #783) pass forever -- use 
execution checks instead. When every test injects a fake runner, pin the default runner's 
subprocess contract (argv, cwd, encoding, stdio, trim) or record the gap.

For every injected dependency, identify the test that covers the production adapter itself, especially when a review fix lands on the production side of the seam; if there is no such test, export the adapter for direct testing or extract its classification logic into a pure helper and table-test it. [test-infrastructure-20261102T212355-jay-flowers] The `runProcessNoShell` tests missed the distinction between timeout, output-limit failure, and ordinary exit: the output-limit branch checked `ENOBUFS`, but Node 24 and Bun 1.4 report `ERR_CHILD_PROCESS_STDIO_MAXBUFFER`. [test-infrastructure-20261102T212355-jay-flowers]

Deliberately omit injection in at least one test of a production default, and exercise its accepting and rejecting paths with resources the test creates; the real-file and real-directory case in `.opencode/test/unleash-delegate.test.ts` does this for `isDirectory`. [test-quality-20261107T191450-jay-flowers] In neighboring tests meant to catch removal of a guard, control every dependency that can mask that removal: injecting `fileExists` but letting `isDirectory` stat the host can make the bare `..` test pass for the wrong reason, and moving the working directory under a scratch root does not help if the resolved parent is itself a directory. [test-isolation-20261107T175329-jay-flowers, test-quality-20261107T191450-jay-flowers] Make the resolved target deterministically a non-directory so removing the guard flips the assertion. [test-isolation-20261107T175329-jay-flowers]

Test a requirement at the layer that can observe it: for every MUST that says a subsystem must not run, enumerate a wiring-level test that spies on its invocation seam or checks an audit field that distinguishes “not run” from “result ignored.” [test-architecture-20261101T011208-jay-flowers] Passing a precomputed `ClassifierOutcome` to `resolveSelection` can show that explicit parameters ignore the outcome, but cannot establish that the caller skipped the classifier cascade. [test-architecture-20261101T011208-jay-flowers] Before closing an enumerated integration-test task, check the named suite for each scenario’s distinctive input and verify it reaches the actual call site; unit and planner tests do not substitute for the composed path, as with `per_run_timeout_tiers` missing from `dispatch-review-runs.test.ts`. [test-quality-20261029T132814-jay-flowers] For each whitelisted override field, make at least one assertion where its value is consumed, and audit fixtures for configurable fields they never carry; PR #894 tested `profiles.*.variant` at the schema, whitelist, and merge layers, but asserted only an explicit input variant at child-session spawn. [test-quality-20261101T134639-jay-flowers] Every new CLI mode also needs a happy-path invocation through the command surface that checks the mode’s defining effect: for `uf init --overrides`, assert the exact entry set so dropping `OverridesOnly: p.overridesOnly` fails even if conflict, help, and scaffold tests still pass. [test-quality-20261102T133018-jay-flowers]

When one caller guard controls several call sites, add a fixture and assertion for each gated call so that moving just one call outside the guard fails, not only removing the whole guard. [test-quality-20261107T172402-jay-flowers] In PR #948, `TestRun_MigratesLegacySkillDirExceptStealth` pinned skill migration under stealth, but direct unit tests for command migration did not pin the command call under the same `Run()` guard. [test-quality-20261107T172402-jay-flowers]

Treat design matrices as a starting point: for each new validator or comparator, add a boundary row for each component level and each documented rejection, including behavior added during implementation. [test-quality-20261027T182852-jay-flowers] The `checkReplicatorVersion` matrix covered minor and patch transitions but never changed the major version, and it missed the parser’s documented rejection of non-digit input such as `+7`. [test-quality-20261027T182852-jay-flowers] For a load-or-degrade catch branch, start with a non-default configuration, corrupt the source to make the load throw, then assert exact fallback values and the warning rather than checking types; the review-dispatch case sets the matrix to 1200s, corrupts `.uf/review-matrix.yaml`, and asserts `base_ms === 600_000` plus the degradation warning. [test-quality-20261029T131605-jay-flowers]

For every deliberate divergence from a sibling implementation, add a row with the input that distinguishes them: design D4 says `parseVersionTriple` accepts `v0.07.0` as `0.7.0` while `parseSemverComponent` rejects leading-zero components, but prose alone would not catch a refactor that erased the difference. [test-quality-20261027T211149-jay-flowers] Derive bounded-reader tests from the full requirement body, not just the scenario list: RD-FR-057 requires rejection above 64 MiB even though its fail-closed scenario omitted the size case, so PR #949 covered every listed condition without exercising that branch. [review-dispatch-20261104T143125-jay-flowers] When the bound is checked on `lstat` size before `readFile`, use `fs.truncate` to make a sparse artifact one byte over the bound and assert the fail-closed error shape. [review-dispatch-20261104T143125-jay-flowers] Give negative or preservation MUSTs their own behavioral assertions even if no scenario repeats them: for SC-FR-010, seed `.uf/model-matrix.override.yaml`, then check that the bytes are unchanged and the path is absent from every disposition list after each subsequent run, rather than relying on a manifest or count that can be updated in lockstep. [test-quality-20261101T210124-jay-flowers]

When a PR’s own learning cites that PR as the example for a stronger test, compare the recommendation with the test diff before approval: implement it while the change is open or record an explicit rationale for the weaker path. [test-architecture-20261028T214435-jay-flowers] For `uf.rebase-pr`, asset registration and parity/count checks could not detect the same loss of the never-force and never-push-base guardrails from both mirror copies, and `design.md` did not record a decision to accept parity-only coverage. [test-architecture-20261028T214435-jay-flowers]

Before accepting a reviewer or triage claim that coverage is absent, enumerate the actual suite test names and say which tests were ruled out and why. [address-feedback-20261207T223811-jay-flowers] In PR #1402 round 3, both sources claimed there was no stateful end-to-end test for `resolve_accepted_review_threads`, but `.opencode/test/review-threads.test.ts` already had a `statefulGh` handler test named “round-trips a write→read seam: the resolve mutation updates the state the count query reads,” in which the caller's thread resolves and the other reviewer's stays open. [address-feedback-20261207T223811-jay-flowers]

### Removal-Change Testing

Checklist for removals deleting packages and their test suites: (1) remaining test files 
updated (imports, test data); (2) `coverage-gate.json` scope entries removed, thresholds 
unchanged; (3) schema registry count assertions updated; (4) behavioral changes to surviving 
code covered; (5) review-verdict consumer matrices drop deleted consumers. Bundled behavioral 
fixes need their own coverage regardless of size (the October 2026 Muti-Mind/Mx F removal left 
a broadened `/tmp` path allowlist untested -- a regression could silently re-narrow it). Full 
reverts: replacement paths covered (`tier_model_unavailable`), no orphaned fixtures or helpers, 
no unreachable validation branches (`validateRunModel` three-to-two). Security review of 
removals focuses on new code beside the deletion; deleted code has zero attack surface.

When deleting an artifact, audit any retained test and fixture that claimed to verify it: PR 957 retained `TestPluginPackageInputs_RollbackPrerequisites` and `internal/scaffold/testdata/plugin-package-rollback.json` as a historical record after removing the lock files, leaving the recorded digests pinned only to matching test constants. [zero-waste-20261104T224936-jay-flowers, test-quality-20261107T173756-jay-flowers]

### Fixture Hygiene

Hand-written producer-format fixtures silently stop representing reachable state: derive 
fixtures from the producer's executed output (write-applying fake deps) or pin the producer's 
write format in the producing suite. One connecting test per contract seam: run the real 
producer write path against mocked filesystem dependencies, read the persisted bytes, feed them 
to the consumer parser, assert decision fields (`uf-finale.test.ts`, PR #707); shared constant 
modules remove constant drift, not shape drift. Fakes preserve absent-vs-default (`"field" in 
options ? options.field : "default"`, never `??`). Suite-wide never-invoked guards are windowed 
by any earlier `afterEach(mockClear)`; prefer `toHaveBeenCalledTimes(N)` naming sanctioned 
callers. Mock-executor injection (uf-workflow `resolve_base_ref`): cover upstream/origin/main 
fallbacks, all-fail, empty-string skip, cwd pass-through; vary optional parameters 
(per_run_timeout_ms, model/tier/variant) to exercise conditional passthrough via promptCalls 
tracking. New persistent end states (log entries matching a scan grammar) need fixture matrices 
derived from those states; pin the composite (input -> tool -> probe) in the gate-enforcing 
suite. Mid-file `describe()` insertion can close the parent early and orphan later tests -- 
verify brace structure. When a new suite would copy a helper already in more than two test 
files, extract it to a shared module in the same change (withBun shim hit 8 copies in PR #783) 
-- a learning naming the in-flight change as extraction point does not self-execute. Spec 
structural pins: cover every FR with an acceptance scenario (enumerate the FR-to-pin mapping); 
derive pins from MUST clauses and scenario outcomes, not greppable strings; pin operative 
sentences, not headings; add absence checks for retired wording; when a rewording drops pinned 
fragments, diff the removed invariants and add replacement pins.

In a validation-relaxation regression test, explicitly set the relaxed field to `null` or add an inline comment naming the shared fixture file and line that supplies the null. [review-dispatch-20261101T192323-jay-flowers] An implicit null can exercise the full schema-validation and persistence path, but a later non-null fixture default leaves the test green without exercising the relaxation; both variantless-acceptance cases in `finalize-error-boundaries.test.ts` relied on `sample-review-dispatch.json:49` in PR #898. [review-dispatch-20261101T192323-jay-flowers]

Give each schema-registry sample an expected verdict via its filename or metadata, and assert that verdict in addition to agreement between validators. [test-quality-20261031T231021-jay-flowers] An invalid schema sample must violate a rule enforced by the schema harness: loader-only rules such as filesystem pack existence or role-aware credential population can pass both `v1.schema.json` and Zod, leaving an agreement-only harness unable to enforce the “invalid samples fail” scenario of MM-FR-008. [test-quality-20261031T231021-jay-flowers]

For a discriminated result envelope, assert `status` before narrowing and checking payload fields, fail explicitly in the unexpected branch, or compare the full envelope when the payload is known. [test-quality-20261107T171704-jay-flowers] A compound assertion such as `expect(r.status === "ok" && r.data?.updated).toBe(false)` passes on an error envelope, and an `if` guard with no prior status assertion or failing `else` can skip every payload assertion; split even truthy compound assertions so copying them with a falsy expectation does not introduce masking. [test-quality-20261107T171704-jay-flowers]

In seed-modify-rerun tests whose scenario includes first-deploy behavior, assert that the seeded file appears in the first run’s `Created` list before testing preservation on rerun. [test-fixtures-20261031T195245-jay-flowers] Discard the first `*Result` only if per-file membership is pinned elsewhere, as in `TestRun_CreatesFiles`; a count range is not a substitute for membership. [test-fixtures-20261031T195245-jay-flowers] Equality with the same constant the producer writes verifies the write path, not the content: alongside `TestRun_OverrideStubs_FreshRunCreatesExactContent`, test the shipped stub itself with a line-prefix check or parser round-trip to pin the comment-only/YAML-null invariant required by SC-FR-011. [test-quality-20261102T055934-jay-flowers]

For merge-before-compare preservation, use composed `Run()` tests to assert both dispositions: a differing seed yields `Updated` and merged bytes, then an unchanged rerun yields `Skipped` and byte-identical content. [test-architecture-20261107T184105-jay-flowers] `TestRun_PreservesTargetDevDependenciesWhenUpdatingManifest` covered the refresh but not the rerun, which is what detects a merge moved after the equality check even when helper-level round trips still pass. [test-architecture-20261107T184105-jay-flowers]

### Artifact and Provenance Checks

Compare provenance records directly against the live manifest rather than comparing each to its own hardcoded expectation map, and check key-set equality in both directions as well as the per-entry values. [test-quality-20261106T194051-jay-flowers, test-quality-20261110T231548-jay-flowers] A one-way join can miss a manifest override with no provenance entry, while separate expectation maps allow the artifact and record to drift through partial updates. [test-quality-20261106T194051-jay-flowers, test-quality-20261110T231548-jay-flowers]

Compute a recorded digest from the current artifact if it means “known good now”; for a rollback target, state which historical artifact it describes and verify against a preserved testdata copy or a copy materialized from recorded commit provenance. [test-quality-20261107T160213-jay-flowers, test-quality-20261107T173756-jay-flowers] Updating `baseline_lock_sha256` in `plugin-package-rollback.json` and its test constant together checks editorial agreement, not the rollback target. [test-quality-20261107T160213-jay-flowers, test-quality-20261107T173756-jay-flowers]

When a shipped asset is transformed from a canonical source, derive the expected bytes independently of production code, assert directly what the transformation must exclude, and pin any precondition whose absence would silently trigger fallback. [test-quality-20261107T180029-jay-flowers] For the scaffolded `.opencode/package.json`, derive the expected manifest without `devDependencies`, assert that block is absent, and require the `overrides` anchor so the preservation test cannot silently take the return-shipped fallback. [test-quality-20261107T180029-jay-flowers]

### Instruction and Documentation Contract Tests

Discover all subjects of a class-wide convention the way production does, rather than hard-coding an exemplar: glob the persona directory and filter for the relevant permission block, or use the enrollment walk in `TestReviewerCapabilities_RepoLocalPersonasEnrolled` as a model. [test-architecture-20261108T185719-jay-flowers] For a shared tool with a canonical wrapper, check that the prose command, Bash frontmatter allow, and graceful-degradation row all name that entrypoint; PR 959's exemplar-only guard missed the conflicting invocation in `divisor-determinism.md`, and widening the guard also exposed an older gap in `divisor-curator`. [instruction-quality-20261108T194951-jay-flowers, test-architecture-20261108T185719-jay-flowers]

When a structural ban applies across instruction directories, derive scan roots from the instruction-surface definition or add a drift check that pins the expected root set. [determinism-20261115T210919-jay-flowers] `TestCommandContracts_RejectShellHeredocPayloads` scanned commands and their mirror but missed agents and skills and their mirrors until issue #1047 and PR #1124. [determinism-20261115T210919-jay-flowers] Use the exact canonical regex in the spec delta, design, and tasks, and check the positive cases against that spelling: in `<<-?\s*\$?\\?\s*['\"]?[A-Za-z_][A-Za-z0-9_]*['\"]?`, the second `\s*` is needed to catch `<<\ 'EOF'`, the case from issue #1048. [test-quality-20261116T012917-jay-flowers]

Map each scenario's WHEN and THEN steps to site-specific pins, count exact case-sensitive occurrences of each anchor within its span, and check that removing the text at any one wiring site makes at least one assertion fail. [test-quality-20261025T124634-jay-flowers, test-quality-20261025T124637-jay-flowers, test-quality-20261025T185044-jay-flowers] In PR 815, a generic build/test fix-loop phrase could survive deletion of the phase checkpoint wiring, including its green-supersession or resume re-entry instructions; distinct parentheticals separate the quick-tier, checkpoint, and Step 6 sites, while capitalization, hyphenation, and line wrapping can make restatements invisible to a literal pin. [test-quality-20261025T124634-jay-flowers, test-quality-20261025T124637-jay-flowers, test-quality-20261025T185044-jay-flowers]

For a tool's documented failure codes, drive parity tests from the tool's exported list and check every consuming command copy, canonical and scaffolded. [test-quality-20261125T040028-jay-flowers] `review-head-root.test.ts` does this with `REVIEW_HEAD_ROOT_ERROR_CODES`; where cross-language derivation is impractical, name the counterpart test beside the hardcoded list, and document each skipped code and its compensating check, as with `INVALID_ROOT` handling in the skill contract. [test-quality-20261125T040028-jay-flowers]

Keep copyable-recipe tests honest about scope: `TestOsvRecipeDoc_PinsMatchCanonicalJob` checks version pins, but the copyist's alignment contract also includes run flags such as `--ignore-scripts` and `--package-lock-only`, permissions, and step structure. [documentation-pipeline-20261107T190531-jay-flowers] Pin-first coverage is appropriate, but record the untested structural parity in the test or doc, or extend the comparison to the run-step commands. [documentation-pipeline-20261107T190531-jay-flowers]

The Linguist's Code Review Mode scope is Markdown instruction files: `.opencode/agents/*.md`, `.opencode/commands/*.md`, `.opencode/skills/*/SKILL.md`, `.opencode/uf/packs/*.md`, `AGENTS.md`, and `internal/scaffold/assets/opencode/**/*.md` mirrors. [instruction-quality-20261207T132756-jay-flowers] In Spec Review Mode, review OpenSpec artifacts only when they propose changes to instruction files; TypeScript source and mirrors, tests, and `.eval/fixtures/<name>/guidance.md` briefs do not create instruction scope, as in the empty-reviewer change for #1052. [instruction-quality-20261114T234921-jay-flowers, instruction-quality-20261207T132756-jay-flowers] A diff like PR 1408 with TypeScript, its test and scaffold mirror, and OpenSpec artifacts takes the Code Review Mode early exit: zero findings, approving verdict, and instruction lint skipped, with pre-flight separately reporting no in-scope files; the TypeScript logic remains for the Adversary, Architect, and Tester. [instruction-quality-20261207T132756-jay-flowers]

## History

Oct 6-9: suite mechanics -- describe-brace hygiene, mock-executor injection (100 percent branch 
coverage on resolve_base_ref), conditional-passthrough fixtures. Oct 11 (Muti-Mind/Mx F 
removal): removal checklist crystallized across two iterations; the bundled-fix gap (untested 
validateDiffPath `/tmp` allowlisting) established the bundled-fix coverage obligation; `.gaze/` 
hygiene (baseline.json regeneration emits crap_stderr.txt/crap_stdout.txt -- track 
baseline.json, stage it explicitly). Oct 12: revert patterns; defense-in-depth inner-layer 
testing. Oct 14: mkdtemp/real-repo scope split (PR #723); broad-spy negative assertions for 
deletion-fixes. Oct 16 (PR #707): writer-reader seam tests. Oct 19 (PR #753): composite 
end-state pinning, source-scan limits, producer-derived fixtures. Oct 20: an unenforced 94.61 
percent recorded baseline drove tracked-issue deferrals; PR #783 exposed vacuous parity 
assertions, the helper-duplication threshold, and learning-not-self-executing; PR #784 exposed 
mockClear windowing. Oct 22: absent-vs-default fakes and spec pin discipline; the 
ts-plugin-coverage-gate governance change (issue #780) raised the statements floor 90 -> 94 -- 
1.18 points under the 95.18 percent measurement for cross-platform V8 divergence (integer 
floors only), with executable proof of both gate modes and the four-artifact provenance 
exemplar. The scope-based Go coverage gate was operational by the Oct 11 removal and now 
anchors `make check` alongside `plugin-test`.

## Open Conflicts

- **One implementation:** For a duplicated Go and TypeScript contract, keep one tested production path: delete the unconsumed Go twin and test the TypeScript plugin, or give Go a real consumer and remove the TypeScript duplication. [coverage-strategy-20261206T231415-jay-flowers, test-quality-20261207T014721-jay-flowers, test-quality-20261207T014723-jay-flowers]
- **Matching coverage in both runtimes:** For deterministic privilege-boundary helpers, require matching Vitest suites with fake `gh` executors in both runtimes, and verify “tested in both” by checking for actual imports. [testing-20261207T012900-jay-flowers]
