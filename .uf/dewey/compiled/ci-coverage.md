---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - ci-integration-20261019T134429-jay-flowers
  - gh-cli-contracts-20261101T213525-jay-flowers
  - go-testing-20261027T182835-jay-flowers
  - go-testing-20261027T182849-jay-flowers
  - go-testing-20261027T190732-jay-flowers
  - input-validation-20261102T052534-jay-flowers
  - pre-flight-scope-filter-20260817T195621-jay-flowers
  - scaffold-content-gates-20261102T045330-jay-flowers
  - scaffold-testing-20261102T050001-jay-flowers
  - test-coverage-20261025T183506-jay-flowers
  - test-quality-20261102T133018-jay-flowers
topic: ci-coverage
---

## ci-integration-20261019T134429-jay-flowers

Same-run artifact handoff pattern for CI quality reports: upload the coverage profile as a named artifact in the producing job on EVERY trigger event (including PRs) so the wiring is exercised cheaply on every PR run, then consume it from a downstream push-to-main-only job gated on `needs:`. Same run + same commit guarantees the profile's import paths map to identical source. On PR events the consumer job's `if:` evaluates false and the job is skipped (not failed) — pre-flight CI matrices should treat that as an expected-skip, not a pending or failed check. If an upstream gate step fails, the artifact is never uploaded and the consumer is skipped, which is the correct behavior: a failing build should not produce a quality report.

## gh-cli-contracts-20261101T213525-jay-flowers

