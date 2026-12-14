---
tier: draft
compiled_at: 2026-12-14T09:21:25Z
compiled_by: dewey-distill-auto
sources:
  - ci-1
  - pre-flight-skill-20260623T123057-yvonne-devlin
  - pre-flight-skill-20260623T123105-yvonne-devlin
  - pre-flight-skill-20260623T130130-yvonne-devlin
  - ci-causality-soft-gate-20260701T100619-yvonne-devlin
  - ci-causality-soft-gate-20260701T100625-yvonne-devlin
  - ci-parity-20261014T123137-jay-flowers
  - gh-cli-20261015T234427-jay-flowers
  - ci-parity-20261019T022441-jay-flowers
  - ci-parity-20261019T111110-jay-flowers
  - ci-integration-20261019T134429-jay-flowers
  - pre-flight-scope-filter-20260817T195621-jay-flowers
  - ci-20261110T202838-jay-flowers
  - ci-20261124T192959-jay-flowers
  - ci-20261128T005052-jay-flowers
  - ci-20261128T174514-jay-flowers
  - ci-cd-20261105T191453-jay-flowers
  - ci-cd-20261106T194035-jay-flowers
  - ci-cd-20261107T172215-jay-flowers
  - ci-cd-20261107T173333-jay-flowers
  - ci-cd-20261107T180007-jay-flowers
  - ci-cd-20261107T195705-jay-flowers
  - ci-cd-20261113T223136-jay-flowers
  - ci-cd-20261128T005100-jay-flowers
  - ci-documentation-20261113T223132-jay-flowers
  - ci-skip-learnings-only-prs-20261124T193005-jay-flowers
  - ci-verification-20261109T135508-jay-flowers
  - ci-workflow-20261206T231342-jay-flowers
  - coverage-gate-20261113T223135-jay-flowers
  - coverage-gate-20261116T022412-jay-flowers
  - coverage-strategy-20261207T002448-jay-flowers
  - instruction-lint-20261211T210612-jay-flowers
  - instruction-quality-20261116T110420-jay-flowers
  - instruction-quality-20261208T133534-jay-flowers
  - instruction-quality-20261211T192935-jay-flowers
  - local-ci-parity-20261115T204749-jay-flowers
topic: ci-coverage
synthesis_model: gpt-6.2-sol
---

# CI Coverage

## Current State (October 2026)

### Scope-based Go coverage gate

- `make check` = `lint` + `test` + `build` + `coverage-gate` + `plugin-test`; both gates mandatory — Go 
  `coverage-gate` AND TypeScript `plugin-test` (94 percent statements floor).
- `make coverage-gate` runs `cmd/coverage-gate` (logic in `internal/coveragegate`) with the `coverage-gate.json` 
  manifest against `coverage.out`, produced by `go test -race -count=1 -coverprofile` — tests always run `-race 
  -count=1`; CI enforces this.
- It checks ONLY packages changed in the diff, each mapped to exactly one scope with its own threshold: `helper` (80) 
  — I/O coordination, health checks, scaffolding (both `cmd/*` packages and 
  `internal/{scaffold,doctor,artifacts,schemas,config,gateway,homebrew,sandbox,setup}`);
  pure scopes (90) — `artifact`, `schema`, `config` (`internal/coveragegate`), `mapping` (`internal/textutil`), `path`.
- The gate is additive — it complements, never weakens, the global 80 percent and 90 percent-internal ratchets in 
  `ci_local.yml`. It fails a changed package that is below its scope threshold, missing from the manifest, multiply 
  matched across scopes, or lacking measured coverage. New `internal/` packages MUST be placed in exactly one scope.
