---
topic: scaffold-testing
tier: draft
compiled_at: 2026-12-27T23:35:34Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - scaffold-testing-20261101T220853-jay-flowers
  - scaffold-testing-20261101T220859-jay-flowers
  - scaffold-testing-20261105T191455-jay-flowers
  - scaffold-testing-20261107T161032-jay-flowers
  - acceptance-criteria-review-20260929T223346-jay-flowers
  - determinism-20261214T211845-jay-flowers
  - scaffold-20261106T180900-jay-flowers
  - scaffold-20261107T161031-jay-flowers
  - scaffold-20261115T060900-jay-flowers
  - scaffold-assets-20261125T010401-jay-flowers
  - scaffold-portability-20261106T211236-jay-flowers
  - seam-testing-20261107T202328-jay-flowers
  - test-quality-20261105T203844-jay-flowers
  - test-quality-20261106T194049-jay-flowers
  - scaffold-drift-20261220T002342-jay-flowers
  - delegation-20261219T233607-jay-flowers
  - regression-testing-20261107T172404-jay-flowers
  - test-infrastructure-20261102T011854-jay-flowers
  - test-isolation-20261224T223914-jay-flowers
  - test-isolation-20261225T183459-jay-flowers
  - vitest-coverage-20261220T194000-jay-flowers
---

# scaffold-testing

## Embedded asset paths

In `internal/scaffold` tests, paths passed to `embed.FS` are unrooted, forward-slash `io/fs` keys, not OS filesystem paths [scaffold-testing-20261101T220853-jay-flowers, scaffold-testing-20261101T220859-jay-flowers].
The `filepath.Join` rule in `go.md` (SC-003) applies to OS filesystem paths; using it for embedded asset keys produces backslashes on Windows and breaks lookups [scaffold-testing-20261101T220853-jay-flowers, scaffold-testing-20261101T220859-jay-flowers].
The expression `"opencode/uf/packs/" + key + ".md"` in `TestSCFR009_DeploymentCompletenessGuard` is Windows-safe and follows the same slash-separated convention as `expectedAssetPaths`, the embed directives, and the production `assetContent` seam’s `"assets/" + relPath` [scaffold-testing-20261101T220853-jay-flowers, scaffold-testing-20261101T220859-jay-flowers].
Before flagging path concatenation, verify which filesystem receives the path, and independently recheck prior review advisories rather than carrying them forward from a PR body [scaffold-testing-20261101T220853-jay-flowers, scaffold-testing-20261101T220859-jay-flowers].

## Regression tests for files the scaffold no longer touches

To guard a file the tool should neither read nor overwrite, prewrite realistic foreign content at the target path, run the real entry point through the command-fake seam, and use `bytes.Equal` to assert that the file survives byte for byte [scaffold-testing-20261105T191455-jay-flowers].
This checks preservation rather than merely checking that the command does not crash [scaffold-testing-20261105T191455-jay-flowers].

When a new conditional gates multiple call sites, enumerate them and give each site a fixture and a survival or mutation assertion, including pre-existing sites whose behavior changes [regression-testing-20261107T172404-jay-flowers].
PR 948 put both the previously unconditional `migrateCommandDir` and the new `migrateSkillDir` behind `!opts.Stealth` in scaffold `Run()`, but `TestRun_MigratesLegacySkillDirExceptStealth` initially covered only the skill-directory behavior, leaving the command-directory change untested until maintainer feedback [regression-testing-20261107T172404-jay-flowers].

## Working-directory isolation for init tests

Scaffold sub-tool inits run through `opts.ExecCmd` in the working directory, so passing a `t.TempDir()` as `targetDir` alone does not isolate their writes [test-isolation-20261224T223914-jay-flowers].
Call `t.Chdir(dir)` before `runInit` to isolate those writes and match production, where `uf init` targets the working directory [test-isolation-20261224T223914-jay-flowers, test-isolation-20261225T183459-jay-flowers].
`TestRunInit_RefreshErrorFailsInit` previously scaffolded into a temporary directory but leaked gitignored `.opencode`, `.specify`, `.uf`, and `openspec` directories into `cmd/unbound-force`; it now changes into the temporary directory first, following the fresh-directory and force-flag tests [test-isolation-20261225T183459-jay-flowers].

## Drift tests for intentional asset differences

When an embedded mirror intentionally omits a block from its canonical source, such as `devDependencies`, a generic copy command in the drift-test failure message would restore the omitted block and break the invariant [scaffold-testing-20261107T161032-jay-flowers].
Derive the remediation text for each asset alongside its `expectedEmbedded` transformation so the failure message tells maintainers how to update the mirror without undoing the intended difference [scaffold-testing-20261107T161032-jay-flowers].

