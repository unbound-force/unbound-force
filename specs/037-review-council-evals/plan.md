# Implementation Plan: Review Council Evals

**Branch**: `speckit/037-review-council-evals` | **Date**: 2026-12-01 |
**Spec**: [spec.md](spec.md)
**Input**: Feature specification from
`specs/037-review-council-evals/spec.md`

## Summary

Turn the review-recall experiment into a repeatable suite. The
eval driver (`unbound-force/eval-infra`) gains repetitions,
answer-key scoring of complete round
findings, fix-loop measures, variant comparison through profiles,
and a binomial regression rule against a pooled baseline. This
repository moves the experiment's scenarios into
`.eval/council/` with answer keys, grows the defect catalog to at
least 10 defects across six classes, adds an offline scenario
check, and adds a report-only `ci_eval_council.yml` with quick and
full sets.

Research changed one thing the experiment did: the council's
round summary caps findings at 15, and every seeded first round
in `recall-1` was cut. Scoring reads the complete list from each
dispatch's metadata in the trajectory (research R1, amended during
implementation). Recall and false blocks are unchanged; severities
and blocking recall are corrected.

## Technical Context

**Language/Version**: TypeScript on bun (eval-infra driver);
bash and Python 3 standard library for scenario hooks (existing
mini repo convention); Go 1.25 inside the mini repo only
**Primary Dependencies**: existing only: `@opencode-ai/sdk`,
`better-sqlite3`, `yaml` (driver); no new dependency (Principle V)
**Storage**: per-run files under the output tree; `runs.db`
(existing); score reports as CI artifacts; no committed baseline
**Testing**: `bun test` (driver); scenario check script run by
`make eval-scenarios` and in CI; Go tests of the mini repo
**Target Platform**: macOS (local) and GitHub-hosted Ubuntu (CI)
**Project Type**: CLI eval driver plus fixtures and a CI workflow
**Performance Goals**: quick set under 3 hours, full set under
12 hours wall time (SC-006); scoring stored runs in under a
minute for 50 runs
**Constraints**: one opencode server per machine (fixed port);
council runs up to 90 minutes each; report-only results; the
driver pin moves only by maintainer action (R10)
**Scale/Scope**: 4 scenarios at first (2 seeded from the
experiment and the existing `feature-defective`, 1 clean, plus new
seeded scenarios for the missing classes), 1 to 3 variants, 3
reps

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-checked after Phase 1
design (below).*

| Principle | Assessment | Status |
|---|---|---|
| I. Autonomous Collaboration | The suite reads artifacts the council already writes (dispatch artifacts, trajectories) and produces its own self-describing score report with provenance (driver SHA, git SHA, branch, time). No runtime coupling to the council. | PASS |
| II. Composability First | Scoring activates only when a fixture holds an answer key; other eval-infra users see no change. The council does not depend on the suite. | PASS |
| III. Observable Quality | This feature exists to back council quality claims with re-runnable evidence. Score reports are JSON (schema in `contracts/`) plus Markdown. | PASS |
| IV. Testability | Coverage strategy below; scoring is pure over stored files and testable without network or models. | PASS |
| V. Security by Default | No new dependencies. CI inputs validated with explicit patterns and passed through `env:`; least-privilege permissions; actions pinned by SHA; the provider secret handled as `ci_eval.yml` does. Finding text from models is data: patterns run on it, nothing executes it. | PASS |
| VI. Deterministic Execution | All mechanics (matching, aggregation, statistics, round extraction, report rendering) live in the driver with tests; no instruction prose is added to commands or agents. The experiment's scripts are removed. | PASS |
| Gatekeeping Integrity | Variants change reviewer temperature and model only inside eval sessions through profiles; agent files, review limits and severity definitions are untouched. The driver pin bump is a maintainer step (R10). The new workflow is not a required check and changes no existing gate. | PASS |
| Phase Discipline | This phase writes only `specs/037-review-council-evals/`. The plan template's agent-context script, which edits `AGENTS.md`, was not run; the `AGENTS.md` update is an implementation task. | PASS |
| Cross-Repo Documentation | The suite is maintainer tooling (CI-only and eval-only); no user-facing behaviour changes. Exempt; recorded here. | PASS |

**Post-design re-check**: unchanged. The design adds no
dependency, no gate change, and no prose procedure. One tension
is recorded: the weekly full run spends model budget; the cadence
is one cron line and the quick set is the default for manual runs.

## Coverage Strategy