- `PackagesFromFiles` mirrors the Go tool’s wildcard exclusions for directory segments starting with `.` or `_` and for `testdata` segments, so a fixture tree such as `.eval/lib/mini-repo/` does not create an unmeasurable changed package [coverage-gate-20261113T223135-jay-flowers]. When adding fixture or generated trees, check both directions: the gate must not demand coverage that `go test ./...` cannot measure, and it must not filter out buildable production packages [coverage-gate-20261113T223135-jay-flowers].
- The local scope gate sees committed changes only: `changedPackages()` uses `git merge-base <base> HEAD` and `git diff --name-only --diff-filter=ACMR <mergebase> HEAD`, so if all changes are uncommitted and `HEAD` equals the base, a zero-package pass is vacuous [coverage-gate-20261116T022412-jay-flowers]. For uncommitted work, use `git diff main --stat` to identify changed packages, map them through `coverage-gate.json`, and compare their measured coverage against the scope thresholds by hand [coverage-gate-20261116T022412-jay-flowers]. A profile written by `go test -coverprofile` can still support this comparison when an unrelated package fails; the profile does not turn that test failure into a pass [coverage-gate-20261116T022412-jay-flowers].

### Same-run artifact handoff for CI quality reports

- Upload the coverage profile as a named artifact in the producing job on every trigger event, including PRs, so each PR run exercises the upload wiring at low cost [ci-integration-20261019T134429-jay-flowers].
- Consume the artifact in a downstream job that runs only on pushes to main and depends on the producing job via `needs:` [ci-integration-20261019T134429-jay-flowers].
- Using the same run and commit ensures the coverage profile's import paths map to identical source [ci-integration-20261019T134429-jay-flowers].
- If an upstream gate step fails, the artifact is not uploaded and the consumer is skipped, so a failing build does not produce a quality report [ci-integration-20261019T134429-jay-flowers].
- When the fixing PR cannot exercise a check because the enabling reusable-workflow version has not landed, record the authoring-time API evidence, how the edited line satisfies the contract, and a post-merge task to check both the result and whether the job produced real output [ci-verification-20261109T135508-jay-flowers]. In PR #972, `ci_checks.yml` still pinned reusable CI v0.8.0 while pinact arrived in v0.9.0, so verification relied on `gh api` tag/SHA and blob-identity checks plus a post-merge check of the push-to-main gaze-ai-report run [ci-verification-20261109T135508-jay-flowers]. A green job that skipped for a missing secret and left an empty report does not establish that the fix ran [ci-verification-20261109T135508-jay-flowers].

### CRAP baseline model & cross-platform causality

- CI CRAP regressions are caused by cross-platform coverage divergence, NOT floating-point precision: IEEE 754 makes 
  the CRAP formula bit-identical on ARM64 and x86_64, but the coverage percentages fed into it differ because 
  platform-conditional code paths (macOS vs Linux branches, `LookPath` tool availability, SELinux detection) exercise 
  different lines per platform.
- Current model (main): a manually committed `.gaze/baseline.json`, generated locally by `make crapload-baseline` 
  (`gaze crap --format=json` plus jq path normalization), compared in CI by `ci_crapload.yml` via the pinned 
  complytime/org-infra `reusable_crapload_analysis.yml` workflow; `make crapload-check` does the local comparison. 
  Since the baseline is dev-machine-generated, platform divergence versus the CI runner is the first suspect for 
  apparent regressions.
- The epsilon tolerance (0.5) and CI-runner baseline regeneration exist ONLY on the unmerged 
  `origin/036-ci-crap-baseline` branch — main has neither.
- `gaze crap --test-short` now defaults to FALSE (opt-in); only gaze's own self-check defaults to `-short`. 
  Short-guarded tests contribute zero coverage when skipped.

### Pre-flight baselining

- The pre-flight skill (`.opencode/skills/pre-flight`) detects CI tools and runs them locally in three modes, one 
  unambiguous behavior each: `hard-gate` — run all, stop on first failure (`/uf.unleash` phase checkpoints only); 
  `ci-aware` — build a CI coverage matrix against PR check results, skip CI-verified tools, run the rest 
  (`/uf.review-pr`); `soft-gate` — run all, classify failures branch-caused vs pre-existing, gate only on branch-caused 
  (`/uf.review-council`; `/uf.unleash` inherits soft-gate for free via delegation to review-council).