For a derived manifest, keep the test-side derivation (`shippedPluginManifest`) and the production refresh step (`preservePluginDevDependencies`) in sync, and give the derivation command rather than a copy command in the drift failure message [scaffold-20261106T180900-jay-flowers].
Add a byte-for-byte round-trip test against the live repository manifest: `preserve(shipped, repo) == repo` catches layout-sensitive byte anchors that can silently fail in either layer [scaffold-20261106T180900-jay-flowers].
For a command-level MUST such as preserving existing `devDependencies` on refresh, also seed that state and drive the command's `Run()` entry point; helper tests cannot protect the deploy-loop guard, the `relPath` match, or the placement before content-diff classification [test-quality-20261106T194049-jay-flowers].
Use `TestSCFR003_ForeignLockSurvivesRun` as the composition-test precedent; the sibling manifest-preservation case had thorough helper tests but no equivalent command-level coverage [test-quality-20261106T194049-jay-flowers].

A lockless `npm install --omit=dev` still resolves `devDependencies`, so stripping them from the shipped manifest protects fresh scaffolds from the npm 10.9.9 Arborist crash on the vitest 5 peer graph, not refreshes that restore the existing block [scaffold-20261107T161031-jay-flowers].
That refresh path reintroduced the crash for previously scaffolded targets and the meta repository even though the version gate and remediation text still presented npm 10 as supported [scaffold-20261107T161031-jay-flowers].
Document which populations a mitigation covers and record failures on the migration path in the design's risk register [scaffold-20261107T161031-jay-flowers].

## Asset drift and inventory coverage

`TestEmbeddedAssets_MatchSource` checks both `.opencode/commands/*.md` and `.opencode/skills/*/SKILL.md`, so after a review-pipeline edit, check the full drift output and sync every listed mirror byte-for-byte, not just the command files [acceptance-criteria-review-20260929T223346-jay-flowers].
The test walks only the embedded side, so a new canonical file with no mirror can pass silently; the missing mirror for `progress-state.ts` passed drift but was caught by the staging test [scaffold-20261115T060900-jay-flowers].
For a new shared lib module, update the staging list in `plugin_activation.go`, the `isToolOwned` and `isDivisorAsset` registrations in `scaffold.go` and their test-table rows, the mirror under `internal/scaffold/assets/opencode/lib/`, the expected-assets “Shared lib modules” block, and `task42CanonicalAssets` in the same change [scaffold-20261115T060900-jay-flowers].
Do not register a shared lib module in `isActivationGatedAsset`, which gates only the plugin index files [scaffold-20261115T060900-jay-flowers].
`TestStageReviewPluginSources_CoversImportedLibModules` checks staging coverage, `TestAssetPaths_MatchExpected` checks the expected deployed inventory, and the create, skip-existing, and force-overwrite count tests derive their counts from `expectedInitiallyDeployedAssetPaths` [scaffold-20261115T060900-jay-flowers].

`TestEmbeddedAssets_MatchSource` in `internal/scaffold/scaffold_test.go` skips `specify/` assets, so each content change to the embedded constitution template at `internal/scaffold/assets/specify/memory/constitution.md` needs a dedicated pin test [scaffold-drift-20261220T002342-jay-flowers].
An assertion that the removed bullet's anchor is absent does not check that the other bullets retain their exact wording and spacing or that no fragments of the removed bullet remain [scaffold-drift-20261220T002342-jay-flowers].
Add positive substring assertions for each surviving bullet lead and the wording and spacing that must remain verbatim, plus negative assertions for fragments such as the removed bold lead, destination reference, and exemption sentence [scaffold-drift-20261220T002342-jay-flowers].
Alternatively, compare the deployed copy byte for byte against the embedded asset, ignoring only the version-marker line [scaffold-drift-20261220T002342-jay-flowers].
Manual verification recorded once per change does not provide lasting regression protection [scaffold-drift-20261220T002342-jay-flowers].

When adding an activation-staged asset, update both the scaffold inventory and drift coverage (`expectedAssetPaths`, `task42CanonicalAssets`, `TestIsToolOwned`, and `TestIsDivisorAsset`) and the environment-dependent “N files processed” range in `cmd/unbound-force/main_test.go`'s `TestRunInit_FreshDir` [scaffold-assets-20261125T010401-jay-flowers].
Update the comment above the CLI assertion too, so it explains the revised count and why activation makes it vary [scaffold-assets-20261125T010401-jay-flowers].
On PR #1206, `opencode/lib/report-recovery.ts` raised the fully activated count from 90 to 91, but the unchanged 86–90 range failed only in fully activated local runs of `go test -race -count=1 ./...`; CI's activation probes produced a lower count [scaffold-assets-20261125T010401-jay-flowers].

## Portability of scaffolded instructions

