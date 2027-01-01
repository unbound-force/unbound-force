---
topic: regression-protection
tier: draft
compiled_at: 2026-12-27T23:26:51Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - regression-protection-20261104T224939-jay-flowers
  - regression-protection-20261105T191454-jay-flowers
  - regression-protection-20261105T195342-jay-flowers
  - regression-protection-20261106T200306-jay-flowers
  - regression-protection-20261107T195709-jay-flowers
  - github-actions-guards-20261217T154439-jay-flowers
  - regression-protection-20261107T165626-jay-flowers
  - regression-protection-20261107T184058-jay-flowers
  - regression-protection-20261107T184103-jay-flowers
  - regression-protection-20261107T190359-jay-flowers
  - regression-protection-20261107T190454-jay-flowers
  - spec-enforcement-20261105T143719-jay-flowers
  - test-quality-20261110T195006-jay-flowers
  - test-quality-20261110T195038-jay-flowers
  - regression-protection-20261218T194846-jay-flowers
  - regression-protection-20261219T233815-jay-flowers
  - ci-cd-20261222T222501-jay-flowers
---

# regression-protection

## Guard against ignored artifacts

When a change stops shipping an artifact and adds a gitignore line for it, move the one-time absence check into the recipe that produces it: chain `test ! -f <artifact>` after the producing command so the recipe fails if the file returns [regression-protection-20261104T224939-jay-flowers]. The ignore entry hides exactly this regression from `git status`, so a clean working tree is no longer evidence that the recipe left no artifact behind [regression-protection-20261104T224939-jay-flowers].

In PR #957, pair the ignore entry for `.opencode/package-lock.json` with an automated assertion such as `@test ! -e .opencode/package-lock.json` in the `make plugin-test` recipe, so dropping `--no-package-lock` fails CI instead of silently violating SC-FR-003's requirement not to track or ship the lockfile [spec-enforcement-20261105T143719-jay-flowers]. A one-time manual verification cannot catch later flag drift; the recipe assertion supplies the automated, reproducible evidence required by Constitution Principle IV [spec-enforcement-20261105T143719-jay-flowers]. The assertion checks absence, not authorship: a local run can fail on a spec-tolerated lockfile written by opencode, whereas a fresh CI checkout does not start with that foreign lockfile [spec-enforcement-20261105T143719-jay-flowers].

## Test parity across execution surfaces

When a verification-critical pin is duplicated across execution surfaces, write a test that parses the pin from both files and fails if the values differ; reciprocal “keep in sync” comments do not detect drift [regression-protection-20261105T191454-jay-flowers, regression-protection-20261105T195342-jay-flowers, regression-protection-20261106T200306-jay-flowers]. In unbound-force, this applies to the Makefile’s `PLUGIN_TEST_NPM` and the inline npm pin in the `osv_plugin_transitive` job in `.github/workflows/ci_security.yml` [regression-protection-20261105T195342-jay-flowers, regression-protection-20261106T200306-jay-flowers]. Reuse the repository’s executable canonical-to-mirror checks, such as its embedded-asset comparisons and provenance-to-manifest cross-checks [regression-protection-20261105T195342-jay-flowers, regression-protection-20261106T200306-jay-flowers].

Derive each parity expectation from the canonical pin rather than a test-owned version literal: two copies can agree with each other and their test while all three lag behind the canonical value [regression-protection-20261107T190359-jay-flowers, test-quality-20261110T195038-jay-flowers]. In PR #957, `TestRemediationConstants_CarryNpm11EscapeHatch` asserted the literal `npx -y npm@11.6.2`, so the four remediation constants could stay stale through an update that kept the file-derived Makefile, workflow, and documentation checks green; derive the remediation expectation from `PLUGIN_TEST_NPM` instead [regression-protection-20261107T190359-jay-flowers]. For the plugin-package security override, comparing the manifest to its scaffold mirror and checking the manifest and provenance fixture against separate literals leaves the manifest-to-provenance link untested [test-quality-20261110T195038-jay-flowers]. Cross-check provenance records against the manifest pins they claim to verify, as the packages loop in `TestPluginPackageInputs_ApprovedMaintenanceProvenance` does, so a green suite cannot bless provenance for a version the manifest no longer pins [test-quality-20261110T195038-jay-flowers].

