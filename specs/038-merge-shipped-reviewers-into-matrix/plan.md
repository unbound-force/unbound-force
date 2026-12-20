# Implementation Plan: Merge Shipped Reviewers into Review Matrix

**Branch**: `038-merge-shipped-reviewers-into-matrix`
**Date**: 2026-04-18 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from
`/specs/038-merge-shipped-reviewers-into-matrix/spec.md`

## Summary

`uf init` must automatically merge missing shipped reviewers
(e.g. `divisor-testing`) into every `advisor[mode]` list of an
existing user-owned `review-matrix.yaml` unless the reviewer
is explicitly `disabled` for that mode. Dispatch must suppress
`disabled` reviewers with reason `disabled` (even under `full`
and over explicit `runs`) and surface every suppression in its
plan output; `doctor` must advise on stale missing-but-not-
disabled state and warn when a security-class reviewer is
disabled; the merge must write atomically so a failed init
leaves the matrix untouched. Docs/comments must direct users
to `disabled` (not removal from `advisor`) while correcting
the misleading `isToolOwned` comment at `scaffold.go` ~line
790. Approach: extend the v3 schema with dual-shape
`disabled`, add a YAML-preserving atomic merge in scaffold,
add disabled filtering in the dispatch planner and a doctor
advisory, and seed an empty `disabled` block in the canonical
template. Both the merge and the doctor check honor one small
named list of superseding pairs (FR-020): `divisor-testing` is
neither re-added to nor flagged missing in a mode that already
lists `divisor-gaze-testing` (#1637).

**Phase discipline**: Spec artifacts were committed before any
implementation on this branch — commit `09334308` (spec, plan,
tasks, contracts) precedes every implementation commit. The
cumulative PR diff bundles spec artifacts and code by design
(one change, one PR); the per-commit history preserves the
specify→implement boundary.

## Technical Context

**Language/Version**: Go 1.25 (module
`github.com/unbound-force/unbound-force`), TypeScript 5+ for
opencode plugins (Node 22 floor: `ini@7.0.0` requires
`^22.22.2`; the scaffold mirror pins `npx -y npm@11.6.2`,
avoiding the npm 10.9.9 Arborist crash)

**Primary Dependencies**: `gopkg.in/yaml.v3` +
`github.com/goccy/go-yaml` (YAML with inline-comment
preservation), `github.com/santhosh-tekuri/jsonschema/v6`
(matrix validation), `github.com/spf13/cobra` (CLI),
`github.com/charmbracelet/log`/`lipgloss` (output),
`@opencode-ai/plugin@1.19.0` + `zod@4.6.6` (review-dispatch
plugin runtime), `vitest@5.0.3` + `@vitest/coverage-v8`
(plugin tests)

**Storage**: Filesystem YAML at `.uf/review-matrix.yaml`
(user-owned, never overwritten by plain init; see the
`isToolOwned` precedent for `uf/review-matrix.yaml` at
scaffold.go lines 780-794) + embedded assets via `embed.FS`
in `internal/scaffold/assets`

**Testing**: Go stdlib `testing` with `t.TempDir()` isolation,
`go test -race -count=1 ./...`, scope-based coverage gate
(`make coverage-gate`), plugin suite `make plugin-test` at the
94% statements floor (`vitest.config.ts`), drift detection
that embedded tool-owned assets match canonical sources,
`make lint-instructions`/`make eval-scenarios`. Coverage
targets: changed Go packages must meet the scope-based
thresholds in `coverage-gate.json` — `internal/scaffold`,
`internal/schemas`, and `internal/doctor` each sit in the
helper scope at an 80% statement threshold, and the plugin
suite keeps its 94% statements floor; the disabled/superseding
helpers, the merge path, and the doctor check assert every
branch and error return through table-driven unit tests
(contract-style coverage), not line coverage alone. Test
classes are labeled: **unit** — disabled/superseding helpers
and validator rejection (T009, T052); **integration** —
scaffold reconciliation and dispatch precedence (T015-T017,
T024-T026); **e2e** — T037 runs `quickstart.md` exercises 1-3
(adoption, opt-out invalid shape, doctor JSON advisory with
`jq`) against a local checkout of this branch as the e2e
target.

**Target Platform**: Linux + macOS CLI single binary; plugin
host requires Node 22+; Podman optional

**Project Type**: Single binary CLI — scaffold pattern
`Options`/`Result`/`Run()`, file ownership via `isToolOwned`,
version markers

**Performance Goals**: `uf init` scaffold reconciliation
<500ms for a typical ~20-file deploy; `disabled` filtering
O(modes × advisors) negligible (<1ms); `uf doctor` full check
set <2s; no new network I/O

**Constraints**: Preserve all existing matrix fields + inline
comments using the existing scaffold YAML path (no
rewrite-only drop); `disabled` optional, backward-compatible
with existing v3 matrices; schema `additionalProperties:false`
closed contract; no new external Go dependencies without
Security-by-Default justification; file perms 0o644/0o755;
`--force` remains explicit replace, `isToolOwned` stays
`false` for `uf/review-matrix.yaml` (user-owned) — correct the
comment only, do not change the predicate; superseding pairs
are one shared named list consulted by the scaffold merge and
doctor, never per-reviewer conditionals (FR-020); new helpers
stay under the repository's CRAP 30 regression gate
(`ci_crapload.yml`) — the merge decomposes into
candidate-selection and write phases to bound complexity

**Mode-list single source**: The review-mode enumeration
(`code`/`spec`/`triage`/`feedback`) exists in three
language-local copies — `ReviewModes` in
`internal/scaffold/review_matrix_disabled.go`, `REVIEW_MODES`
in `.opencode/lib/review-matrix-disabled.ts`, and
`reviewMatrixModeOrder` in `internal/schemas/validate.go`
(private because `internal/schemas` cannot import
`internal/scaffold` without an import cycle). The enumeration
is change-controlled as one logical source: the T052 parity
test fails closed naming any divergent copy, and a new mode
MUST land in all three copies in one change.

**Scale/Scope**: 6 shipped divisor reviewers currently in
template advisor lists, 4 matrix modes
(`code`/`spec`/`triage`/`feedback`), up to 32 entries per
`advisorModes` array, 2 `disabled` shapes (flat list global,
per-mode map), 1 superseding pair (`divisor-testing` ←
`divisor-gaze-testing`, #1637), 20 FRs across
scaffold/dispatch/doctor/schema/docs

**Downstream Impact**: Sibling hero repositories that consume
`review-matrix.yaml` see the v3 `disabled` field as an
additive, backward-compatible schema change — matrices
predating it validate unchanged. Their migration path is
re-running `uf init`, which backfills missing shipped
reviewers into every mode unless the repo lists them under
`disabled` (FR-005/FR-008); the superseding-pair exception
keeps `divisor-testing` out of modes that already list
`divisor-gaze-testing` (FR-020).

**Instruction-text deltas**: The template advisor comment,
the empty `disabled` block, the schema README addition, and
the `scaffold.go` comment correction are instruction-adjacent
text changes; the PR record MUST carry their before/after
line and token counts (DE-004).

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after
Phase 1 design.*

| Principle | Status |
|-----------|--------|
| **I. Autonomous Collaboration** | PASS |
| **II. Composability First** | PASS |
| **III. Observable Quality** | PASS |
| **IV. Testability** | PASS |
| **V. Security by Default** | PASS |
| **VI. Deterministic Execution** | PASS |

- **I**: Matrix remains a self-describing artifact
  (`version`, `profiles`, `advisor`, new `disabled`)
  consumable without a live hero; the doctor advisory is
  artifact-local, no cross-hero runtime coupling.
- **II**: Feature additive: plain `uf init` works standalone;
  dispatch filtering works without doctor; the doctor
  advisory works without dispatch. No mandatory dependency
  between heroes.
- **III**: Schema is a registered contract (`v3.schema.json`),
  the plugin manifest merge precedent for `Result` updated
  reporting is reused, doctor emits a machine-parseable JSON
  path; metrics (doctor advisory count, dispatch skip
  counts) comparable across runs.
- **IV**: Coverage strategy: Go unit tests for merge/YAML
  preserve + schema validation rejection (FR-002/FR-009),
  integration tests for `uf init` file reconciliation
  (t.TempDir), plugin planner tests for `disabled` precedence
  (FR-003/FR-004), failure-path tests for the atomic merge
  (FR-018). No external services.
- **V**: Input validation: `disabled` agentName pattern
  `^divisor-[a-z0-9-]{1,63}$` + enum against the shipped set,
  types validated by JSON Schema; suppression is auditable,
  never silent (FR-015..FR-017); least-privilege file perms
  maintained; no new supply-chain surface.
- **VI**: Mechanical procedures (YAML merge, schema
  validation, planner filtering, doctor scan) executed in
  tools with tests, not prose; no command template prose
  re-reasoning. Prescribed output (init "updated" group,
  doctor suggestion) rendered by tool.

No violations requiring Complexity Tracking justification.

## Project Structure

### Documentation (this feature)

```text
specs/038-merge-shipped-reviewers-into-matrix/
├── plan.md            # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command)
```

### Source Code (repository root)

```text
internal/
├── scaffold/
│   ├── scaffold.go            # comment fix (~790); merge +
│   │                          # atomic write on plain init
│   ├── scaffold_test.go       # preserve + failure-path tests
│   ├── assets/uf/review-matrix.yaml
│   │                          # advisor comment + disabled block
│   └── assets/uf/schemas/review-matrix/
│       └── v3.schema.json     # disabled oneOf; byte-identical
│                              # to registry and .uf copies
├── schemas/
│   └── review-matrix/         # registry schema + samples/ +
│       └── ...                # README.md (mirrored under .uf/)
├── doctor/
│   └── ...                    # advisory + security warning
.opencode/
├── lib/
│   ├── reviewer-manifest.ts   # shipped reviewer truth
│   └── review-matrix-disabled.ts
│                              # isDisabledForMode helper
└── plugins/review-dispatch/   # skip reason disabled, normal
                               # + full mode; summary counts
```

**Structure Decision**: Single project (DEFAULT) — Go CLI with
an embedded TypeScript plugin suite; this feature touches
scaffold (Go), schema (JSON Schema assets), doctor (Go), and
the dispatch planner (TS) within the same repo, no new service
or frontend.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that
> must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| — | — | — |
