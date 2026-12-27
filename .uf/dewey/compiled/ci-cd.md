---
topic: ci-cd
tier: draft
compiled_at: 2026-12-27T23:12:40Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - ci-cd-20261105T183448-jay-flowers
  - ci-cd-20261105T183457-jay-flowers
  - ci-cd-20261105T195339-jay-flowers
  - ci-cd-20261106T194047-jay-flowers
  - ci-cd-20261106T200302-jay-flowers
  - ci-cd-20261107T161048-jay-flowers
  - ci-cd-20261113T220813-jay-flowers
  - ci-cd-20261207T172027-jay-flowers
  - ci-cd-20261207T172028-jay-flowers
  - ci-cd-20261217T165248-jay-flowers
  - ci-scripts-20261208T133532-jay-flowers
  - issue-triage-20261102T005717-jay-flowers
  - review-dispatch-20261216T185436-jay-flowers
  - ci-cd-20261222T222502-jay-flowers
  - ci-cd-20261223T182350-jay-flowers
  - ci-cd-20261224T044130-jay-flowers
  - ci-cd-20261225T043946-jay-flowers
  - ci-supply-chain-20261226T173207-jay-flowers
---

# ci-cd

## Preserve scan coverage when removing a lockfile

Before deleting a tracked lockfile, inventory every consumer and its trigger cadence, including pull-request checks, push checks, and daily scans for vulnerabilities disclosed after merge [ci-cd-20261105T195339-jay-flowers, ci-cd-20261106T200302-jay-flowers]. Preserve both the dependency coverage and the detection cadence of the controls being replaced: a scan that generates a throwaway lockfile on push or pull request can restore transitive coverage during those runs, but it cannot catch a later disclosure until another event triggers it [ci-cd-20261105T195339-jay-flowers, ci-cd-20261106T200302-jay-flowers]. If a daily scanner and Dependabot provided time-based detection for the locked tree, run the compensating scan on the daily schedule as well [ci-cd-20261105T195339-jay-flowers].

In unbound-force PR #957, removing the tracked `.opencode/package-lock.json` left the daily scan in `ci_scheduled.yml` without npm transitive coverage because the throwaway-lock OSV job ran only on `push` and `pull_request` [ci-cd-20261106T200302-jay-flowers]. A scan of direct dependencies in `package.json` cannot recover that coverage: it misses override-pinned transitive dependencies such as `toml` and `uuid`, as well as nested copies forced by overrides [ci-cd-20261106T200302-jay-flowers].

Scaffolds ship manifests and plugin sources, not the maintainer repository’s workflow jobs, so downstream repositories do not inherit a compensating scan [ci-cd-20261107T161048-jay-flowers]. Include a copyable recipe in the rollout guidance with the pinned npm version, the `--package-lock-only` command for generating a throwaway lockfile, and the scanner invocation; asking consumers to review the lost coverage is not enough [ci-cd-20261107T161048-jay-flowers].

## Keep findings and tool versions reproducible

Use the scan’s exit code to gate CI, but also publish its findings as SARIF to the Security tab so they remain available for triage and historical queries after run logs expire [ci-cd-20261105T183448-jay-flowers]. Configure `osv-scanner` to emit SARIF, grant `security-events: write`, and use a SHA-pinned `upload-sarif` step [ci-cd-20261105T183448-jay-flowers].

When the Makefile already pins a tool version, route CI through a Make target that uses the pin rather than duplicating it in the workflow [ci-cd-20261105T183457-jay-flowers]. For example, have the scan in `ci_security.yml` use a target backed by `PLUGIN_TEST_NPM ?= npx -y npm@11.6.2` so throwaway lockfiles do not keep using an older npm after the Makefile pin changes [ci-cd-20261105T183457-jay-flowers]. If duplication is unavoidable, add a cross-reference in both files naming the corresponding pin; a coordination note in a design doc can drift without anyone noticing [ci-cd-20261105T183457-jay-flowers].

Using `actions/setup-go` with `go-version-file` sets `GOTOOLCHAIN=local`, so a later `go install tool@vX` can fail with a toolchain-resolution error that does not identify the setting as the cause [ci-cd-20261106T194047-jay-flowers]. For example, a job pinned to Go `1.25.0` cannot install `osv-scanner v2.7.0` with that setting because the scanner requires Go `1.27.0` or newer [ci-cd-20261106T194047-jay-flowers]. Export `GOTOOLCHAIN=auto` in the install step and document the version mismatch beside the export; this lets the bootstrap Go download the required toolchain with authentication against the Go checksum database [ci-cd-20261106T194047-jay-flowers]. This fix was verified for `osv_plugin_transitive` in `ci_security.yml` in commit `24df5a68` [ci-cd-20261106T194047-jay-flowers].

## Triage npm pinning alerts against the job’s purpose

