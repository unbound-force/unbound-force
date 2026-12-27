---
tier: draft
compiled_at: 2026-12-27T23:15:01Z
compiled_by: dewey-distill-auto
sources:
  - ci-1
  - gaze-20261116T182130-jay-flowers
  - gaze-reporter-20261224T184134-jay-flowers
topic: crapload
synthesis_model: gpt-6.2-sol
---

# Crapload

## Current State (October 2026)

CRAPload (Change Risk Anti-Patterns) is gaze's core quality metric. The
August 2026 compile's central premise has flipped, and two proposed fixes
never landed on main.

### Premise correction: `gaze crap` no longer runs `-short`

`--test-short` is opt-in and defaults FALSE for `gaze crap`; only `gaze
self-check` defaults to `-short`. Short()-guarded tests now contribute
coverage to normal CRAPload runs — the August zero-coverage guidance
described the old default.

### Current regression-gating model

- CI delegates CRAP analysis to the pinned `complytime/org-infra`
  `reusable_crapload_analysis.yml` (SHA pinned in `ci_crapload.yml`).
- The reference is a manually committed `.gaze/baseline.json`,
  regenerated via `make crapload-baseline`.
- `make crapload-check` compares current vs baseline with a strict `>`
  (`bc -l`); new functions get a separate threshold.

### Never-merged proposals (do not cite as current)

The epsilon-0.5 comparison tolerance and CI-runner baseline regeneration
exist only on unmerged `origin/036-ci-crap-baseline`; main never contained
them. Cross-platform coverage divergence (platform-conditional paths)
remains the documented cause of historical CI CRAP false regressions.

### testing.Short() convention

The proposed "no Short() on sub-1s tests" pack rule was never adopted. The
landed rule is go.md TC-011: guard slow tests (subprocess execution,
full-module analysis) with `testing.Short()` — guards only for genuinely
slow tests.

### Verified code-anchored guidance (still TRUE)

- Cross-package deduplication: `goprovider.LoadTestPackage` is exported,
  validates `pkg.Errors`, and is reused by aireport; consolidation fixed
  a latent bug (aireport's copy lacked validation).
- DI for heavy-I/O orchestrators: `contractCoverageDeps` carries 4
  injectable fields including `buildCoverageMapFn` and `aiMapperFn`.
  Inject ALL data-producing internal helpers. Gotcha: Go disallows two
  variadic params — absorb `aiMapperFn` into the deps struct.
- AST testing: `parseAndTypeCheck` with `Importer:nil` tests AST-walking
  functions without full type resolution.
- Bubble Tea: `Update` tests as a pure function — execute the returned
  `cmd()`, then assert on the `msg` type.
- Structural dead branches: `isPointerArgStore`'s `tracesToParam`
  Swiss-Army helper catches all real SSA cases, capping coverage at
  ~50%; fix via structural decomposition.

## Baseline drift and branch review

On 2026-11-16, running `gaze crap --format=text --coverprofile=coverage.out ./...` on branch `quick/fix-triage-issue-step-4-4-recording-inst` failed baseline comparison with “15 regressions, 1 new-function violations.” [gaze-20261116T182130-jay-flowers]
The checkout's tracked `.gaze/baseline.json` was a stale baseline generated in another repository under `/home/maburgha/GIT/ProdSec/uf-unbound-force`; its 523 entries used absolute paths and referenced packages absent from the checkout, including `internal/sprint`, `internal/sync`, `internal/orchestration`, `internal/metrics`, and `internal/impediment`. [gaze-20261116T182130-jay-flowers]

Use `--baseline-root /home/maburgha/GIT/ProdSec/uf-unbound-force` to normalize those absolute paths to module-relative paths without changing the tracked baseline. [gaze-20261116T182130-jay-flowers]
Regenerating the baseline instead would rewrite `.gaze/baseline.json` and dirty the working tree mid-review. [gaze-20261116T182130-jay-flowers]
The comparison still reported main-vs-baseline drift after path normalization. [gaze-20261116T182130-jay-flowers]
A Markdown-only diff with no `.go` changes cannot change Go CRAP scores, so classify regressions in that comparison as pre-existing baseline drift, not branch-caused regressions. [gaze-20261116T182130-jay-flowers]

### CLI fallback for nested reviews

In a nested opencode session at subagent depth 1, the Task tool cannot spawn `gaze-reporter` for review-council Phase 1b Gaze quality analysis; it fails with “Subagent depth limit reached (1).” [gaze-reporter-20261224T184134-jay-flowers]
Use `gaze report ./... --format=markdown` instead to render the full informational report—CRAP summary, top offenders, quadrant distribution, quality, classification, and health—without an external `--ai` adapter. [gaze-reporter-20261224T184134-jay-flowers]
If `coverage.out` already exists, pass `--coverprofile=coverage.out` to skip the internal `go test` run entirely and save minutes. [gaze-reporter-20261224T184134-jay-flowers]

During the 2026-12-24 review of `opsx/review-pr-ci-gaze-report`, the local report covered 608 functions, with an average CRAP score of 5.8 and a CRAPload of 28. [gaze-reporter-20261224T184134-jay-flowers]
The report served as an informational baseline for the review: the diff's TypeScript and test-file changes left all top CRAP offenders (`Run`, `merge`, and `configureOpencodeJSON`) untouched, and all were pre-existing. [gaze-reporter-20261224T184134-jay-flowers]

## History

- 11 gaze crapload learnings (yvonne-devlin); the August compile's
  history line said 9 — its own intro already said 11.
- Point-in-time metrics from the Short()-guard discovery (historical
  data, not current measurements):
  - `ResolvePackagePaths`: CRAPload 81.6 → 10.1 after removing 12 lines
    of Short() guards (sub-second `packages.NeedName` mode).
  - `packages.Load`: 38 → 32 with DI — genuinely slow filesystem I/O
    where injection, not guard removal, applies.
  - `BuildContractCoverageFunc`: complexity 22 → 7 via extraction.
  - `matchContainerUnwrap`: 50 → 8; extracted core `traceForwardDataFlow`
    retained 32. Expect 60-70% complexity retention in AST cores.
- unbound-force ci-1: CI CRAP regression analysis; root cause was
  cross-platform coverage divergence, not float precision.
- gaze ci-gate-integrity: `*int` for nil-vs-zero distinction.
