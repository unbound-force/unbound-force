---
topic: error-handling
tier: draft
compiled_at: 2026-12-27T23:15:25Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - error-handling-20261107T160728-jay-flowers
  - error-handling-20261107T180009-jay-flowers
  - error-handling-20261107T195706-jay-flowers
  - error-handling-20261108T224012-jay-flowers
  - error-handling-20261110T212415-jay-flowers
  - determinism-20261115T050732-jay-flowers
  - error-handling-20261107T163859-jay-flowers
  - error-handling-20261107T163903-jay-flowers
  - error-handling-20261107T164841-jay-flowers
  - go-testing-20261214T000508-jay-flowers
  - quickfetch-failed-run-logs-test-sets-tmpdir-t-20261115T005205-jay-flowers
  - seam-testing-20261107T160715-jay-flowers
  - test-infrastructure-20261102T212344-jay-flowers
  - dependency-management-20261107T180030-jay-flowers
---

# error-handling

## Distinguish lint findings from failures to run

A lint wrapper that checks whether dependencies are installed before launching Node catches missing installs, but it does not catch an incompatible Node runtime [error-handling-20261107T160728-jay-flowers]. A Node release that predates TypeScript type stripping can fail to load a `.ts` entry point with `ERR_UNKNOWN_FILE_EXTENSION` and exit 1, making the crash look like lint findings [error-handling-20261107T160728-jay-flowers]. The `engines` field only warns with `EBADENGINE`, and a `requires:` preflight checks whether the executable exists, not whether its version is supported [error-handling-20261107T160728-jay-flowers].

Enforce the version floor in the wrapper by parsing `node --version`, checking it against the declared `engines` range, and exiting 2 with a remediation message that names the required range [error-handling-20261107T160728-jay-flowers]. If the wrapper does not enforce the floor, explicitly list an unsupported Node version as an accepted residual failure alongside corrupted installs and a missing Node binary [error-handling-20261107T160728-jay-flowers].

To verify entry-point compatibility, run the real CLI file as a subprocess on the minimum supported runtime and assert the specific nonzero exit status produced by its error handler [seam-testing-20261107T160715-jay-flowers]. In unbound-force PR #958, `instruction-lint.test.ts` runs `node .opencode/lib/instruction-lint.ts` and expects exit 2 from the `import.meta.main` block’s catch handler; passing on the `engines` floor verifies both that Node can load the TypeScript entry point and that the entry block actually runs [seam-testing-20261107T160715-jay-flowers].

## Make preservation failures visible

When a refresh helper finds user-authored data to preserve but cannot find the structural anchor needed to reinsert it, warn in the refresh output or fail the sub-tool rather than silently returning the shipped file unchanged [error-handling-20261107T180009-jay-flowers]. In unbound-force PR #957, `preservePluginDevDependencies` relied on the `overrides` anchor in the shipped `.opencode/package.json`; if a layout change moved or renamed that anchor, the refresh could silently drop the user's `devDependencies`, leaving a broken `make plugin-test` as the first visible symptom and Git as the only recovery path [error-handling-20261107T180009-jay-flowers]. Test that an anchor miss with data to preserve produces a warning or failure, rather than enshrining the unchanged shipped file as the expected result [error-handling-20261107T180009-jay-flowers].

In the unbound-force stop-shipping-plugin-lock design D2a, `uf init` preserves a target’s existing `devDependencies` on refresh by having `preservePluginDevDependencies` reinsert them in sorted order before `overrides` [dependency-management-20261107T180030-jay-flowers].

## Keep runtime gates and recovery guidance aligned

When a migration replaces a tracked lockfile with lockless installation, revalidate the accepted runtime matrix for every consumer class, including existing targets that retain dependency constraints the fresh scaffold no longer ships [error-handling-20261107T163859-jay-flowers]. In PR #957, fresh scaffolds shipped without `devDependencies`, but `preservePluginDevDependencies` retained the Vitest 5 pair in existing targets; lockless `npm install --omit=dev` still built the dev-dependency ideal tree and crashed on npm 10.9.9, the npm bundled with Node 22 [error-handling-20261107T163859-jay-flowers]. Meanwhile, `uf doctor` accepted npm 10–11, and the shipped remediation recommended npm 10 and told users to retry the same failing command [error-handling-20261107T163903-jay-flowers, error-handling-20261107T164841-jay-flowers]. The working workaround, `npx -y npm@11.6.2`, appeared only in the source repository’s Makefile, CI workflow, and `AGENTS.md`, none of which was deployed to scaffolded targets [error-handling-20261107T163903-jay-flowers, error-handling-20261107T164841-jay-flowers].

In a lockless install, `--omit=dev` skips writing dev dependencies to `node_modules`, not resolving them [dependency-management-20261107T180030-jay-flowers]. When npm 10.9.9’s Arborist builds the lockless Vitest 5 peer graph, it crashes with `Cannot read properties of null (reading 'edgesOut')` [dependency-management-20261107T180030-jay-flowers]. Design D2a keeps `devDependencies` out of scaffolded manifests and has `uf doctor` warn on npm 10 when the target manifest declares them [dependency-management-20261107T180030-jay-flowers]. Repository-side installs pin npm 11 with `PLUGIN_TEST_NPM=npx -y npm@11.6.2` because the repository’s own dev manifest needs the full dependency graph [dependency-management-20261107T180030-jay-flowers].