For a Scorecards “npmCommand not pinned by hash” alert on a verify-and-compare job, check what the required gate actually permits: `opts.checkStrict` in `internal/scaffold/shipped_generate.go` rejects an installed tool that does not match the manifest pair, and `make check-shipped` byte-compares freshly generated stock files against committed files anchored by per-file `sha256` digests [ci-supply-chain-20261226T173207-jay-flowers]. Output-changing tampering fails the required gate rather than changing a shipped artifact; a tool that passes the comparison has reproduced the committed files exactly [ci-supply-chain-20261226T173207-jay-flowers]. Together with exact-version npm installs, npm’s registry-integrity verification under Constitution V’s package-manager carve-out, and `--ignore-scripts`, these controls support an AUTHOR-DECIDES/LOW triage [ci-supply-chain-20261226T173207-jay-flowers].

The remaining exposure is compromise of the registry or its package metadata (the packument) [ci-supply-chain-20261226T173207-jay-flowers]. If maintainers opt to address it, record tarball digests in the manifest and verify them at every install surface, including the CI job and the npm install in `uf setup` [ci-supply-chain-20261226T173207-jay-flowers]. This makes installation content-verified, not content-anchored: npm has no native digest-addressed install syntax, so fetch the tarball with `npm pack`, verify its digest, and install the verified tarball [ci-supply-chain-20261226T173207-jay-flowers].

Code scanning flags only new diff lines, so compare the alert with the behavior the change replaced, not just with the scanner’s ideal [ci-supply-chain-20261226T173207-jay-flowers]. The same PR that drew the alert improved pinning by moving `uf setup`’s `@fission-ai/openspec` install from `@latest` to a manifest-pinned exact version [ci-supply-chain-20261226T173207-jay-flowers].

## Make shell guards fail closed

With `set -o pipefail`, a pipeline returns the rightmost nonzero status, so `|| rc=$?` can mistake a fatal producer error for a clean search when the consumer exits 1 for “no match” [ci-cd-20261217T165248-jay-flowers]. In unbound-force PR #1585, the `git ls-files | grep` leg of the name guard could hide a fatal `git ls-files` exit of 128, while the plain `git grep` leg distinguished search errors from clean results [ci-cd-20261217T165248-jay-flowers].

Capture the two statuses separately: collect the producer’s output with command substitution and fail on a nonzero producer status before searching, or read `${PIPESTATUS[@]}` immediately after the pipeline [ci-cd-20261217T165248-jay-flowers]. Any intervening command, including the `|| rc=$?` assignment, resets `${PIPESTATUS[@]}` [ci-cd-20261217T165248-jay-flowers].

## Diagnose PR-text guard failures separately from the diff

Dependabot copies upstream commit subjects verbatim into bump PR bodies, so a forbidden name can trip the PR-text leg of the Name guard even when the base branch, tracked files, file paths, and code diff are clean [ci-cd-20261224T044130-jay-flowers, ci-cd-20261225T043946-jay-flowers]. In the unbound-force and zero-dot-force organizations, this can happen when an upstream subject contains the automated dispatcher’s name [ci-cd-20261224T044130-jay-flowers]. Have a maintainer paraphrase or remove the offending lines in the PR body; the guard reruns on edit, and no code change is needed [ci-cd-20261224T044130-jay-flowers, ci-cd-20261225T043946-jay-flowers]. Avoid Dependabot rebase, recreate, or squash commands afterward because they regenerate the body and re-trigger the guard [ci-cd-20261225T043946-jay-flowers]. Reviewer and automation prose should also paraphrase rather than quote the offending subject [ci-cd-20261224T044130-jay-flowers].

## Parse secret-backed configuration without logging it

OpenCode accepts JSONC with comments and trailing commas, and the `OPENCODE_CONFIG_CONTENT` organization secret uses that format, which `jq` rejects [ci-scripts-20261208T133532-jay-flowers]. Normalize it with `Bun.JSONC.parse` before passing it to `jq`; `ci_eval.yml` already sets up Bun before the extraction step [ci-scripts-20261208T133532-jay-flowers]. Redirect the parser’s stderr to `/dev/null` because Bun’s parse errors quote the offending input and can expose the secret [ci-scripts-20261208T133532-jay-flowers].

Use offline tests with fake keys to verify that no error path echoes the config text, and wire the suite into `make eval-scenarios` so CI runs it [ci-scripts-20261208T133532-jay-flowers]. PR #1430 provides a precedent in `.eval/lib/key-from-opencode-config.sh` and `.eval/lib/key-from-opencode-config.test.sh` [ci-scripts-20261208T133532-jay-flowers].

## Leave headroom in nightly evals