- Two-tier baseline (soft-gate, only when needed; method recorded): Tier 1 CI API — `gh api 
  .../commits/${DEFAULT_BRANCH}/check-runs` (fast, reuses CI-computed data); Tier 2 fallback — `git worktree add 
  /tmp/preflight-baseline-${SHORT_SHA} main --detach` for environments without `gh` or CI.
- Only failing tools need baseline comparison — passing tools are not branch-caused by definition. Unknown 
  classifications conservatively count as branch-caused (no false negatives, occasional false positives; matches 
  `/review-pr`).
- On PR events, the push-to-main-only quality-report consumer's `if:` evaluates false, so pre-flight CI matrices should classify it as an expected skip, not a pending or failed check [ci-integration-20261019T134429-jay-flowers].
- Check which tree a council-review child session received before interpreting `instruction-lint --json --base <base_sha> --changed`: on the PR base tree, `delta.files: []` means the comparison was empty, not that the PR’s added lines were clean [instruction-quality-20261116T110420-jay-flowers, instruction-lint-20261211T210612-jay-flowers]. This can happen when CI-aware pre-flight skips the local run and the head commit is unavailable, or when pre-flight ran at head but released its temporary `.uf/review-head/` worktree before reviewer dispatch [instruction-quality-20261116T110420-jay-flowers, instruction-lint-20261211T210612-jay-flowers].
- If head is unavailable, run the wrapper without `--base`/`--changed`, report only findings in instruction files named by the caller’s diff, and map base line anchors through the diff hunks before reporting head locations [instruction-quality-20261116T110420-jay-flowers, instruction-lint-20261211T210612-jay-flowers]. Treat those counts as base measurements and cross-check head evidence from the pre-flight instruction-lint row, the PR’s DE-004 CHANGELOG record, or the diff; use matching base and head whole-repo counts alongside the diff and file-level findings when assessing whether the PR added findings [instruction-quality-20261116T110420-jay-flowers, instruction-lint-20261211T210612-jay-flowers]. The caller-supplied `AGENTS.md` and the session’s always-on copy can be from different revisions; verify unchanged referents against the base tree and reconstruct changed referents from base plus the supplied diff [instruction-lint-20261211T210612-jay-flowers].

### Coverage strategy for instruction-only skill changes

- Instruction-only Markdown changes to skills, such as the pre-flight scope filter addition, still follow the full spec-review-implement-review pipeline [pre-flight-scope-filter-20260817T195621-jay-flowers].
- Constitution Principle IV requires a formally documented coverage strategy even when the change is instruction-only and the strategy differs from that for compiled code [pre-flight-scope-filter-20260817T195621-jay-flowers].
- In place of traditional unit tests, use three tiers: automated scaffold drift detection via `TestEmbeddedAssets_MatchSource` to verify that the source and scaffold copies are byte-identical, automated CI parity via `make check` to catch regressions, and manual behavioral verification using a concrete checklist of what to confirm in the modified file [pre-flight-scope-filter-20260817T195621-jay-flowers].
- For OpenSpec changes, reconcile `tasks.md` with every new artifact actually shipped, including libraries, plugin registration, commands, and scaffold mirrors, and verify constitution alignment against the Coverage Strategy section in `design.md`, not a Testability entry in `proposal.md` [coverage-strategy-20261207T002448-jay-flowers]. In PR 1402, checked-off DE-007 seam-verification tasks covered the planned Go helper at `internal/reviewthreads/resolve.go`, while the shipped `.opencode/lib/review-threads.ts` had no tests [coverage-strategy-20261207T002448-jay-flowers].

### CI parity discipline

- Rule: replicate CI checks locally before marking tasks complete; derive commands from `.github/workflows/` — make 
  targets alone under-represent what CI checks.