**eval-infra (driver)**, `bun test`, unit unless noted:

- Answer-key loading and schema validation, including invalid
  regexes and `seeded` keys without defects.
- Matcher: file and all-pattern rule, case-insensitivity, one
  finding hitting two defects, highest severity per defect.
- Round extraction from trajectories: each successful depth-0
  dispatch, its findings from metadata, its verdict by correlation
  id.
- Aggregation: recall, blocking recall, union of two runs, cross
  union, false-block rate, identical-across-reps flag, exclusion
  reasons; rates over valid runs only.
- Binomial rule: the worked values in research R5, clamps,
  window pooling; an unchanged 3/3 never flags.
- Loop measures: re-raised and dropped with presence probes;
  incomplete loops after a timeout.
- Golden test (integration): a trimmed copy of `recall-1`
  trajectories (mini repo content only) scored through the
  legacy import must equal the experiment's per-defect counts
  (SC-001).
- Integration: the existing `driver-smoke` fixture with
  `--reps 2` produces two run directories with run records.
- Statement coverage of new modules at or above the driver's
  current level; no existing threshold changes.

**This repository**:

- `make eval-scenarios` (offline, minutes): builds every council
  scenario, runs `gofmt -l`, `go vet` and `go test` in the mini
  repo, validates every answer key against the schema, checks
  presence probes (true on seeded, false on clean), and checks
  every planting step fails when its anchor is missing (one
  mutated-anchor case per scenario). Runs in `ci_local.yml`.
- Existing drift and policy tests unchanged; the mini repo keeps
  satisfying repo rules (FR-021), checked by the scenario build.
- `ci_eval_council.yml`: actionlint in the existing MegaLinter
  job; input validation exercised by a dry-run job on PRs that
  touch the workflow (no model calls).

## Project Structure

### Documentation (this feature)

```text
specs/037-review-council-evals/
├── spec.md
├── plan.md               # this file
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── answer-key.schema.json
│   ├── score-report.schema.json
│   ├── driver-cli.md
│   └── ci-workflow.md
├── checklists/requirements.md
└── tasks.md              # /speckit.tasks
```

### Source Code

eval-infra (separate repository, separate PR):

```text
driver/
├── run-eval.ts           # --reps, --rep-index, collection, probes, run.json
├── answer-key.ts         # load + validate answer keys
├── scoring.ts            # matcher, per-run score, loop measures
├── aggregate.ts          # variant scores, unions, flags
├── compare.ts            # baseline pooling, binomial rule
├── report.ts             # scores.json + report.md
├── score.ts              # `bun run score` entry point
├── schemas/              # answer-key and score-report schemas
└── __tests__/            # unit, golden (trimmed recall-1), smoke
```

This repository:

```text
.eval/
├── council/                         # outside fixtures/, so ci_eval.yml skips it (FR-025)
│   ├── recall-seeded/               # task.yaml, setup.sh, answer-key.yaml, assertions.yaml
│   ├── recall-clean/
│   ├── defective-seeded/            # feature-defective with an answer key
│   └── <new seeded scenarios>/      # stale-instruction, fix-induced, uncovered
├── lib/mini-repo/
│   ├── feature-seeded/              # from the experiment
│   └── <new variants>/
├── profiles/                        # council variants (baseline, reviewers-t07, ...)
├── score.sh                         # wrapper: pinned driver `score`
└── check-scenarios.sh               # offline scenario check
.github/workflows/ci_eval_council.yml
Makefile                             # eval-scenarios target
AGENTS.md, CHANGELOG.md              # documentation gate
```

**Structure Decision**: driver mechanics in eval-infra so other
repositories' evals can use them; scenarios, catalog and the
workflow here, beside the council and its mini repo. The
experiment's `run.sh`, `score.py` and
`set-reviewer-temperature.sh` are not carried over.

## Delivery Order

1. eval-infra PR: P1 scoring (reps, collection, answer keys,
   scoring, report, legacy import, golden test). Release SHA.
2. Maintainer bumps `EVAL_DRIVER_SHA` (R10).
3. This repo: scenarios and answer keys for the experiment and
   `feature-defective`; `make eval-scenarios`; `score.sh`;
   SC-001 re-score recorded in the PR.
4. eval-infra PR: comparison, profiles with `record_agents`,
   loop measures. Pin bump.
5. This repo: `ci_eval_council.yml`, profiles, new scenarios to
   reach SC-005; SC-003 and SC-004 runs recorded.

## Complexity Tracking

No constitution violations to justify.