Set the job timeout above the fixture or task timeout plus enough time for cold-cache setup, summary generation, and artifact upload [ci-cd-20261113T220813-jay-flowers]. Give the fixture itself room for runtime variance: a 90-minute cap against an observed 89-minute maximum can turn ordinary model slowness into a red run that looks like a regression [ci-cd-20261113T220813-jay-flowers]. If the fixture cap meets or exceeds the job cap, the outer timeout can kill the job before it writes the summary or uploads artifacts [ci-cd-20261113T220813-jay-flowers].

Enforce exact cross-file timeout requirements in the offline validator that `make eval-scenarios` and CI already run [ci-cd-20261222T222502-jay-flowers]. The `eval-council-timeout` delta requires `timeout_seconds` to be 9000 in every `.eval/council` scenario’s `task.yaml` and `timeout-minutes` to be 180 in `ci_eval_council.yml`, but `.eval/check-scenarios.sh` did not read `timeout_seconds` [ci-cd-20261222T222502-jay-flowers]. Without that assertion, a scenario can silently revert to the old 5400-second cap or consume the job’s upload margin; the latter may only show up after three runner-hours as a job killed before artifact upload and excluded from the score report [ci-cd-20261222T222502-jay-flowers].

When an OpenSpec archive syncs a change’s delta into the live spec, rerun the sweep for prose that cites the affected values, not just paths that reference the old spec [ci-cd-20261223T182350-jay-flowers]. Archiving `eval-council-timeout` fixed the comment in `ci_eval_council.yml` and the spec link in `CHANGELOG`, but `.eval/council/README.md` still said “each takes 30 to 90 minutes” after the 9000-second (150-minute) limit became canonical [ci-cd-20261223T182350-jay-flowers]. Identify which fixture family each duration describes before editing: the council-exercising fixtures under `.eval/fixtures/` run via `make eval` and still use `timeout_seconds` of 5400, so the 90-minute references in `AGENTS.md` and the Makefile remain correct; the scored scenarios under `.eval/council/` use 9000 seconds [ci-cd-20261223T182350-jay-flowers].

## Verify additive CI gates during migrations

When triaging CI-verification issues in a phased migration, check for machine-verifiable outcomes such as both runtime legs passing on main and a plugin regression under either runtime failing CI [issue-triage-20261102T005717-jay-flowers]. Verify that the legacy runtime leg stays green so the new gate adds coverage rather than weakening it, and that governance-controlled CI changes are explicitly routed through spec approval under the Behavioral Rules [issue-triage-20261102T005717-jay-flowers]. Check the issue’s references against the repository: in issue #800, both the `ci_local.yml:108` reference for the `opencode-config` secret and the `make plugin-test` target checked out [issue-triage-20261102T005717-jay-flowers].

Before ruling out duplication, confirm that the umbrella’s phase tracking lists CI verification separately from its manual-validation sibling [issue-triage-20261102T005717-jay-flowers]. In umbrella #797 Phase 1, issue #800 adds continuous verification for the OpenCode v2 CI leg alongside manual-validation issue #714, turning a point-in-time dual-compatibility claim into enforced regression protection under Constitution Principle III [issue-triage-20261102T005717-jay-flowers].

## Test policy-driven defaults at the tool boundary

When an omitted planner input starts inheriting a policy default, revisit every fixture that omits it: review-dispatch’s `augment` now follows the matrix’s `risk_augmentation.enabled` [review-dispatch-20261216T185436-jay-flowers]. The `profileDiff` heuristic treats `.github/workflows/`, `cmd/`, `internal/`, and paths matching `secret|token|key` as security-sensitive, so `plugin-integration` and golden `PLAN_SITES` fixtures using those paths began planning risk-augmentation runs without any fixture changes; their assertions still passed because they did not check run counts [review-dispatch-20261216T185436-jay-flowers].

Pin the input explicitly in tests that assert exact run inventories, as the scope-selection test does with `augment: false` [review-dispatch-20261216T185436-jay-flowers]. Pair absence assertions with a `status==='ready'` check so a failed plan cannot make them pass vacuously [review-dispatch-20261216T185436-jay-flowers]. Test the registered tool’s argument schema separately: direct calls to the exported planner bypass it, so restoring `.default(false)` in the schema can undo the policy-driven behavior while the rest of the suite stays green [review-dispatch-20261216T185436-jay-flowers].

## Make scheduled automation observable

GitHub automatically disables `schedule:` workflows after 60 days of repository inactivity, without a failed run appearing in the Actions tab [ci-cd-20261207T172027-jay-flowers]. Document how to re-enable unattended workflows, or pair the schedule with a `workflow_dispatch` fallback and a liveness cue so missed runs do not go unnoticed [ci-cd-20261207T172027-jay-flowers].

Selecting only the first open issue with a given label does not enforce an “at most one open issue” invariant; it silently ignores duplicates [ci-cd-20261207T172028-jay-flowers]. Count all matching open issues and emit a `::warning::` or fail the run when more than one exists [ci-cd-20261207T172028-jay-flowers].