- `make lint` is `go vet` + `golangci-lint` — Go-only, no Markdown. MegaLinter (`ci_checks.yml`) covers Go, Actions, 
  Bash, Gitleaks; markdownlint is DISABLED in `.mega-linter.yml` — CI does not lint Markdown here, so a local 
  markdownlint pass is deliberately beyond-CI style consistency, not CI parity.
- Derive parity checklists from the changed-file list mapped to workflows, not the change's primary language: 
  manifest touches (`package.json`, `go.mod`) must cover `ci_security.yml` (OSV-Scanner via
  `reusable_vuln_scan` plus the plugin transitive throwaway-lock job) and `ci_dependencies.yml` (dependency review); only `.go` changes need build/coverage-gate; PR 
  titles face commitlint. Every CI surface appears in the parity note as covered by a local task or explicitly excluded 
  with rationale, verified against `.mega-linter.yml` and the workflow files first.
- Operational: file documentation issues via `gh issue create --body-file <tmpfile>` — `--body "$(cat <<'EOF' ...)"` 
  fails "bad substitution" on backticks.
- For local parity with `ci_local.yml`, run the separate global 80% ratchet using the total from `go tool cover -func=coverage.out` and run `bash council-review-action/test/test-pipeline.sh` after `make check` [local-ci-parity-20261115T204749-jay-flowers]. If the aggregate stops at a lint failure already classified as pre-existing, run `make test build coverage-gate plugin-test` directly and use the resulting `coverage.out` for the ratchet [local-ci-parity-20261115T204749-jay-flowers]. Record why CI-only surfaces are excluded from the local pre-flight set: `ci_crapload.yml` calls an org-infra reusable workflow, `ci_eval.yml` needs `ENMAAS_KEY`, and security and scheduled workflows depend on CI runtime context [local-ci-parity-20261115T204749-jay-flowers].

## PR scope gating and required checks

- Gate expensive jobs with job-level conditions rather than `paths-ignore`, and use an `if: always()` aggregate whose `needs:` includes every gated job to report one stable required status [ci-20261124T192959-jay-flowers, ci-20261128T005052-jay-flowers]. A skipped reusable-workflow caller never reports its nested checks, and skipped matrix jobs can report unexpanded matrix expressions, leaving rules that require those names stuck at “Expected” [ci-20261124T192959-jay-flowers].
- Require each gated job to conclude `success` when scope code is `true` and `skipped` when it is `false`; reject any other scope output or conclusion [ci-20261128T174514-jay-flowers]. The earlier success-or-skipped rule could not distinguish a legitimate narrow-PR skip from an erroneous skip on a code PR [ci-20261124T192959-jay-flowers, ci-20261128T174514-jay-flowers].
- Every workflow that consumes the reusable scope output needs its own fail-closed aggregate, even if that aggregate is not a ruleset-required check: a successful caller can emit no output, causing the bare job condition to skip work and leave the workflow green [ci-cd-20261128T005100-jay-flowers]. The `ci/pr-scope` review found aggregates in `ci_local.yml` and `ci_checks.yml` but not in `ci_crapload.yml` [ci-cd-20261128T005100-jay-flowers].
- Treat the `AGENTS.md` CI Workflow Structure paragraph as part of the contract whenever gated jobs, expressions, or aggregate names change [ci-20261128T005052-jay-flowers]. Verify its claims against the shipped YAML: the scope caller IDs and exact `needs.<job>.outputs.code == 'true'` expressions, the `CI OK` and `Standardized CI OK` names, and the claim that Security and Dependencies stay ungated; also grep the repository for stale references to the retired `detect-learnings-only` mechanism [ci-20261128T005052-jay-flowers].
- Adding a job to a required aggregate makes it part of required CI: update the documented local aggregate (`make check` or a dedicated `make check-*`) and the CI Workflow Structure table in the same change, and state which changes trigger the new check [ci-workflow-20261206T231342-jay-flowers].

