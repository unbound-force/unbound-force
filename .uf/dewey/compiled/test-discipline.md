---
tier: draft
compiled_at: 2026-10-25T16:29:11Z
compiled_by: rits/zai-org/glm-5-3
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
---

# Test Discipline

## Current State (October 2026)

### Go Test Conventions

Standard library `testing` only (no testify): `t.Errorf`/`t.Fatalf` directly, 
`TestXxx_Description` names, `t.TempDir()` isolation, CI-enforced `-race -count=1`. Go tests 
may walk the real repo tree (`findProjectRoot`, `internal/scaffold/scaffold_test.go`) to pin 
real-repo invariants the plugin fixture suite cannot reach.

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

### Coverage Gating

Scope-based Go gate: `make coverage-gate` (`cmd/coverage-gate`, `coverage-gate.json`) applies 
per-package thresholds to changed packages; `make check` depends on it plus `plugin-test`. 
Removals delete scope entries but never change threshold values. Percentages recorded in change 
artifacts (design risk notes) enforce nothing -- convert deferrals into tracked follow-up 
issues cited in the risk note. Quality-gate and CI-only changes are documentation-gate exempt 
but must show the four-artifact provenance pattern: gate-config provenance comment, 
CHANGELOG.md entry, AGENTS.md convention bullet (value plus governance control), and an 
explicit documentation-issue exemption claim in proposal/tasks.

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

## review-dispatch-20261101T192323-jay-flowers

