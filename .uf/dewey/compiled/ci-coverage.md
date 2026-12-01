---
tier: draft
compiled_at: 2026-12-01T21:15:50Z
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
topic: ci-coverage
synthesis_model: gpt-6.2-sol
---

# CI Coverage

## Current State (October 2026)

### Scope-based Go coverage gate

- `make check` runs `lint`, `test`, `build`, `coverage-gate`, and `plugin-test`. Both coverage gates are mandatory: Go `coverage-gate` and TypeScript `plugin-test`, which has a 94 percent statement coverage floor.
- `make coverage-gate` runs `cmd/coverage-gate` (logic in `internal/coveragegate`) with the `coverage-gate.json` manifest against `coverage.out`, produced by `go test -race -count=1 -coverprofile`. Tests always run with `-race -count=1`; CI enforces this.
- The gate checks only packages changed in the diff. Each must map to exactly one scope:
  - `helper` (80 percent) covers I/O coordination, health checks, and scaffolding: both `cmd/*` packages and `internal/{scaffold,doctor,artifacts,schemas,config,gateway,homebrew,sandbox,setup}`.
  - The pure scopes (90 percent) are `artifact`, `schema`, `config` (`internal/coveragegate`), `mapping` (`internal/textutil`), and `path`.
- The gate complements, and never weakens, the global 80 percent and 90 percent-internal ratchets in `ci_local.yml`. It fails a changed package that falls below its scope threshold, is missing from the manifest, matches multiple scopes, or has no measured coverage. Every new `internal/` package must be placed in exactly one scope.

### Same-run coverage artifact handoff

- Upload the coverage profile as a named artifact from the producing job on every trigger, including pull requests. This exercises the handoff wiring cheaply on every PR run. Consume it in a downstream job that runs only on pushes to `main` and declares `needs:` on the producer. Keeping both jobs in the same run and on the same commit ensures that the profile’s import paths map to identical source. [ci-integration-20261019T134429-jay-flowers]
- On PRs, the consumer’s `if:` evaluates to false, so the job is skipped, not failed. Pre-flight CI matrices should classify it as an expected skip, not as pending or failed. If an upstream gate fails, the producer never uploads the artifact and the consumer is skipped: a failing build should not produce a quality report. [ci-integration-20261019T134429-jay-flowers]

### CRAP baseline model and cross-platform causality

- CI CRAP regressions are caused by cross-platform coverage divergence, not floating-point precision. IEEE 754 makes the CRAP formula bit-identical on ARM64 and x86_64, but platform-conditional paths produce different coverage inputs. Examples include macOS versus Linux branches, tool availability detected by `LookPath`, and SELinux detection.
- On `main`, `.gaze/baseline.json` is committed manually after local generation with `make crapload-baseline` (`gaze crap --format=json` plus jq path normalization). In CI, `ci_crapload.yml` compares it using the pinned complytime/org-infra `reusable_crapload_analysis.yml` workflow; `make crapload-check` does the local comparison. Because the baseline comes from a developer machine, check for platform differences with the CI runner first when investigating an apparent regression.
- The 0.5 epsilon tolerance and CI-runner baseline regeneration exist only on the unmerged `origin/036-ci-crap-baseline` branch. Neither is on `main`.
- `gaze crap --test-short` defaults to false and is opt-in. Only gaze’s own self-check defaults to `-short`. Short-guarded tests contribute zero coverage when skipped.

### Pre-flight baselining

- The pre-flight skill (`.opencode/skills/pre-flight`) detects CI tools and runs them locally in three modes, each with one unambiguous behavior:
  - `hard-gate` runs all tools, stopping on the first failure. Only `/uf.unleash` phase checkpoints use it.
  - `ci-aware` builds a CI coverage matrix from PR check results, skips CI-verified tools, and runs the rest. `/uf.review-pr` uses it.
  - `soft-gate` runs all tools, classifies failures as branch-caused or pre-existing, and gates only on branch-caused failures. `/uf.review-council` uses it, and `/uf.unleash` inherits it through delegation to review-council.
- Soft-gate baselining uses two tiers, only when needed, and records the method. Tier 1 queries the CI API (`gh api .../commits/${DEFAULT_BRANCH}/check-runs`) for fast reuse of CI-computed data. Tier 2 falls back to `git worktree add /tmp/preflight-baseline-${SHORT_SHA} main --detach` when `gh` or CI is unavailable.
- Compare only failing tools against the baseline: passing tools have no branch-caused failure by definition. Unknown classifications conservatively count as branch-caused, avoiding false negatives at the cost of occasional false positives. This matches `/review-pr`.