Document deliberate exclusions at the guard itself, where maintainers can distinguish them from missed coverage [regression-protection-20261107T190454-jay-flowers]. `TestOsvRecipeDoc_PinsMatchCanonicalJob` checks the npm-runner, `GOTOOLCHAIN`, and osv-scanner pins in `docs/osv-transitive-scan.md` against `ci_security.yml`; its comment should also explain that the recipe's three SHA-pinned action references are excluded because readers are told to resolve their own trusted SHAs [regression-protection-20261107T190454-jay-flowers].

## Pin cross-component timing budgets

A cross-component timing invariant is only as well protected as its least-tested constant: checking a value in prose verifies what the documentation says, not what another component does, and a generous fake-timer advance can miss a deadline that fires too early [regression-protection-20261218T194846-jay-flowers]. The fix for issue #1577 set the `/uf.finale` delegation wall clock to 1,500,000 ms in command prose and pinned that text with a Go contract test, but neither timing value it depended on was tested in the direction that could break the budget [regression-protection-20261218T194846-jay-flowers].

The `uf_finale_ci_poll` watch defaults through `args.timeoutMinutes ?? 15`, not a Zod default; tests that supplied `timeoutMinutes` used an explicit 1, leaving the required default path untested [regression-protection-20261218T194846-jay-flowers]. The `IDLE_DEFERRAL_CAP_MS` tests referenced the symbol and advanced fake timers by 900_000 ms, which checked only an upper bound [regression-protection-20261218T194846-jay-flowers]. Raising the watch default or lowering the cap toward its spec-permitted 300_000 ms floor could leave all suites green while the unattended finale failed during the CI watch with `kind: idle` [regression-protection-20261218T194846-jay-flowers].

Pin each timing value in its owning suite and document the inequalities: `idle_timeout` plus the cap must exceed the default watch, and the wall clock must exceed the watch plus the step margin [regression-protection-20261218T194846-jay-flowers]. Alternatively, enforce the budget in the tool by clamping its wait to the remaining delegation time and returning a resumable failure envelope, following DE-005/DE-006 [regression-protection-20261218T194846-jay-flowers].

When raising or lowering a task or fixture timeout, grep the repository for every statement of the duration range it defines, not just the config file and the CI job that enforces it [ci-cd-20261222T222501-jay-flowers]. Treat duration figures in suite READMEs, quickstarts, and research notes as downstream consumers of the timeout constant [ci-cd-20261222T222501-jay-flowers]. The `eval-council-timeout` change raised `timeout_seconds` from 5400 to 9000 and updated the CHANGELOG, the workflow comment, and the spec 037 contract, but `.eval/council/README.md` still said “each takes 30 to 90 minutes,” the range defined by the old timeout [ci-cd-20261222T222501-jay-flowers].

## Re-audit coverage at final head

Re-run the enumeration grep after the last commit in a fix series, and support any claim that a surface is the *only* unguarded copy with a same-day grep against head [regression-protection-20261107T195709-jay-flowers]. In PR #957, closing commit `32681e4d` added an `osv_plugin_transitive` job in `ci_scheduled.yml` with `npx -y npm@11.6.2`, `GOTOOLCHAIN=go1.27.0`, and `osv-scanner@v2.7.0`, but only prose sync comments; the parity tests read `ci_security.yml` only, so the earlier audit missed the new surface [regression-protection-20261107T195709-jay-flowers]. If a late commit adds another copy of a governed constant, extend the parity guard to cover it or amend the retrospective before merge so it does not overstate coverage [regression-protection-20261107T195709-jay-flowers].

Before landing a parity guard, grep the pinned value repository-wide and cover every occurrence the change touched or record why it is excluded; don't limit the inventory to the sites named in the original review feedback [regression-protection-20261107T184058-jay-flowers]. In PR #957, the batch that added `TestPluginTestNpmPin_TwinsCISecurityPin` for the Makefile and `ci_security.yml` also propagated `npm@11.6.2` into four scaffold and doctor remediation constants, three occurrences in `docs/osv-transitive-scan.md`, and the SC-FR-004 delta scenario, none covered by that batch's tests [regression-protection-20261107T184058-jay-flowers].