Treat the accepted runtime range, printed remediation, and supported workaround as one consumer-facing contract: ship the workaround in the recovery and version-gate messages, or exclude the runtime that needs it [error-handling-20261107T163903-jay-flowers]. When a runtime floor or install strategy changes, search the shipped guidance for stale advice and update all affected surfaces in the same change, including the remediation constants in `plugin_activation.go`, the doctor `InstallHints` in `internal/doctor/checks.go`, the risk register, and the `CHANGELOG` rollout guidance [error-handling-20261107T163859-jay-flowers, error-handling-20261107T164841-jay-flowers]. Update any spec scenario that pins the remediation wording, such as `SC-FR-004` for offline install failure, alongside the code [error-handling-20261107T164841-jay-flowers].

## Classify subprocess failures reliably

Prefer a locale-independent probe such as `git rev-parse --is-inside-work-tree` when it can replace matching an English Git diagnostic: Git localizes fatal messages through gettext, so a translated message can turn an expected skip into a reported failure [error-handling-20261107T195706-jay-flowers]. If text matching is necessary, run the child with `LC_ALL=C` so gettext ignores `LANGUAGE`, and anchor the signature to the start of a line, for example with `(?m)^fatal: not a git repository\b` [error-handling-20261110T212415-jay-flowers]. An unanchored substring match can mistake the same phrase embedded in a path for an expected skip [error-handling-20261110T212415-jay-flowers].

When the signature does not match, emit a visible warning and include the raw command output so the cause remains diagnosable [error-handling-20261107T195706-jay-flowers]. Test both cases: a mid-line occurrence must remain a failure and warn, while a genuine signature at the start of a line after preamble output must still trigger the skip [error-handling-20261110T212415-jay-flowers].

When Go code uses `errors.As` to read an exit status from `*exec.ExitError` across an injected `ExecCmd` seam, a fabricated `fmt.Errorf("exit status 128")` takes a different branch because it does not match the type [go-testing-20261214T000508-jay-flowers]. Generate genuine errors with `exec.Command("sh", "-c", "exit N").Run()`, skipping the test if `sh` is unavailable, and exercise both matching and nonmatching exit codes [go-testing-20261214T000508-jay-flowers]. In the doctor test for `SC-FR-019`, only exit 1 used a genuine error; the warning test used a fabricated error, so removing the `ExitCode()==1` guard could make a real Git exit 128 pass without breaking the suite [go-testing-20261214T000508-jay-flowers].

Test timeout and output-limit failures separately when classifying Node `execFile` callback errors [test-infrastructure-20261102T212344-jay-flowers]. In Node 24 and Bun 1.4, an observed timeout error had `error.killed=true`, a set `error.signal`, and a null `error.code`; a `maxBuffer` overflow instead had `error.code='ERR_CHILD_PROCESS_STDIO_MAXBUFFER'` with `killed` and `signal` unset [test-infrastructure-20261102T212344-jay-flowers]. These shapes are not documented as stable, so prefer real-process tests or fakes based on observed errors: a sleep-based timeout test that asserts exit 124 cannot catch an overflow branch incorrectly looking for `ENOBUFS` [test-infrastructure-20261102T212344-jay-flowers].

## Escape untrusted output on error paths

If a CLI promises to escape terminal control characters at every print site, apply that rule to every human-facing write on stdout and stderr, including failures that interpolate subprocess output [error-handling-20261108T224012-jay-flowers]. Route both streams through an escaping writer, or provide an escaping error function alongside `print` so error branches cannot bypass the safeguard [error-handling-20261108T224012-jay-flowers]. In PR #959, the `cannot read base` branches in `instruction-lint.ts` and `tool-inventory.ts` illustrated the gap: they sent subprocess details to stderr without going through the stdout-only escaping helper [error-handling-20261108T224012-jay-flowers].

## Keep recovery validation in sync with tool output

A hand-maintained allowlist in instruction prose can drift from a tool’s enumeration without triggering a failure [determinism-20261115T050732-jay-flowers]. In PR #1087, adding `child_empty_response` to `consolidate_dispatch` also required updating the spill-validation allowlist in `.opencode/commands/uf.review-council.md` and its scaffold mirror; a missed entry would silently discard valid warnings during truncation recovery [determinism-20261115T050732-jay-flowers]. Put validation in a spill-recovery tool that owns the enumeration, or add a seam test or linter check that compares the prose allowlist with the tool’s enumeration [determinism-20261115T050732-jay-flowers].

## Restore unset environment variables in tests

Node coerces an assignment of `undefined` to `process.env` into the literal string `"undefined"` rather than removing the variable [quickfetch-failed-run-logs-test-sets-tmpdir-t-20261115T005205-jay-flowers]. In issue #1051, restoring `process.env.TMPDIR` by assignment when it started unset caused later `os.tmpdir()` calls to return the relative path `"undefined"`, so `fetch_failed_run_logs` wrote files inside the work tree and blocked checkout automation from returning to main [quickfetch-failed-run-logs-test-sets-tmpdir-t-20261115T005205-jay-flowers]. The macOS CI environment already set `TMPDIR`, so it did not exercise the unset case seen on Linux [quickfetch-failed-run-logs-test-sets-tmpdir-t-20261115T005205-jay-flowers]. In test cleanup, assign the saved value only if it was a string; otherwise delete the variable and assert that it is absent again [quickfetch-failed-run-logs-test-sets-tmpdir-t-20261115T005205-jay-flowers].