## CI recipe parity and rollout

- Use drift tests that parse each enforcement surface and compare version pins, rather than relying on reciprocal keep-in-sync comments between the Makefile and workflow [ci-cd-20261105T191453-jay-flowers]. When a recipe gains another copy, grep for each pinned value and verify that the guards cover every copy; failure messages that name only the original files can reinforce the omission [ci-cd-20261107T195705-jay-flowers].
- When a reusable-workflow refactor would touch a governance-controlled surface outside the change’s scope, compare the duplicated scheduled and push/PR job `steps:` blocks byte for byte, extracting them with line-anchored job boundaries [ci-20261110T202838-jay-flowers]. `TestOsvPluginTransitive_ScheduledStepsMatchCanonical` is the precedent for keeping workflow pins, flags, and action SHAs in lockstep; the copyable recipe document instead gets pins-only parity because target repos rewrite comments and resolve their own action SHAs [ci-20261110T202838-jay-flowers]. In PR #957, the initial guards missed the scheduled copy carrying `npm@11.6.2`, `GOTOOLCHAIN=go1.27.0`, and `osv-scanner@v2.7.0` [ci-cd-20261107T195705-jay-flowers].
- A repo-local compensating workflow does not reach scaffolded targets: when a migration removes a security-observability input such as a tracked lockfile, give targets a copyable replacement recipe before nudging them to remove it [ci-cd-20261107T173333-jay-flowers]. Include exact commands and non-obvious pins for lock generation, the toolchain workaround, and the scanner, plus a pointer to the canonical job [ci-cd-20261107T173333-jay-flowers].
- In PR #957, setup-go v7 set `GOTOOLCHAIN=local` from the repository’s Go 1.25.0 pin, which could not install osv-scanner v2.7.0 because it required Go 1.27.0 or newer [ci-cd-20261106T194035-jay-flowers, ci-cd-20261107T180007-jay-flowers]. A step-scoped `GOTOOLCHAIN=auto` unblocked the install through the Go module proxy with checksum-database verification, satisfying Constitution V and failing closed if the proxy was unreachable [ci-cd-20261106T194035-jay-flowers].

## Workflow and instruction review

- If a spec requires every job to have a timeout, enumerate all job declarations and verify `timeout-minutes` on helpers as well as expensive jobs [ci-cd-20261113T223136-jay-flowers]. In PR #1061, the matrix job in `ci_eval.yml` had a 120-minute timeout, but the `fixtures` helper inherited GitHub’s 360-minute default despite EV-FR-005 [ci-cd-20261113T223136-jay-flowers].
- Define “report-only” wherever it appears in always-on context: for the scheduled evaluation workflow, it means nothing gates on it and it never runs on PRs, not that failed assertions leave jobs green [ci-documentation-20261113T223132-jay-flowers].
- Keep each `AGENTS.md` check’s coverage list and run-trigger sentence in sync: when `make eval-scenarios` gained coverage of `.eval/lib/key-from-opencode-config.sh`, a trigger naming only `.eval/lib/mini-repo/` no longer told contributors when extractor changes required a local run [instruction-quality-20261208T133534-jay-flowers].
- Verify each enumerated workflow trigger against the actual `on:` block; agreement among docs and comments does not prove the list is complete [instruction-quality-20261211T192935-jay-flowers]. In PR 1459, the same partial list appeared in the `AGENTS.md` table, workflow header, CHANGELOG, and `tasks.md`, but did not account for profiles-only or planner-only PRs that matched `ci_eval_council.yml` [instruction-quality-20261211T192935-jay-flowers].

## History