Canonical instruction files under `.opencode/` and their byte-identical mirrors ship to hero repositories through `uf init`, so avoid deployment-relative references such as “this repository” and do not assume repo-local personas or packs are installed [scaffold-portability-20261106T211236-jay-flowers].
Check `knownNonEmbeddedFiles` in `scaffold_test.go` before referencing repo-local assets; if an instruction must mention a local extension, name the meta repository explicitly and say what deployments without the extension should do [scaffold-portability-20261106T211236-jay-flowers].

For repo-agnostic commands, replace prose directory-existence checks such as “project root contains `internal/scaffold/assets/`” with a tool-returned applicability boolean such as `applyUFOnlyRules`, and have the command defer to that result [determinism-20261214T211845-jay-flowers].
Reuse a context tool such as `uf_finale_pr_context` or the `uf-workflow` envelope where possible, keep one decision-point example per DE-002, and keep the `.opencode/commands/` and `internal/scaffold/assets/` copies byte-identical [determinism-20261214T211845-jay-flowers].
Add the DE-007 three-layer seam task and a negative test in the same increment [determinism-20261214T211845-jay-flowers].

## Production-parser seam tests

A DE-007 write-to-read round-trip test must feed the real file's text in its original format to the production parser, especially when the repository file diverges from the scaffold template [seam-testing-20261107T202328-jay-flowers].
In PR #958, reading `.uf/preflight.yaml` with a separate full YAML parser and sending re-serialized JSON through the production tool left the production parser's handling of the actual repository YAML untested in CI, so unsupported syntax could first surface during review preflight [seam-testing-20261107T202328-jay-flowers].

## Command-contract ordering tests

Presence-only clauses in `internal/scaffold/command_contract_test.go` do not enforce ordering; when order is the contract, run `assertCommandCopies` and then use `strings.Index` on `normalizeCommandText` output for each copy from `loadCommandCopies(..., true)` to check both canonical and mirrored commands [test-quality-20261105T203844-jay-flowers].
For `uf.address-feedback` (#954), assert that Section 1.2.1 precedes the first `**CHECKPOINT**` marker because progress state is keyed to the checked-out branch [test-quality-20261105T203844-jay-flowers].
Use the bold marker itself, not the bare word or the first `get_progress` mention, because both can appear legitimately in earlier resume and progress-tracking prose [test-quality-20261105T203844-jay-flowers].

## Shared plugin test helpers

When extracting a shared test helper under `default.md` CS-004, pair the migration with a structural guard, such as a test that rejects `function withBun` definitions outside `helpers/` or a suite template that imports the shared helper by default [test-infrastructure-20261102T011854-jay-flowers].
In `.opencode/test/`, only 2 of the 7 suites named in issue #769 (`dispatch-status` and `dispatch-review-runs`) migrated to `helpers/bun-runtime.ts`; the other 5 retained local `withBun` definitions, and `read-diff-chunk.test.ts`, which was not in the issue inventory, added another local copy [test-infrastructure-20261102T011854-jay-flowers].
Later extractions of `aggregate-dispatch-fixtures.ts` and `gh-spawn-mock.ts` likewise left older copies to migrate opportunistically [test-infrastructure-20261102T011854-jay-flowers].

## Plugin coverage and local verification

In the `.opencode/` plugin suite, Vitest’s V8 text coverage table omits files at exactly 100% coverage but shows files at 0% in scoped runs, so a new library file missing from the `make plugin-test` table can be fully covered rather than skipped [vitest-coverage-20261220T194000-jay-flowers].
To confirm a file’s coverage, rerun Vitest with `--coverage --coverage.reporter=json-summary --coverage.reportsDirectory=<temp-dir>` and read its entry in `coverage-summary.json`; expect threshold failures on a scoped run because the rest of the suite is at 0% [vitest-coverage-20261220T194000-jay-flowers].
As documented in `AGENTS.md`, a concurrent OpenCode host can write a gitignored `.opencode/package-lock.json` during the run and trip the trailing no-package-lock assertion in `make plugin-test`; remove the stray lock and rerun without touching `node_modules` [vitest-coverage-20261220T194000-jay-flowers].

## Verification after delegated timeouts

When a delegated fix hits a wall-clock timeout and the error envelope reports `child_active` as true with recent progress, inspect the working tree before re-delegating: the child may have finished the edits and timed out during verification [delegation-20261219T233607-jay-flowers].
In the `uf-init-update-divisor-personas` fix loop on 2026-12-19, the 600-second default timeout hit during the final scaffold suite, but the diff already contained both fixes: `t.Run` subtests in `TestSCFR020_DivisorPersonaWalkDispositions` and the new `TestSCFR020_DivisorOnlyRefreshesOutdatedPersona` [delegation-20261219T233607-jay-flowers].
`go vet` passed, and rerunning the targeted SCFR020 tests followed by the full package suite under `-race -count=1` confirmed the fix without another delegation; the full suite took 79 seconds [delegation-20261219T233607-jay-flowers].