## Test the behavior users receive

For spec-mandated content preservation, test the composed `Run()` path as well as the merge helper [regression-protection-20261107T165626-jay-flowers]. In PR #957, SC-FR-003's foreign-lock behavior had `TestSCFR003_ForeignLockSurvivesRun`, but direct tests of `preservePluginDevDependencies` could not catch a dropped call, a wrong `relPath` guard, or preservation moved after the `bytes.Equal` skip comparison [regression-protection-20261107T165626-jay-flowers]. Seed the target with an older pin and user-owned devDependencies so the merged result differs, then assert both that the dependencies survive and that the file reports `Updated`; a byte-identical seed exercises only the skip path [regression-protection-20261107T165626-jay-flowers].

When a spec requires removing content from a scaffolded template, add an automated assertion that the removed text's identifying substring is absent; a one-time grep does not prevent it from returning [regression-protection-20261219T233815-jay-flowers]. In `scaffold_test.go`, `TestEmbeddedAssets_MatchSource` skips `specify/` assets because the embedded starter constitution is its own source of truth, and Warn-only doctor advisories scan only deployed copies, so neither guards the embedded template against reintroducing the text [regression-protection-20261219T233815-jay-flowers]. Follow `TestScaffoldOutput`, which checks that the deployed constitution has a version marker but no `[PLACEHOLDER]`, or the `specs/025` test `TestScaffoldOutput_NoOldPathReferences`, which fails if any scaffold asset contains a removed path pattern [regression-protection-20261219T233815-jay-flowers]. In unbound-force/unbound-force #1618, the remove-website-rule-from-constitution change had nine dedicated doctor tests covering all six DR-FR-001 scenarios, but no automated test covered the headline template deletion against its SC-FR-001 scenarios [regression-protection-20261219T233815-jay-flowers].

When the fix is user-facing guidance, assert the corrected fragment on every surface that ships it and keep duplicated strings in sync with a parity test or a shared internal package [regression-protection-20261107T184103-jay-flowers]. In PR #957, the scaffold constants `pluginRuntimeRemediation` and `pluginInstallRemediation` and their doctor twins gained the `npx -y npm@11.6.2` escape hatch, but the existing failure-path test checked only an install-command fragment that was also present in the old guidance, and no test checked the D2 twin requirement [regression-protection-20261107T184103-jay-flowers]. When a spec scenario requires particular guidance, add an acceptance test named for that scenario, as for the escape-hatch clause in SC-FR-004 [regression-protection-20261107T184103-jay-flowers].

## Make guards fail closed

Reject `if producer | grep -q pattern; then` under `set -o pipefail`: once `grep -q` finds a match and exits, a producer still writing a large input, such as a PR body, can hit SIGPIPE and return 141, which the condition treats as “no match” [github-actions-guards-20261217T154439-jay-flowers]. Likewise, a bare `if git grep ...; then` treats both status 1 (no match) and statuses greater than 1 (scan errors) as clean [github-actions-guards-20261217T154439-jay-flowers]. Use the capture-then-test pattern: drop `-q` and discard or capture stdout so the scanner consumes the full stream, then handle the match, the documented no-match status, and scanner errors separately, failing the job on errors [github-actions-guards-20261217T154439-jay-flowers]. The design for `openspec/changes/skip-ci-learnings-only-prs` already documented this pattern, but `.github/workflows/name-guard.yml` reintroduced both failure modes in PR #1563 [github-actions-guards-20261217T154439-jay-flowers].

## Give negative scans a positive control

A bespoke regex guard that only checks clean files for the absence of a pattern can stay green even after a regex edit makes it stop matching violations [test-quality-20261110T195006-jay-flowers]. Add table-driven cases for historical offending forms and intended exclusions, or put a violating fixture in `t.TempDir()` and verify that the same scan helper detects it [test-quality-20261110T195006-jay-flowers]. The triage-issue-heredoc review (#1011 / PR #1024) exposed this gap in `TestCommandContracts_RejectShellHeredocPayloads`: its match path was never exercised against the clean tree, and instruction-lint had no heredoc rule to back it up [test-quality-20261110T195006-jay-flowers].