uf_finale_ci_poll (unbound-force/unbound-force issue #895) failed at runtime with 'Unknown JSON field: \"conclusion\"' while its full test suite passed, because the tool invoked `gh pr checks --json name,state,conclusion,detailsUrl` — a field set that subcommand never exposed. `gh pr checks --json` emits name/state/bucket/link; `conclusion` belongs to `gh pr view --json statusCheckRollup` and `gh run view --json` check runs. The plugin's unit and golden-shape tests fabricated `conclusion`/`detailsUrl` in their gh mocks, so mock-based tests pinned the assumed schema instead of the real one — CI stayed green (94% coverage floor included) while the tool failed on every poll iteration and /uf.finale's CI-watch step degraded to manual polling. Rule: when a tool shells out to an external CLI and parses its `--json` output, the mock must be derived from that exact subcommand's documented field set (or a captured real response), not from a sibling command's schema or from memory; where feasible, add a smoke test that executes the real command with the exact field list so field-name drift fails in CI instead of production. Related prior learning: spec-review-20261029T060640-jay-flowers (gh pr view exposes no baseRepository field — same field-existence gotcha class).

## go-testing-20261027T182835-jay-flowers

In Go table tests that collect results into a map keyed by result name, a zero-valued enum makes a plain lookup indistinguishable from absence. In unbound-force's internal/doctor, Severity's zero value is Pass, so `results["replicator version"].Severity != Pass` fails correctly for a Warn result but `results["x"].Severity == Pass` passes even when "x" was never emitted — a sub-check that silently stops appending its result would keep the test green. When asserting a zero-value outcome (Pass, 0, "", false, nil), first assert presence explicitly: `if _, ok := results[name]; !ok { t.Errorf("%s result not found", name) }`. The replicator-version-floor tests (TestCheckReplicator_AllPass, TestCheckReplicator_VersionFloor) demonstrate the pattern with an explanatory comment; future doctor sub-check tests should inherit it.

## go-testing-20261027T182849-jay-flowers

In the unbound-force doctor package, Severity "Pass" is the Go zero value, so a table-driven test that looks up results in a map[string]CheckResult and asserts `results[name].Severity != Pass` passes vacuously when the named result is missing entirely — the zero-value lookup also reads as Pass. Tests that assert a passing sub-check must first assert presence explicitly (`if _, ok := results[name]; !ok { t.Errorf(...) }`) before reading Severity, or iterate group.Results asserting every expected name exists. TestCheckReplicator_AllPass in internal/doctor/doctor_test.go demonstrates the correct pattern: presence loop over expected result names, plus an all-results-Pass loop so any future sub-check inherits the guarantee.

## go-testing-20261027T190732-jay-flowers

In the uf doctor Go test suite, Severity's Pass is the zero value, so results[name].Severity == Pass evaluates true for a MISSING map entry as well as a passing one. Tests that collect CheckGroup results into map[string]CheckResult must assert key presence (comma-ok or explicit name loop) before comparing severity. TestCheckReplicator_AllPass (internal/doctor/doctor_test.go) documents this in-line and asserts presence for each expected sub-check name ("replicator", "replicator version", ".uf/replicator/", "MCP config") before any severity comparison. Without the presence assertion, a sub-check that silently stops being emitted still passes its severity check — a regression can hide behind a green test.

## input-validation-20261102T052534-jay-flowers

Validation infrastructure that exists and passes CI does not imply enforcement at the consumption boundary. In unbound-force (issue #561), internal/schemas ValidateBytes/ValidateArtifact have extensive _test.go coverage across eight test files, yet a repo-wide grep shows zero production call sites — ReadEnvelope (internal/artifacts/artifacts.go) unmarshals artifact envelopes with no schema check. CI tests that exercise a validator prove the validator works, not that consumers call it. When triaging or reviewing validation-gap reports, verify the call chain from the input boundary to the validator — grep for production call sites — rather than accepting the validator's existence as evidence of enforcement.

## pre-flight-scope-filter-20260817T195621-jay-flowers

When implementing instruction-only Markdown changes to skills (like the pre-flight scope filter addition), the full spec-review-implement-review pipeline still applies, but the coverage strategy must be explicitly adapted. Instead of traditional unit tests, use a three-tier approach: (1) automated scaffold drift detection via TestEmbeddedAssets_MatchSource to verify source and scaffold copies are byte-identical, (2) automated CI parity via make check to ensure no regressions, and (3) behavioral manual verification with a concrete checklist of items to confirm in the modified file. Constitution Principle IV requires the coverage strategy to be formally documented even for instruction-only changes — the strategy is different from compiled code but must still be defined.

## scaffold-content-gates-20261102T045330-jay-flowers

Scaffold content-gate tests in internal/scaffold/scaffold_test.go (TestQuestionToolPresentationContractGates, TestConsolidateDispatchFinalizationContractGates) read only the embedded mirror assets via assetContent("opencode/commands/<name>") — not the live .opencode/commands/ files. Canonical-source coverage comes transitively: TestEmbeddedAssets_MatchSource walks the full internal/scaffold/assets/ tree and enforces byte-identity against the repo-root canonical files, so embedded-asset pins cover both copies. The dual-read pattern (live canonical + embedded mirror) lives in command_contract_test.go's assertCommandCopies. When a design doc or task describes a new content gate, name the actual read path (embedded mirror + drift-test transitivity vs. assertCommandCopies dual read) — describing an embedded-only gate as reading canonical sources creates record-versus-code drift even though the enforced contract is identical.

## scaffold-testing-20261102T050001-jay-flowers

Stealth-mode Run() tests that assert a file was NOT deployed must stub LookPath — a real opencode binary found on PATH runs real `opencode debug config` probes during plugin activation (defaulted ExecCmdInDir) and opencode itself writes .opencode/.gitignore into the target, a foreign actor that masquerades as a scaffold deployment and makes the test machine-dependent (discovered in init-override-stubs-gitignore-sync task 5.3, TestRun_OpencodeGitignore_StealthSkipsIt; npm ci only creates node_modules, verified empirically). The inverse trap: stubbing LookPath empty makes activation fail with a non-nil err, and Run()'s stealth arm treats any subResult.err as fatal ("stealth init sub-tool %q failed") — the run aborts and rolls back. The deterministic wiring sits between the two: LookPath finds only node and npm (opencode absent, the CI-machine shape), ExecCmdInDir answers the version probes and npm ci with canned output, so activation lands on its err-free "skipped" disposition and stealth proceeds. Also note runScaffoldWithoutExternalTools preserves a pre-set ExecCmd, so a stealth test can pass the stealthGitFake as ExecCmd and still get the LookPath/ExecCmdInDir guards defaulted. Pre-existing stealth tests wired with a real LookPath (TestRun_OverrideStubs_StealthWritesNeitherFile) pass only accidentally — their asserted paths happen not to collide with what opencode/npm write.

## test-coverage-20261025T183506-jay-flowers

When converting a silent no-op (nil return) into a visible result, states that were previously observationally identical become distinct — and tests usually pin only the side the change touched. In fix-init-speckit-sentinel, "sentinel exists + binary found" became a visible "already configured" subToolResult while "sentinel exists + binary missing" (LookPath gate) stayed result-less. The combined missing-binary case is the only test that can discriminate a gate-ordering regression (sentinel check moved ahead of the LookPath gate would report "already configured" for an absent tool), yet it was codified as a MUST scenario (FR-019 scenario 2) without a pinning test. When a change alters the observable boundary of a branch, enumerate the adjacent no-result gates upstream of that branch and pin the combined scenarios (gate triggered + branch state present), not just the branch you changed.

## test-quality-20261102T133018-jay-flowers

CLI-mode test coverage that exercises only rejection paths (flag conflicts, help text) leaves the flag→Options wiring untested: scaffold-level tests construct the mode field directly, so a dropped wiring line in the command layer ships a full-behavior regression under the flag with the entire suite green. Observed reviewing unbound-force PR #918 (2026-11-02): `uf init --overrides` had a conflict matrix, cobra-surface rejection tests, and help-text assertions at the cmd layer plus exhaustive Options.OverridesOnly behavior coverage in package scaffold — but no cmd-layer happy-path invocation, so removing `OverridesOnly: p.overridesOnly` from runInit's Options literal would make `--overrides` silently run a full scaffold, uncaught by any test. Rule: every new CLI mode needs at least one happy-path test through the command surface (runXxx or cobra Execute) asserting the mode's defining observable contract — for --overrides, the exact entry set — not just its rejection paths. Such tests are cheap whenever the mode early-exits before sub-tool or plugin activation, and the assertion machinery usually already exists at the scaffold layer to reuse.