- **2026-05 (ci-1)**: Diagnosed CI CRAP regressions as cross-platform coverage divergence, ruling out float precision 
  (IEEE 754 bit-identical for the CRAP formula). Proposed fixes: generate the baseline ON the CI runner via a 
  post-merge workflow, plus epsilon = 0.5 regression tolerance (a local evaluate job in `ci_crapload.yml`, since 
  complytime/org-infra has no regression-epsilon input). Neither merged to main — they live only on 
  `origin/036-ci-crap-baseline`.
- **2026-06 (pre-flight skill extraction)**: Consolidated duplicated CI-detection logic from review-council 
  (workflow-driven) and review-pr (config-file-driven) into the shared skill — intentional behavioral expansion, not 
  strict parity (each consumer gains the other's detection: review-council finds tools like yamllint; review-pr finds 
  CI-only commands like coverage ratchets), stated explicitly so newly discovered tools are not treated as regressions. 
  Scaffold lessons: skills distributed via `uf init` need an asset copy at 
  `internal/scaffold/assets/opencode/skills/<name>/SKILL.md` plus an `expectedAssetPaths` entry 
  (`TestEmbeddedAssets_MatchSource` enforces drift); `TestRunInit_FreshDir` in `cmd/unbound-force` hardcodes the `uf 
  init` file count — adding scaffold assets bumps it, so run the full `make check`, not just scaffold package tests.
- **2026-07 (soft-gate addition)**: Added soft-gate as a third mode rather than extending hard-gate with optional 
  baseline parameters, preserving one-unambiguous-behavior-per-mode. Consumer inheritance came free via delegation 
  (/unleash to review-council); only /unleash phase checkpoints stayed hard-gate. Introduced the two-tier baseline (CI 
  API first, worktree fallback) with the only-failing-tools optimization.
- **gaze -short default flip**: `gaze crap --test-short` changed from default-on to opt-in (default FALSE); only 
  gaze's self-check still defaults `-short`. Motivated by short-guarded tests contributing zero coverage when skipped, 
  distorting CRAP and coverage measurement.
- **2026-10 (CI parity audits)**: Learnings tightened parity practice: `make lint` is Go-only and make targets 
  under-represent CI (10-14); checklists must map changed files to ALL workflows — ci_local, ci_checks, plus 
  security/dependency for manifest touches — every surface covered or explicitly excluded (10-19); every claimed CI 
  surface verified against `.mega-linter.yml` and workflow files before writing it into a parity note (10-19).
- **2026-11-24 (learnings-only PR gating review)**: Six of seven dispatched reviewers approved with advisories; the failed adversary run’s orphaned finding was excluded, and no code changes followed the verdict [ci-skip-learnings-only-prs-20261124T193005-jay-flowers]. The five accepted LOW findings were duplication of the detection block (mitigated by scenario coverage and byte-identity verification), aggregate logs that omitted failing job names, missing job-level permissions blocks, full-history checkout on pushes that did not diff, and a temporary degradation after merge until the human-owned required-check ruleset swap [ci-skip-learnings-only-prs-20261124T193005-jay-flowers].

## Open Conflicts

- **Prefer an explicit scanner build toolchain pin:** `GOTOOLCHAIN=auto` preserves download integrity but lets a scanner-version bump change the effective Go toolchain without a diff to a toolchain line; prefer an explicit `GOTOOLCHAIN=go<version>` pin or a `go.mod` bump, and when auto is unavoidable, document the minimum beside the pin and re-verify it on every scanner bump [ci-cd-20261107T180007-jay-flowers].
- **Accept a documented, checksum-verified automatic toolchain selection:** A version-pinned `go install module@vX.Y.Z` bounds the toolchain requirement through the reviewed module’s go directive, while an explicit toolchain pin adds a second value to co-bump [ci-cd-20261107T172215-jay-flowers]. Build-toolchain pinning cannot make a scan against a live advisory database reproducible; the scanner pin and scanned input are the useful controls, and LOW feedback on toolchain pinning can remain AUTHOR-DECIDES when the trade-off is recorded inline and in the change’s risk register [ci-cd-20261107T172215-jay-flowers].
