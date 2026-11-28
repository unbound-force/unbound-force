---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - review-dispatch-20261031T025137-jay-flowers
  - review-dispatch-20261101T192323-jay-flowers
  - review-dispatch-20261104T155628-jay-flowers
  - review-dispatch-20261104T155630-jay-flowers
  - test-fixtures-20261031T195245-jay-flowers
  - test-isolation-20261030T010352-jay-flowers
  - test-quality-20261025T124634-jay-flowers
  - test-quality-20261027T182852-jay-flowers
  - test-quality-20261027T190751-jay-flowers
  - test-quality-20261027T211149-jay-flowers
  - test-quality-20261028T231800-jay-flowers
  - test-quality-20261029T131605-jay-flowers
  - test-quality-20261101T134639-jay-flowers
  - test-quality-20261102T055934-jay-flowers
topic: test-discipline
---

## review-dispatch-20261031T025137-jay-flowers

Test-review pattern — error-code enumeration: when a change adds structured error codes (or any error discriminant) to a tool or API, enumerate every code literal the new production code returns and grep the test suite for each; the codes with zero test-file matches are the coverage gaps, and a statements-coverage floor (94% here) will not surface a single uncovered branch. Applied to review-dispatch PR #882 (manifest diff delivery): 9 of 10 new fail-closed codes had explicit assertions in read-diff-chunk.test.ts; only manifest_write_failed (the persistDiffManifest write-failure branch in buildReviewPrompts) was missed — found in minutes by enumeration rather than by reading tests. Mechanical enough to script as a pre-dispatch checklist step for any plugin change that introduces error codes.

## review-dispatch-20261101T192323-jay-flowers