When a regression test for a validation relaxation relies on a shared JSON fixture's implicit null default for the relaxed field (rather than assigning null explicitly in the test body), the test's coverage claim is coupled to fixture state it does not control. The pattern is legitimate — leaving the field untouched exercises the full null path including schema validation and artifact persistence — but it erodes silently: a later fixture edit that introduces a non-null default keeps the test green while removing coverage of exactly the relaxation the test was written to protect. Mitigation: either assign the relaxed field explicitly to null in the test body (payload state is identical after structuredClone), or add an inline comment naming the fixture file and line whose null default the test depends on, so a fixture edit surfaces the coupling. Observed reviewing accept-variantless-parent-model (PR #898): both variantless-acceptance tests in finalize-error-boundaries.test.ts depend on sample-review-dispatch.json:49.

## test-architecture-20261028T214435-jay-flowers

A retrospective learning captured during a change's own workflow that recommends a stronger test pattern for that change's deliverable creates an actionable obligation in the introducing change while it is still open — shipping the learning as prose while the code ships the weaker sanctioned path selects that path by omission rather than by decision. Verified on port-uf-rebase-pr post-PR review (2026-10-28): the test-architecture learning committed in the PR names uf.rebase-pr's force-push bounds as its example and directs asserting the load-bearing guardrail phrases 'in the introducing change', but the change landed only expectedAssetPaths registration plus parity/count coverage; symmetric loss of the never-force / never-push-base guardrails from both mirror copies remains invisible to every gate, and no design.md rationale records a deliberate choice of the parity-only path. Reviewer check: when a PR's own newly committed learning cites that PR as its example, diff the learning's recommendation against the PR's test surface before approving — either implement the recommendation in the PR or require an explicit recorded decision (with rationale) for the weaker path.

## test-architecture-20261101T011208-jay-flowers

When a spec moves a MUST's guarantee into a wiring layer by passing a pre-computed outcome into a pure function (e.g., resolveSelection taking a ClassifierOutcome computed by the caller), unit tests on the pure function can only prove the outcome is *ignored* — they cannot detect that the producing subsystem (classifier cascade, engine, network call) was *invoked anyway*. A MUST phrased as "X bypasses the cascade entirely" then has no failing-test vehicle unless the plan adds a wiring-level assertion: a spy on the injected spawn/fetch seams, or an audit-record field that distinguishes "not run" from "result ignored". Verified on the model-matrix-delegation spec review: the landed unit tests passed synthetic selected outcomes alongside explicit params and asserted pack: null, while the wiring task's wording ("resolve the selection through resolveSelection with the classifier cascade for implement/unknown kinds") permitted an eager implementation that would violate the 45s-latency guard with every enumerated test green. Rule of thumb: for every "subsystem must not run" MUST, require an enumerated test that observes the subsystem's invocation seam, not just the selection record's final values.

## test-fixtures-20261031T195245-jay-flowers

Seed-then-modify-then-rerun disposition regression tests (TestRun_ConstitutionPreservedOnRerun, TestRun_ReviewerCapabilitiesPreservedOnRerun in unbound-force internal/scaffold/scaffold_test.go) discard the seeding run's *Result, which gaze reports as a P0 ReturnValue gap for the test. When the pinned spec scenario includes first-deploy semantics ("reported in the Created disposition list"), assert the seeded file's membership in the first run's Created list inside the same test — a single membership loop makes the test self-contained against the scenario and closes the gap. Discarding is defensible only when first-deploy membership is already pinned per-file elsewhere (TestRun_CreatesFiles iterates expectedInitiallyDeployedAssetPaths and asserts each deployed asset in result.Created); environment-tolerant count-range checks are weaker than per-file membership and should not be the coverage rationale.

## test-infrastructure-20261102T212355-jay-flowers

When a library is built around a DI seam for testability (e.g. PreflightDeclaredDependencies with an injectable runProcess), the production adapters that sit AT the seam are the code least covered by the DI-based suite — every test injects a fake, so the adapter itself is only ever exercised by higher-layer tests that mock one level above it. In the preflight-declared change, runProcessNoShell (the production runProcess) contained the subtlest logic in the diff — a three-way error classification (timeout kill vs output-limit kill vs ordinary exit; the output-limit branch keyed on err.code === "ENOBUFS", which Node 24 and Bun 1.4 never report -- they use ERR_CHILD_PROCESS_STDIO_MAXBUFFER) added to fix a review finding — and repo-wide grep showed zero test coverage at any layer; unit tests injected the whole function away, golden tests mocked execFile above it, and round-trips only hit two of the three classes. Rule of thumb: for every injected dependency, ask "what test covers the production implementation of this seam?" If none does, either export the adapter or extract its classification logic into a pure helper and table-test it directly. Fixes made during review loops are especially prone to this gap — the fix lands in the adapter, the tests all sit on the fake side.

## test-quality-20261027T182852-jay-flowers

Design-derived test matrices inherit the design's blind spots. When a tasks.md or design decision enumerates test cases, transcribing them verbatim leaves every behavior added during implementation (GoDoc contracts, defensive branches) unverified. In the unbound-force replicator-version-floor change (2026-10), the comparator test table for checkReplicatorVersion covered equal cores and minor/patch transitions, but every case shared major=0, so the major-ordering branch never executed — a refactor breaking major-version ordering would pass the suite. The same matrix omitted the parser's documented non-digit rejection (isAllDigits vs '+7'), the only validation layer guarding the design's self-identified format-drift risk. Rule of thumb: for each new validator or comparator, enumerate one boundary row per component level and per documented rejection before shipping, independent of what the design artifact listed; design matrices describe intent, not coverage completeness.

## test-quality-20261027T190751-jay-flowers

Two patterns from the unbound-force doctor test suite strengthen assertions on CheckResult groups. (1) Zero-value presence trap: Severity Pass is the Go zero value, so a results-by-name map lookup cannot distinguish a passing result from a missing one — assert presence explicitly with the comma-ok idiom (`if _, ok := results[name]; !ok`) and additionally loop over all group results to enforce group-wide invariants (e.g., every result in a fully-healthy group must be Pass), so future sub-checks inherit the guarantee. (2) Structural JSON-visibility verification: to prove a result is machine-consumable, serialize through the real formatter (FormatJSON), unmarshal the output back into the report type, locate the result by walking group name then result name (the lookup path a JSON consumer keys on), and compare severity via its lowercase wire string (`Severity.String()`) rather than the in-memory Go value — this pins the serialized contract, not just the in-memory struct, and catches MarshalJSON regressions.

## test-quality-20261029T131605-jay-flowers

Load-or-degrade catch branches stay untested when every test fixture constructs a valid config source. Before accepting a try/catch that returns a fallback, grep the test suite for a case that makes the try block throw; if none exists, the fallback contract is unverified. To make the fallback observable, configure a non-default value first, then corrupt the source (e.g. writeFile '{ not json' over the config), and assert exact pinned fallback values — not typeof checks — so a regression that applies configured-instead-of-default (or default-instead-of-configured) values fails loudly. Applied in review-dispatch: configure the matrix to 1200s, corrupt .uf/review-matrix.yaml, then assert base_ms === 600_000 plus the degradation warning.

## test-quality-20261029T132814-jay-flowers

Enumerated integration-test requirements in tasks.md can be marked complete via level-substitution: a scenario listed under 'Add integration tests' gets covered by pure-function unit tests in a different suite, satisfying each wiring link individually while the composed path stays untested. Observed on opsx/derive-per-run-timeout task 4.3: 'per-entry tiers derive different bases' was satisfied by run-timeout.test.ts unit tests and review-dispatch.test.ts planner tests, while dispatch-review-runs.test.ts (the named integration suite exercising the actual call site) contained zero references to per_run_timeout_tiers. Verification rule: before marking an integration-test task checkbox complete, grep the named integration suite for each enumerated scenario's distinctive input (e.g., per_run_timeout_tiers in dispatch-review-runs.test.ts) — absence means the requirement was level-substituted, not delivered.

## test-quality-20261031T231021-jay-flowers

Schema-registry sample fixtures classified 'invalid' must be invalid at the layer the validation harness asserts. Loader-enforced rules — filesystem pack-existence checks, role-aware credential-population guards — are invisible to JSON Schema validation, so fixtures exercising them pass schema validation and silently satisfy an agreement-only harness. Cross-validation harnesses must assert per-fixture expected verdicts (filename or metadata convention), not merely identical verdicts between two validators; otherwise shared drift to accept an invalid shape goes undetected. On the model-matrix-delegation review (2026-10-31), task 2.5's harness asserted only v1.schema.json/Zod agreement while two of six task-4.2 invalid fixtures were loader-level invalid only, leaving MM-FR-008's 'invalid samples fail' scenario with no implementable test.

## test-quality-20261101T134639-jay-flowers

Whitelisted override fields need an end-to-end propagation assertion, not just parse/merge coverage. In the model-matrix review (PR #894), profiles.*.variant was schema-tested, override-whitelist-tested, and merge-tested — yet no test asserted it flowing through resolveSelection into the child-session spawn: every selection fixture used variant-less profiles, and the only spawn-level variant assertion covered the explicit input variant. A regression in the propagation helper would have been silent. Rule of thumb: for every user-configurable field on a whitelisted path, pin at least one assertion at the consumption seam (the spawn/request boundary), and audit selection fixtures for fields that are configurable but never carried.

## test-quality-20261102T055934-jay-flowers

Exact-content tests that compare seeded output against the same Go constant the code writes are tautological content guards: they pin the write path, not the constant's required properties. In the unbound-force scaffold, TestRun_OverrideStubs_FreshRunCreatesExactContent asserts file == modelMatrixOverrideStub, so it cannot catch a constant edit that breaks the comment-only/YAML-null invariant SC-FR-011 depends on — the property that lets seeded per-developer overrides load as no-ops with zero loader changes. Loader tests elsewhere (model-matrix.test.ts) verify comment-only semantics only with their own fixtures, so nothing pins the shipped constants. Rule of thumb: whenever a seeded constant must satisfy an invariant (comment-only/YAML-null, no duplicate entries, must-not-contain-X, must-contain-Y), add a property test over the constant itself — a line-prefix check or a parser round-trip — separate from the exact-content wiring test. The in-repo precedent is TestEnsureGitignore_FreshDir asserting .gaze/ absence and pattern presence directly against the written block rather than relying only on the repo-drift equality test.

## test-quality-20261102T133018-jay-flowers

CLI-mode test coverage that exercises only rejection paths (flag conflicts, help text) leaves the flag→Options wiring untested: scaffold-level tests construct the mode field directly, so a dropped wiring line in the command layer ships a full-behavior regression under the flag with the entire suite green. Observed reviewing unbound-force PR #918 (2026-11-02): `uf init --overrides` had a conflict matrix, cobra-surface rejection tests, and help-text assertions at the cmd layer plus exhaustive Options.OverridesOnly behavior coverage in package scaffold — but no cmd-layer happy-path invocation, so removing `OverridesOnly: p.overridesOnly` from runInit's Options literal would make `--overrides` silently run a full scaffold, uncaught by any test. Rule: every new CLI mode needs at least one happy-path test through the command surface (runXxx or cobra Execute) asserting the mode's defining observable contract — for --overrides, the exact entry set — not just its rejection paths. Such tests are cheap whenever the mode early-exits before sub-tool or plugin activation, and the assertion machinery usually already exists at the scaffold layer to reuse.

