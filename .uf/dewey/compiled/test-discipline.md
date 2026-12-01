---
tier: draft
compiled_at: 2026-12-01T21:40:35Z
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
topic: test-discipline
synthesis_model: gpt-6.2-sol
---

# Test Discipline

## Current State (November 2026)

### Go Test Conventions

Standard library `testing` only (no testify): `t.Errorf`/`t.Fatalf` directly, `TestXxx_Description` names, `t.TempDir()` isolation, CI-enforced `-race -count=1`. Go tests may walk the real repo tree (`findProjectRoot`, `internal/scaffold/scaffold_test.go`) to pin real-repo invariants the plugin fixture suite cannot reach.

### TypeScript Plugin Suite and Coverage Floors

`.opencode/test/*.test.ts` runs vitest 5.0.3 + `@vitest/coverage-v8` 5.0.3 (v8 provider, Node environment). Node engines floor `^22.22.2 || ^24.15.0 || >=26.0.0` (transitive `ini@7.0.0`); CI node 22 resolves v22.23.3. Floors in `.opencode/vitest.config.ts`: statements 94 percent (governance-controlled, changed only via a spec-workflow governance change), branches 85 percent.

Every plugin test runs against a `mkdtemp` scratch fixture, never the real repo root: they verify mechanisms, not real-repo artifact inclusion—adding a repo pack cannot break a plugin golden. Real-tree scenarios need a real-tree Go test or compositional verification (fixture mechanism test plus drift-test presence walk). Unpinned doc invariants: AGENTS.md pack listing vs `.opencode/uf/packs` set equality; `.opencode/skills/*/SKILL.md` frontmatter (doctor runtime only). Verification rationales must match actual command scope: `make lint` is Go-only (markdownlint via MegaLinter in CI); `make plugin-test` never verifies real-repo artifacts (PR #723).

### Coverage Gating

Scope-based Go gate: `make coverage-gate` (`cmd/coverage-gate`, `coverage-gate.json`) applies per-package thresholds to changed packages; `make check` depends on it plus `plugin-test`. Removals delete scope entries but never change threshold values. Percentages recorded in change artifacts (design risk notes) enforce nothing—convert deferrals into tracked follow-up issues cited in the risk note. Quality-gate and CI-only changes are documentation-gate exempt but must show the four-artifact provenance pattern: gate-config provenance comment, CHANGELOG.md entry, AGENTS.md convention bullet (value plus governance control), and an explicit documentation-issue exemption claim in proposal/tasks.

### Regression-Test Discipline

A regression test must reproduce the original failure; a test passing under old and new code is not a regression test (TC-006: bug fixes MUST include a test that fails without the fix). Deletion-fixes use negative assertions: spy the whole API family that can produce the forbidden side effect (six console methods plus stdout/stderr writes), assert zero calls, `mockRestore` in `finally`, `vi.resetAllMocks` in `beforeEach`. Defense-in-depth layers are tested independently (export or bypass the outer sanitization). Source-scan guards counting regex literals are representation-dependent—pair each with a behavioral test pinning the historical bug mode. Audit advertised properties for vacuity (name the input mutation that would fail them); identity pass-through “parity” comparisons (PR #783) pass forever—use execution checks instead.

- **Extend design matrices against the implementation.** For each validator or comparator, add a boundary case for every component level and a case for every documented rejection, including contracts and defensive branches introduced during implementation. The replicator-version-floor matrix kept `major=0` in every row and missed rejection of `+7` by `isAllDigits`; it covered design intent without pinning major ordering or the documented digit-only format [test-quality-20261027T182852-jay-flowers].
- **Force degradation paths.** For a load-or-degrade catch, verify that a test actually makes the load throw. Start with a non-default configured value, corrupt the source, and assert the exact fallback and warning, not merely the value's type. In review-dispatch, configure 1200s, corrupt `.uf/review-matrix.yaml`, and assert `base_ms === 600_000` plus the degradation warning [test-quality-20261029T131605-jay-flowers].
- **Test artifact properties independently of equality.** Comparing a seeded file with the same constant the writer uses pins the write path, not the constant's required properties. Separately test the shipped constant with a line check or parser round-trip: for `modelMatrixOverrideStub`, pin the comment-only/YAML-null invariant that makes the override a no-op under SC-FR-011; loader tests against separate fixtures do not pin it. `TestEnsureGitignore_FreshDir` is the precedent for asserting required patterns and `.gaze/` absence directly rather than relying on repo-drift equality [test-quality-20261102T055934-jay-flowers].

### Wiring, Integration, and Production Adapters

- **Observe bypass at the invocation seam.** A pure function receiving a precomputed outcome can prove it ignored the result, not that the producer never ran. For each “subsystem must not run” MUST, enumerate a wiring test using a spy on the injected spawn/fetch seam or an audit field that distinguishes “not run” from “result ignored.” In model-matrix delegation, `resolveSelection` returning `pack: null` for explicit parameters alongside a synthetic `ClassifierOutcome` could not catch eager classifier execution or protect the 45s latency guard [test-architecture-20261101T011208-jay-flowers].
- **Do not substitute unit tests for named integration scenarios.** Before checking off an integration-test task, look in the named suite for each scenario's distinctive input and verify that it reaches the actual call site. For derive-per-run-timeout task 4.3, unit and planner tests covered individual links, but `dispatch-review-runs.test.ts` contained no `per_run_timeout_tiers` case proving that different tiers derive different bases through dispatch [test-quality-20261029T132814-jay-flowers].
- **Assert configurable values where consumed.** For every whitelisted override field, carry a non-default value through to the spawn or request boundary. PR #894 covered `profiles.*.variant` in schema, whitelist, and merge tests, but selection fixtures omitted it and the spawn assertion exercised only the explicit input variant, leaving profile-to-spawn propagation unpinned [test-quality-20261101T134639-jay-flowers].
- **Give every CLI mode a command-level happy path.** Conflict tests and help assertions do not test flag-to-`Options` wiring, and package tests that construct the option directly cannot catch a dropped assignment. Invoke `runXxx` or Cobra `Execute` and assert the mode's defining observable result; for PR #918's `uf init --overrides`, assert the exact entry set so omission of `OverridesOnly: p.overridesOnly` cannot silently trigger a full scaffold [test-quality-20261102T133018-jay-flowers].

When every test injects a fake runner, pin the default runner's subprocess contract (argv, cwd, encoding, stdio, trim) or record the gap.

For each injected dependency, identify the test that exercises its production implementation, especially after a review-loop fix. If none does, expose the adapter for direct testing or extract its decision logic into a pure helper and table-test it. In preflight-declared, fakes bypassed `runProcessNoShell`, goldens mocked `execFile` above it, and round-trips did not cover all three error classes (timeout kill, output-limit kill, ordinary exit); the output-limit branch checked `ENOBUFS`, but Node 24 and Bun 1.4 report `ERR_CHILD_PROCESS_STDIO_MAXBUFFER` [test-infrastructure-20261102T212355-jay-flowers].

### Removal-Change Testing

Checklist for removals deleting packages and their test suites: (1) remaining test files updated (imports, test data); (2) `coverage-gate.json` scope entries removed, thresholds unchanged; (3) schema registry count assertions updated; (4) behavioral changes to surviving code covered; (5) review-verdict consumer matrices drop deleted consumers. Bundled behavioral fixes need their own coverage regardless of size (the October 2026 Muti-Mind/Mx F removal left a broadened `/tmp` path allowlist untested—a regression could silently re-narrow it). Full reverts: replacement paths covered (`tier_model_unavailable`), no orphaned fixtures or helpers, no unreachable validation branches (`validateRunModel` three-to-two). Security review of removals focuses on new code beside the deletion; deleted code has zero attack surface.

### Fixture Hygiene and Contract Assertions

Hand-written producer-format fixtures silently stop representing reachable state: derive fixtures from the producer's executed output (write-applying fake deps) or pin the producer's write format in the producing suite. One connecting test per contract seam: run the real producer write path against mocked filesystem dependencies, read the persisted bytes, feed them to the consumer parser, assert decision fields (`uf-finale.test.ts`, PR #707); shared constant modules remove constant drift, not shape drift. Fakes preserve absent-vs-default (`"field" in options ? options.field : "default"`, never `??`).

- **Own the input that makes a regression test meaningful.** For validation relaxations, explicitly set the relaxed field to `null` in the test body or document the shared fixture file and line supplying that value. Leaving it untouched still exercises schema validation and persistence, but a later non-null default can leave the test green without exercising the relaxation. Both PR #898 variantless-acceptance tests in `finalize-error-boundaries.test.ts` depend on `sample-review-dispatch.json:49` [review-dispatch-20261101T192323-jay-flowers].
- **Assert first-deploy dispositions by file.** In seed–modify–rerun tests, if the scenario says the file is reported as `Created` on first deployment, assert membership in the seeding run's `Result.Created`. This makes `TestRun_ConstitutionPreservedOnRerun` and `TestRun_ReviewerCapabilitiesPreservedOnRerun` self-contained and closes the gaze P0 `ReturnValue` gap. Discarding the result is defensible if per-file coverage already exists, as in `TestRun_CreatesFiles` iterating `expectedInitiallyDeployedAssetPaths`; environment-tolerant count ranges are not equivalent [test-fixtures-20261031T195245-jay-flowers].
- **Pin expected verdicts at the layer under test.** A schema-registry cross-validation harness should assert each fixture's expected verdict from its filename or metadata, not merely agreement between validators. Use schema-invalid samples for schema checks, and test loader-only rules such as pack existence and role-aware credential population at the loader. In model-matrix delegation, two of six invalid samples were loader-invalid only, while the `v1.schema.json`/Zod harness checked agreement alone, leaving MM-FR-008's “invalid samples fail” scenario unpinned [test-quality-20261031T231021-jay-flowers].
- **Check presence separately from zero-value success, and test the wire format.** In doctor result maps, Go's zero-value severity is `Pass`; use comma-ok lookups for required names and iterate all results to enforce group-wide invariants, so new sub-checks inherit them. To test JSON visibility, run `FormatJSON`, unmarshal into the report type, locate the result by group then result name, and compare severity against its lowercase `Severity.String()` wire value rather than just checking the in-memory enum [test-quality-20261027T190751-jay-flowers].

Suite-wide never-invoked guards are windowed by any earlier `afterEach(mockClear)`; prefer `toHaveBeenCalledTimes(N)` naming sanctioned callers. Mock-executor injection (uf-workflow `resolve_base_ref`): cover upstream/origin/main fallbacks, all-fail, empty-string skip, cwd pass-through; vary optional parameters (per_run_timeout_ms, model/tier/variant) to exercise conditional passthrough via promptCalls tracking. New persistent end states (log entries matching a scan grammar) need fixture matrices derived from those states; pin the composite (input → tool → probe) in the gate-enforcing suite. Mid-file `describe()` insertion can close the parent early and orphan later tests—verify brace structure. When a new suite would copy a helper already in more than two test files, extract it to a shared module in the same change (withBun shim hit 8 copies in PR #783)—a learning naming the in-flight change as extraction point does not self-execute.

### Spec Pins and Review Follow-Through

Spec structural pins: cover every FR with an acceptance scenario (enumerate the FR-to-pin mapping); derive pins from MUST clauses and scenario outcomes, not greppable strings; pin operative sentences, not headings; add absence checks for retired wording; when a rewording drops pinned fragments, diff the removed invariants and add replacement pins.

When a PR's own new learning cites that PR and recommends a stronger test, compare the recommendation with the actual test surface before approval. Implement it in the introducing change or record a deliberate decision and rationale for the weaker path. `port-uf-rebase-pr` registered `expectedAssetPaths` and added parity/count coverage, but did not pin the `uf.rebase-pr` never-force and never-push-base guardrails as its own learning recommended; removing both guardrails from both mirrors would still pass, and `design.md` did not justify parity-only coverage [test-architecture-20261028T214435-jay-flowers].

## History

- **Oct 6–9:** Suite mechanics—describe-brace hygiene, mock-executor injection (100 percent branch coverage on `resolve_base_ref`), conditional-passthrough fixtures.
- **Oct 11 (Muti-Mind/Mx F removal):** The removal checklist crystallized across two iterations; the untested `validateDiffPath` `/tmp` allowlisting established the bundled-fix coverage obligation. `.gaze/` hygiene: regenerating `baseline.json` emits `crap_stderr.txt` and `crap_stdout.txt`; track `baseline.json` and stage it explicitly.
- **Oct 12–19:** Oct 12 established revert patterns and defense-in-depth inner-layer testing. Oct 14 established the mkdtemp/real-repo scope split (PR #723) and broad-spy negative assertions for deletion-fixes. Oct 16 (PR #707) added writer-reader seam tests. Oct 19 (PR #753) added composite end-state pinning, source-scan limits, and producer-derived fixtures.
- **Oct 20:** An unenforced 94.61 percent recorded baseline drove tracked-issue deferrals; PR #783 exposed vacuous parity assertions, the helper-duplication threshold, and learning-not-self-executing; PR #784 exposed `mockClear` windowing.
- **Oct 22:** Absent-vs-default fakes and spec pin discipline; the `ts-plugin-coverage-gate` governance change (issue #780) raised the statements floor from 90 to 94—1.18 points below the 95.18 percent measurement to allow for cross-platform V8 divergence (integer floors only), with executable proof of both gate modes and the four-artifact provenance exemplar. The scope-based Go coverage gate was operational by the Oct 11 removal and now anchors `make check` alongside `plugin-test`.