When a regression test for a validation relaxation relies on a shared JSON fixture's implicit null default for the relaxed field (rather than assigning null explicitly in the test body), the test's coverage claim is coupled to fixture state it does not control. The pattern is legitimate — leaving the field untouched exercises the full null path including schema validation and artifact persistence — but it erodes silently: a later fixture edit that introduces a non-null default keeps the test green while removing coverage of exactly the relaxation the test was written to protect. Mitigation: either assign the relaxed field explicitly to null in the test body (payload state is identical after structuredClone), or add an inline comment naming the fixture file and line whose null default the test depends on, so a fixture edit surfaces the coupling. Observed reviewing accept-variantless-parent-model (PR #898): both variantless-acceptance tests in finalize-error-boundaries.test.ts depend on sample-review-dispatch.json:49.

## review-dispatch-20261104T155628-jay-flowers

Make reader-tool coverage enumeration mechanical: list every literal in the tool's input-schema enum (or every error code) and grep the test suite for each literal; the literals with zero happy-path matches are the coverage gaps, and the .opencode suite's 94 percent statements floor never surfaces them. On PR 949's RD-FR-057 suite (.opencode/test/read-dispatch-artifact.test.ts), this enumeration finds section "advisories" never requested and section "findings" requested only past-the-end (offset 5 of a 1-entry section), even though RD-FR-056 requires the triage consumer to read both sections through the tool. Third recurrence of scenario-derived test lists missing requirement-body-enumerated conditions (after learning/review-dispatch-20261104T143125-jay-flowers and the RD-FR-057 oversize-bound gap): judgment-based derivation keeps missing them, so the enumeration belongs in a mechanical pre-merge checklist step (grep each enum literal), extending learning/review-dispatch-20261031T025137-jay-flowers from error codes to all input-schema enum literals.

## review-dispatch-20261104T155630-jay-flowers

Selector-surface coverage enumeration: when a change ships a tool whose contract fans out over an enumerated set (section selectors, error codes, modes), enumerate every value the production code branches on and grep the new test suite for a success-path request of each; values with zero matches are the coverage gaps even when every spec-enumerated scenario passes. Applied to read_dispatch_artifact on PR #949 (review-dispatch-consumer-bounds): all three RD-FR-057 scenarios passed while two of five section selector values had no success-path coverage — advisories was never requested, and findings was requested only past the end, an assertion the equal-length runs array would also satisfy. The consumer contract (RD-FR-056) reads those exact sections live, so the gap was load-bearing. Extends the error-code enumeration pattern (learning/review-dispatch-20261031T025137-jay-flowers) from error discriminants to selector discriminants; empty-path assertions must not be counted as coverage of a selector's success path.

## test-fixtures-20261031T195245-jay-flowers

Seed-then-modify-then-rerun disposition regression tests (TestRun_ConstitutionPreservedOnRerun, TestRun_ReviewerCapabilitiesPreservedOnRerun in unbound-force internal/scaffold/scaffold_test.go) discard the seeding run's *Result, which gaze reports as a P0 ReturnValue gap for the test. When the pinned spec scenario includes first-deploy semantics ("reported in the Created disposition list"), assert the seeded file's membership in the first run's Created list inside the same test — a single membership loop makes the test self-contained against the scenario and closes the gap. Discarding is defensible only when first-deploy membership is already pinned per-file elsewhere (TestRun_CreatesFiles iterates expectedInitiallyDeployedAssetPaths and asserts each deployed asset in result.Created); environment-tolerant count-range checks are weaker than per-file membership and should not be the coverage rationale.

## test-isolation-20261030T010352-jay-flowers

Restoring a process.env variable by assignment cannot represent "originally unset": `process.env.TMPDIR = savedValue` stringifies a captured `undefined` into the literal string "undefined", so `os.tmpdir()` returns a relative "undefined" path for the rest of the process — filesystem tests then silently write into the working tree while staying green (test and code under test read the same corrupted env). Restore with `if (saved === undefined) delete process.env.X; else process.env.X = saved;`, or use `vi.stubEnv`/`vi.unstubAllEnvs`. Note TMPDIR is always set on macOS but unset on Linux/CI runners, so this class of bug hides locally and surfaces in CI (or as untracked-file residue). Observed in .opencode/test/fetch-failed-run-logs.test.ts permissions test.

## test-quality-20261025T124634-jay-flowers

Second instance of the span-pin phrase-presence trap (PR 815, build/test fix loop): a feature wired into three gates — quick-tier pre-flight (uf.unleash.md ~782), per-phase checkpoint (~1170), and the Step 6 soft gate (~1235, covered by the separate codeReviewStep span) — was pinned with one generic feature-phrase Contains plus a parameter table holding only quick-tier and loop-block phrases, leaving the phase-checkpoint wiring (green-supersession and resume re-entry semantics) undetectable by regression. Audit procedure for pin depth: for each wiring site of the pinned feature, delete that site's text (mentally or in a scratch copy) and confirm at least one assertion fails; if none fails, the site is unpinned. Parenthetical qualifiers that naturally distinguish wiring sites — 'run the build/test fix loop (above)' vs '(defined below the classification contract in this step)' vs '(defined in Step 5)' — make serviceable per-site pins without rewording the command template; hyphenated ('fix-loop') and capitalized ('Build/test fix loop') variants do not match a lowercase strings.Contains pin and provide no coverage.

## test-quality-20261027T182852-jay-flowers

Design-derived test matrices inherit the design's blind spots. When a tasks.md or design decision enumerates test cases, transcribing them verbatim leaves every behavior added during implementation (GoDoc contracts, defensive branches) unverified. In the unbound-force replicator-version-floor change (2026-10), the comparator test table for checkReplicatorVersion covered equal cores and minor/patch transitions, but every case shared major=0, so the major-ordering branch never executed — a refactor breaking major-version ordering would pass the suite. The same matrix omitted the parser's documented non-digit rejection (isAllDigits vs '+7'), the only validation layer guarding the design's self-identified format-drift risk. Rule of thumb: for each new validator or comparator, enumerate one boundary row per component level and per documented rejection before shipping, independent of what the design artifact listed; design matrices describe intent, not coverage completeness.

## test-quality-20261027T190751-jay-flowers

Two patterns from the unbound-force doctor test suite strengthen assertions on CheckResult groups. (1) Zero-value presence trap: Severity Pass is the Go zero value, so a results-by-name map lookup cannot distinguish a passing result from a missing one — assert presence explicitly with the comma-ok idiom (`if _, ok := results[name]; !ok`) and additionally loop over all group results to enforce group-wide invariants (e.g., every result in a fully-healthy group must be Pass), so future sub-checks inherit the guarantee. (2) Structural JSON-visibility verification: to prove a result is machine-consumable, serialize through the real formatter (FormatJSON), unmarshal the output back into the report type, locate the result by walking group name then result name (the lookup path a JSON consumer keys on), and compare severity via its lowercase wire string (`Severity.String()`) rather than the in-memory Go value — this pins the serialized contract, not just the in-memory struct, and catches MarshalJSON regressions.

## test-quality-20261027T211149-jay-flowers

A design doc that sanctions a deliberate divergence from a sibling implementation's semantics pins the decision in prose only unless a test row exercises the divergent input — and prose-only pinning is half a decision. In unbound-force's replicator-version-floor change, design D4 documents that parseVersionTriple accepts padded cores (v0.07.0 orders as 0.7.0) as a deliberate divergence from the sibling parseSemverComponent, which rejects leading-zero components; the divergence was documented in review round 1, but through rounds 2 and 3 no test table ever gained a padded-core row. A future consistency refactor toward the sibling's stricter semantics would pass the full suite while silently flipping documented behavior. Review check: for every "deliberate divergence" or "rejected reuse because semantics differ" note in a design's alternatives analysis, grep the test tables for the divergent input; if absent, flag a LOW unpinned-divergence gap. Complements learning test-quality-20261027T182852 (design matrices describe intent, not coverage completeness): that rule covers behaviors added during implementation; this one covers behaviors the design explicitly chose to keep different from an existing implementation.

## test-quality-20261028T231800-jay-flowers

Calibration examples with exactly-integral arithmetic do not pin flooring semantics. In run-timeout.test.ts, the 'whole KiB above the free window' example used 179_200 bytes: 179_200 - 65_536 = 113_664 = exactly 111 KiB, so Math.floor, Math.round, and Math.ceil all produce the same 166_500 ms — the documented whole-KiB flooring contract was unpinned, and a regression to Math.ceil passed the whole suite. When a test name claims to cover truncation/rounding behavior, include boundary inputs where the candidate implementations disagree (e.g., free_bytes + 1023 vs free_bytes + 1024); monotonicity loops cannot discriminate rounding modes either, since floor/round/ceil are all monotone.

## test-quality-20261029T131605-jay-flowers

Load-or-degrade catch branches stay untested when every test fixture constructs a valid config source. Before accepting a try/catch that returns a fallback, grep the test suite for a case that makes the try block throw; if none exists, the fallback contract is unverified. To make the fallback observable, configure a non-default value first, then corrupt the source (e.g. writeFile '{ not json' over the config), and assert exact pinned fallback values — not typeof checks — so a regression that applies configured-instead-of-default (or default-instead-of-configured) values fails loudly. Applied in review-dispatch: configure the matrix to 1200s, corrupt .uf/review-matrix.yaml, then assert base_ms === 600_000 plus the degradation warning.

## test-quality-20261101T134639-jay-flowers

Whitelisted override fields need an end-to-end propagation assertion, not just parse/merge coverage. In the model-matrix review (PR #894), profiles.*.variant was schema-tested, override-whitelist-tested, and merge-tested — yet no test asserted it flowing through resolveSelection into the child-session spawn: every selection fixture used variant-less profiles, and the only spawn-level variant assertion covered the explicit input variant. A regression in the propagation helper would have been silent. Rule of thumb: for every user-configurable field on a whitelisted path, pin at least one assertion at the consumption seam (the spawn/request boundary), and audit selection fixtures for fields that are configurable but never carried.

## test-quality-20261102T055934-jay-flowers

Exact-content tests that compare seeded output against the same Go constant the code writes are tautological content guards: they pin the write path, not the constant's required properties. In the unbound-force scaffold, TestRun_OverrideStubs_FreshRunCreatesExactContent asserts file == modelMatrixOverrideStub, so it cannot catch a constant edit that breaks the comment-only/YAML-null invariant SC-FR-011 depends on — the property that lets seeded per-developer overrides load as no-ops with zero loader changes. Loader tests elsewhere (model-matrix.test.ts) verify comment-only semantics only with their own fixtures, so nothing pins the shipped constants. Rule of thumb: whenever a seeded constant must satisfy an invariant (comment-only/YAML-null, no duplicate entries, must-not-contain-X, must-contain-Y), add a property test over the constant itself — a line-prefix check or a parser round-trip — separate from the exact-content wiring test. The in-repo precedent is TestEnsureGitignore_FreshDir asserting .gaze/ absence and pattern presence directly against the written block rather than relying only on the repo-drift equality test.