### Coverage for instruction-only skill changes

- Instruction-only Markdown changes to skills still follow the full spec-review-implement-review pipeline. Constitution Principle IV requires a formally documented coverage strategy even when the change does not call for traditional unit tests. [pre-flight-scope-filter-20260817T195621-jay-flowers]
- Define three tiers of verification: (1) run `TestEmbeddedAssets_MatchSource` to verify that source and scaffold copies are byte-identical; (2) run `make check` for automated CI parity and regression checks; and (3) manually verify behavior against a concrete checklist of items to confirm in the modified file. [pre-flight-scope-filter-20260817T195621-jay-flowers]

### CI parity discipline

- Replicate CI checks locally before marking tasks complete. Derive commands from `.github/workflows/`; make targets alone under-represent what CI checks.
- `make lint` runs `go vet` and `golangci-lint`: it covers Go, not Markdown. MegaLinter (`ci_checks.yml`) covers Go, Actions, Bash, and Gitleaks. Markdownlint is disabled in `.mega-linter.yml`, so a local markdownlint pass is an extra style check, not CI parity.
- Map the changed-file list to workflows rather than relying on the change’s primary language. Manifest changes (`package.json`, `go.mod`) must account for `ci_security.yml` (OSV-Scanner through `reusable_vuln_scan`, plus the plugin transitive throwaway-lock job) and `ci_dependencies.yml` (dependency review). Only `.go` changes need build and coverage-gate checks. PR titles are subject to commitlint.
- Verify the applicable checks against `.mega-linter.yml` and the workflow files before writing the parity note. Account for every CI surface with either a local task or an explicit exclusion and rationale.
- File documentation issues with `gh issue create --body-file <tmpfile>`. Using `--body "$(cat <<'EOF' ...)"` fails with “bad substitution” on backticks.

## History

- **2026-05 (ci-1):** Diagnosed CI CRAP regressions as cross-platform coverage divergence, ruling out floating-point precision because IEEE 754 makes the formula bit-identical across the two architectures. Proposed generating the baseline on the CI runner in a post-merge workflow and adding a 0.5 regression tolerance in a local evaluation job in `ci_crapload.yml`, since complytime/org-infra has no regression-epsilon input. Neither change merged to `main`; both remain on `origin/036-ci-crap-baseline`.
- **2026-06 (pre-flight skill extraction):** Consolidated duplicated CI detection from review-council (workflow-driven) and review-pr (config-file-driven) into the shared skill. This intentionally expanded behavior rather than preserving strict parity: review-council gained detection of tools like yamllint, and review-pr gained detection of CI-only commands like coverage ratchets. The expansion was made explicit so newly discovered tools would not be treated as regressions. Skills distributed via `uf init` need a copy at `internal/scaffold/assets/opencode/skills/<name>/SKILL.md` and an `expectedAssetPaths` entry; `TestEmbeddedAssets_MatchSource` catches drift. `TestRunInit_FreshDir` in `cmd/unbound-force` hardcodes the `uf init` file count, so adding scaffold assets requires updating the count and running the full `make check`, not just the scaffold package tests.
- **2026-07 (soft-gate addition):** Added soft-gate as a third mode rather than extending hard-gate with optional baseline parameters, preserving one unambiguous behavior per mode. `/uf.unleash` inherited soft-gate through delegation to review-council; only its phase checkpoints stayed hard-gate. Introduced the two-tier baseline (CI API first, worktree fallback) and limited comparisons to failing tools.
- **gaze `-short` default flip:** Changed `gaze crap --test-short` from default-on to opt-in (default false); only gaze’s self-check still defaults to `-short`. Skipping short-guarded tests gives them zero coverage, distorting CRAP and coverage measurements.
- **2026-10 (CI parity audits):** The October 14 audit clarified that `make lint` is Go-only and make targets under-represent CI. The October 19 audit required checklists to map changed files to all applicable workflows (`ci_local`, `ci_checks`, and security and dependency workflows for manifest changes), cover or explicitly exclude every CI surface, and verify each surface against `.mega-linter.yml` and the workflow files before adding it to the parity note.
