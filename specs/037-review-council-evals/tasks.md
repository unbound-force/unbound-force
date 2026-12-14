---
description: "Task list for spec 037, review council evals"
---

# Tasks: Review Council Evals

**Input**: Design documents from `specs/037-review-council-evals/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md,
contracts/, quickstart.md

**Tests**: Included. The plan's Coverage Strategy asks for driver
unit, golden and smoke tests and for an offline scenario check
here.

**Organization**: Tasks are grouped by user story so each story
can be built and checked on its own.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependency on
  an unfinished task)
- **[Story]**: The user story the task serves (US1 to US5)

## Path Conventions

Two repositories (plan.md, Project Structure):

- `eval-infra:` prefixes paths in `unbound-force/eval-infra`
  (driver work, its own branch and PRs).
- Paths without a prefix are in this repository, on
  `speckit/037-review-council-evals`.

Experiment sources referred to below are the uncommitted files in
the `opsx/review-convergence` worktree:
`.eval/experiments/review-recall/` and
`.eval/lib/mini-repo/feature-seeded/`. Stored runs are in
`~/.cache/uf-eval/out/recall-1/`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Branches, schemas and directories both repos need.

- [x] T001 Create branch `037-council-scoring` in eval-infra from `origin/main` (checked at `643b328`) and confirm `bun test` passes there before any change (record the pass count in the PR body) (done: `037-council-scoring` in the eval-infra worktree, 66 tests passing before any change)
- [x] T002 [P] Copy `specs/037-review-council-evals/contracts/answer-key.schema.json` and `score-report.schema.json` to `eval-infra:driver/schemas/` unchanged, keeping their `$id`s
- [x] T003 [P] Create `.eval/council/` with a `README.md` that says what the directory holds, that `ci_eval.yml` does not read it (FR-025), and points to `specs/037-review-council-evals/quickstart.md`
- [x] T004 [P] Copy the experiment's mini repo variant into `.eval/lib/mini-repo/feature-seeded/` (its step directories and `.hook.sh` files) from the `opsx/review-convergence` worktree, unchanged

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Driver run layout and answer-key loading that every
story's scoring reads.

**⚠️ CRITICAL**: No user story work can begin until this phase is
complete.

- [x] T005 Write failing tests for answer-key loading in `eval-infra:driver/__tests__/answer-key.test.ts`: a valid seeded key, a valid clean key, a seeded key with no defects, a clean key with defects, an invalid regex in `file`, `all` and `present.pattern`, a duplicate `id`, an unknown `class` (schema: `answer-key.schema.json`)
- [x] T006 Implement `eval-infra:driver/answer-key.ts`: load `answer-key.yaml` from a fixture directory, validate it against `driver/schemas/answer-key.schema.json`, compile every pattern case-insensitively, return a typed key or a validation error naming the field (T005 passes)
- [x] T007 Write failing tests for repetitions in `eval-infra:driver/__tests__/reps.test.ts`: `--reps 2` produces `OUT/<profile>/<fixture>/rep1/` and `rep2/`; `--reps 1 --rep-index 3` produces only `rep3/`; `--reps 0` and a non-integer are rejected (contracts/driver-cli.md) (done: `parsePositiveInt` tests in `driver/__tests__/score.test.ts`; the rep loop itself was checked by a real two-rep run, rep4 and rep5)
- [x] T008 Add `--reps N` and `--rep-index K` to `eval-infra:driver/run-eval.ts`, writing each rep's `trajectories/` and `assertions.json` under `OUT/<profile>/<fixture>/rep<K>/`; existing invocations without the options keep writing what they wrote before except for the `rep1/` level (T007 passes; existing tests still pass)
- [x] T009 ~~Write failing tests for collection and probes~~ Superseded (research R1, amended): round findings are complete in each `dispatch_review_runs` call's metadata, so nothing is collected. Probe evaluation exists as `evaluateProbes` in `eval-infra:driver/check-key.ts` (tested); recording probes per run moves to T044/T045. Original: in `eval-infra:driver/__tests__/collect.test.ts`: files matching `findings_source.artifacts` are copied to `rep<K>/collected/` before the workdir is removed; each defect's presence probe is evaluated in the workdir and stored; a fixture without `answer-key.yaml` collects nothing and gets no probes
- [x] T010 ~~Implement artifact collection and presence probes~~ Superseded with T009. Original: in `eval-infra:driver/run-eval.ts` (after assertions, before workdir cleanup), using `driver/answer-key.ts` (T009 passes)
- [x] T011 Write `rep<K>/run.json` from `eval-infra:driver/run-eval.ts` with `rep`, `collected`, `probes`, `validity` (`valid` or `excluded:<reason>` for no trajectory, failed validity assertions, no first round; FR-007), cost and duration; add a schema test in `eval-infra:driver/__tests__/run-record.test.ts` (done: validity is decided when scoring, from the stored assertions, rather than written into run.json)

**Checkpoint**: The driver repeats fixtures, collects artifacts and
writes run records. Nothing is scored yet.

---

## Phase 3: User Story 1 - Score a Council Change Against Planted Defects (Priority: P1) 🎯 MVP

**Goal**: The driver scores seeded and clean scenarios from
complete round-one findings, and this repo holds the experiment's
scenarios and `feature-defective` with answer keys (FR-001 to
FR-007, FR-016, FR-017, FR-019 to FR-021).

**Independent Test**: Run `.eval/score.sh` on the imported
`recall-1` runs and get per-defect hit counts, severities,
recall, blocking recall, false-block rate and cost equal to the
experiment's report (SC-001), with no experiment script.

### Tests for User Story 1 ⚠️

- [x] T012 [P] [US1] Write failing matcher tests in `eval-infra:driver/__tests__/scoring.test.ts`: file pattern plus all text patterns over category, description and root cause; case-insensitive; one finding hitting two defects counts both; two findings on one defect count once at the highest severity; a non-matching finding lands in `unmatched` in full; a clean run with any CRITICAL or HIGH is a false block
- [x] T013 [P] [US1] Write failing round-one extraction tests in `eval-infra:driver/__tests__/rounds.test.ts`: round one is the first depth-0 `consolidate_dispatch` call; its findings come from the collected artifact whose correlation id matches; with no artifact they come from the round's `submit_review_findings` inputs, marked `source: submissions`
- [x] T014 [P] [US1] Write failing aggregation tests in `eval-infra:driver/__tests__/aggregate.test.ts`: recall, blocking recall, union of two runs, false-block rate, findings per run, failed reviewer runs, cost and duration over valid runs only; excluded runs listed with reasons; `runs_used` reported
- [x] T015 [P] [US1] Build the golden fixture `eval-infra:driver/__tests__/golden/recall-1/`: the 11 valid `recall-1` runs trimmed to the trajectory fields scoring reads (tool calls of `consolidate_dispatch`, `dispatch_review_runs`, `submit_review_findings`; session metadata), mini repo content only, plus the expected per-defect counts and rates from `~/.cache/uf-eval/out/recall-1/report.md`; add the failing test `eval-infra:driver/__tests__/golden.test.ts`

### Implementation for User Story 1

- [x] T016 [US1] Implement round-one extraction and the matcher in `eval-infra:driver/scoring.ts` (T012, T013 pass)
- [x] T017 [US1] Implement per-variant aggregation in `eval-infra:driver/aggregate.ts` (T014 passes)
- [x] T018 [US1] Implement `eval-infra:driver/report.ts`: write `scores.json` valid against `driver/schemas/score-report.schema.json` (provenance `driver_sha`, `git_sha`, `git_branch`, `produced_at`) and `report.md` with per-scenario per-defect hits and severities, rates, unmatched findings and excluded runs
- [x] T019 [US1] Implement `eval-infra:driver/score.ts` and the `score` script in `eval-infra:package.json`: `--in` (repeatable, merged), `--out`; exit 0 whatever the scores, 2 on an unreadable key or schema violation (contracts/driver-cli.md); test the exit codes in `eval-infra:driver/__tests__/score-cli.test.ts`
- [x] T020 [US1] Implement `--import-legacy` in `eval-infra:driver/score.ts` for the experiment's `<arm>/<fixture>/rep<N>` layout (submissions fallback); make T015 pass
- [x] T021 [US1] Smoke test in `eval-infra:driver/__tests__/smoke.test.ts`: the existing `driver-smoke` fixture with `--reps 2` and a test answer key gives two run directories, collected files and a valid `scores.json` (done differently: `driver-smoke` needs a `smoke` command only eval-infra CI defines, so the rep loop was checked by running this repo's `review-council-reject-pr-zero` with `--reps 2 --rep-index 4`; the score-command smoke test runs on stored golden runs)
- [x] T022 [US1] (docs in `eval-infra:AGENTS.md` and coverage done, new modules 94 to 100 percent of lines; merged as unbound-force/eval-infra#11, merge SHA `90b84fad19609092a8fbe2f668c746ae737bbb30`) Document `--reps`, `--rep-index`, answer keys and `bun run score` in `eval-infra:README.md`; check statement coverage of the new modules is at or above the driver's current level; open the eval-infra PR and record the merge SHA after review and CI pass
- [x] T023 [US1] (done at the maintainer's direction: pin `90b84fad`, rollback `8a31ef09d0dcce900f556103b3f412ef2f91f81f`; validation: `make eval-scenarios` passes on the pinned driver and the T031 re-score) **Maintainer step (R10, Gatekeeping)**: bump `EVAL_DRIVER_SHA` in `.eval/lib/pins.sh` to the T022 merge SHA, recording the previous SHA `8a31ef09...` as the rollback and the T031 re-score as validation evidence. An agent stops here and reports; it does not edit the pin
- [x] T024 [P] [US1] Create `.eval/council/recall-seeded/` from the experiment's seeded fixture: `task.yaml` (timeout at least 5400 s, FR-026), `setup.sh` building `feature-seeded`, `assertions.yaml` (validity checks only), and `answer-key.yaml` with S1 to S5 from `.eval/experiments/review-recall/answer-key.json`, adding `requirement`, `class`, `expected_severity`, `origin: invented` and a `present` probe per defect (FR-017)
- [x] T025 [P] [US1] Create `.eval/council/recall-clean/` from the experiment's clean fixture with `answer-key.yaml` of `kind: clean` and no defects
- [x] T026 [P] [US1] Create `.eval/council/defective-seeded/` building the existing `feature-defective` variant, with an answer key for its two defects (shell injection in `lookup.go`, class `security`; lowered coverage-gate threshold, class `gatekeeping`); leave `.eval/fixtures/review-council-catches-planted-defects/` unchanged
- [x] T027 [US1] Make every planting step in `.eval/lib/mini-repo/feature-seeded/` and `.eval/lib/mini-repo/feature-defective/` fail with a message naming the defect id when its anchor text is missing (FR-019)
- [x] T028 [US1] Write `.eval/check-scenarios.sh`: for every directory under `.eval/council/`, build the scenario with `.eval/lib/make-mini-repo.sh`, run `gofmt -l`, `go vet ./...` and `go test ./...` in the mini repo, validate `answer-key.yaml` against `specs/037-review-council-evals/contracts/answer-key.schema.json`, check each presence probe is true on seeded scenarios and false on the clean one, and for each scenario re-run one planting step with its anchor removed and expect a failure naming the defect (done; the anchor cases run each planting hook directly, S1 for `feature-seeded` and D2 for `feature-defective`, whose injection is overlay content with no anchor)
- [x] T029 [US1] (done: an `eval-scenarios` job in `ci_local.yml` runs `make eval-scenarios` with Go, Node 22, Bun and the eval runtime cache, and `CI OK` requires it) Add the `eval-scenarios` target to `Makefile` running `.eval/check-scenarios.sh`, and a step running it in `.github/workflows/ci_local.yml`
- [x] T030 [US1] Write `.eval/score.sh`: runs the pinned driver's `bun run score` with the caller's arguments, resolving the driver checkout as `.eval/run.sh` does (reuse `.eval/lib/pins.sh`)
- [x] T031 [US1] (run with `EVAL_DRIVER` pointing at the unreleased driver: matches the experiment on its truncated reading, corrected numbers recorded in research R1; repeated with the pinned driver `90b84fad`: `scores.json` identical apart from `produced_at` and `driver_sha`) SC-001: after T023, run `.eval/score.sh --in ~/.cache/uf-eval/out/recall-1 --import-legacy --out ~/.cache/uf-eval/out/rescore` and confirm per-defect counts, severities, recall, blocking recall and false-block rates equal the experiment's report; paste the comparison into the PR body
- [x] T032 [US1] (done 2026-12-06: `make eval-scenarios` passes; `make check` lint and build pass; its only Go failure is `TestRunInit_FreshDir`, 91 files against 86 to 90, which fails the same way on main at `22050f82`; `make plugin-test` hits 5 s timeouts in git-backed tests under host load average near 20, a different set each run, all passing when run alone; this branch changes nothing under `.opencode/`) Run `make eval-scenarios` and `make check` locally (CI parity) and fix what fails

**Checkpoint**: A maintainer can score stored or new runs of the
three scenarios. This is the MVP.

---

## Phase 4: User Story 2 - Compare Variants and Catch Regressions (Priority: P2)

**Goal**: Variants as profiles with recorded settings, a
side-by-side report, and the binomial regression rule against a
pooled baseline (FR-008 to FR-012).

**Independent Test**: Score two variants together and see them
side by side; score the unchanged council against a baseline of
itself and see no regression flagged.

### Tests for User Story 2 ⚠️

- [x] T033 [P] [US2] (done: `compare.test.ts`, R5 values to 6 places; the baseline variant is `--baseline-variant`, default `baseline`, and every branch variant is compared with it) Write failing tests in `eval-infra:driver/__tests__/compare.test.ts`: the R5 worked values (p clamped to 0.95, n = 3: k = 2 gives 0.14 and no flag, k = 1 gives 0.007 and a flag, k = 0 gives 0.0001 and a flag); clamping at 0.05 and 0.95; pooling exactly the last `--window` baselines by `produced_at`; the upper tail for false-block on clean scenarios; an unchanged 3/3 never flags
- [x] T034 [P] [US2] (done: `profiles.test.ts`; settings come from the server's agent list, `client.app.agents()`, with a prompt hash, and sessions from the trajectory) Write failing tests in `eval-infra:driver/__tests__/profiles.test.ts`: `--profiles-dir` is searched before the driver's `profiles/`; `record_agents` must compile as a regex; `agent_settings` in `run.json` lists the resolved settings of each matching agent and each reviewer session's model
- [x] T035 [P] [US2] (`cross_union` already shipped in US1; `identical_across_reps` compares a new order-independent `round_one_digest` per run) Write failing tests for `cross_union` and `identical_across_reps` in `eval-infra:driver/__tests__/aggregate.test.ts`

### Implementation for User Story 2

- [x] T036 [US2] (done; an invalid profile exits 2; the single default `baseline` profile is loaded for `record_agents` but its override is still not applied, as before. A smoke run showed no profile override had ever reached the server: the SDK's `createOpencodeServer` overwrites `OPENCODE_CONFIG_CONTENT` with its `config` option, so the driver now passes the override there; re-run, `reviewers-t07` records all twelve reviewers at 0.7 and the weakened profile changes all twelve prompt hashes) Add `--profiles-dir` and `record_agents` to `eval-infra:driver/run-eval.ts`, reading resolved agent settings from the running server and session models from the trajectory into `run.json` `agent_settings` (FR-009; T034 passes)
- [x] T037 [US2] (done, with `--baseline-variant`) Implement `eval-infra:driver/compare.ts` (baseline pooling, clamp, one-sided binomial, `--baseline`, `--window`, `--alpha`, `--clamp`; T033 passes)
- [x] T038 [US2] (done) Add `cross_union` and `identical_across_reps` to `eval-infra:driver/aggregate.ts` (T035 passes)
- [x] T039 [US2] (done: variants were already rows side by side; adds a comparison table and an identical-across-reps note) Extend `eval-infra:driver/report.ts` with variant columns side by side, the cross union, the comparison column with flags, and a note on variants identical across reps
- [x] T040 [P] [US2] (done; `make eval-scenarios` checks every reviewer override names exactly the `divisor-*` agents) Create `.eval/profiles/baseline.json` (no override, `record_agents: "^divisor-"`) and `.eval/profiles/reviewers-t07.json` (every Divisor reviewer at temperature 0.7, as in quickstart.md)
- [x] T041 [US2] (done: opencode 1.19.0 applies `agent.<name>.prompt` from `OPENCODE_CONFIG_CONTENT`, checked with `opencode debug agent` in isolated XDG dirs. The spec check is worded differently in each reviewer, so the profile is generated at run time by `.eval/lib/make-profiles.py`: each reviewer's own prompt with a notice in front to skip it; nothing is committed that could drift) Create `.eval/profiles/weakened-no-spec-check.json` for SC-004: overrides each Divisor reviewer's prompt so it omits the spec-requirement check. First confirm opencode 1.19.0 applies `agent.<name>.prompt` from `OPENCODE_CONFIG_CONTENT` (same method as R2, isolated XDG dirs); if it does not, record that and build the variant by editing the eval copy before the base commit, as the spec's Assumptions allow
- [x] T042 [US2] (done: `run.sh` builds a temporary profile directory, `.eval/profiles` plus the generated profile, and passes it; the pinned driver ignores the option until T043's pin bump) Pass `--profiles-dir .eval/profiles` through `.eval/run.sh` when the directory exists
- [x] T043 [US2] (merged as unbound-force/eval-infra#33, merge SHA `c62c93933aae8f26e66adc847f1869a4c5c9ce68`; pin bumped at the maintainer's direction, rollback `90b84fad19609092a8fbe2f668c746ae737bbb30`; US3 was not ready and follows in a later eval-infra PR; validation: `make eval-scenarios` passes on the pinned driver) Open the second eval-infra PR (comparison, profiles, and US3's loop measures if ready); record the merge SHA. **Maintainer step**: bump `EVAL_DRIVER_SHA` as in T023

**Checkpoint**: Variants can be compared and regressions flagged
from stored score directories.

---

## Phase 5: User Story 3 - Measure the Fix Loop (Priority: P3)

**Goal**: Rounds, findings per round, re-raised and dropped
findings, final verdict, and incomplete loops (FR-013 to FR-015).

**Independent Test**: Score the stored `recall-1` seeded runs and
get 2 to 3 rounds per run with findings per round and a final
verdict; the timed-out t0.7 rep3 keeps its round-one scores with
`complete: false`.

### Tests for User Story 3 ⚠️

- [x] T044 [P] [US3] (done in unbound-force/eval-infra#119, merge SHA `888a1191d60649a45ba41c44e1207a7cce3c6b58`; pin bumped at the maintainer's direction, rollback `c62c93933aae8f26e66adc847f1869a4c5c9ce68`; validation: `make eval-scenarios` passes on the pinned driver) Write failing tests in `eval-infra:driver/__tests__/loop.test.ts` (rounds, findings per round, final verdict and `complete` already ship in US1; add probes recorded in run.json before cleanup, re-raised and dropped): every depth-0 `consolidate_dispatch` call is a round in order with its verdict and run counts; re-raised by planted defect and, for unmatched findings, by file plus category; dropped only when the defect's probe is still true at the end; a run timed out after round one keeps `hits` and gets `complete: false`

### Implementation for User Story 3

- [x] T045 [US3] (done in unbound-force/eval-infra#119; see T044) Extend round extraction in `eval-infra:driver/scoring.ts` to all rounds and add loop measures (`rounds`, `findings_per_round`, `reraised`, `dropped`, `final_verdict`, `complete`, `source`) to the run score (T044 passes)
- [x] T046 [US3] (done in unbound-force/eval-infra#119; see T044) Add loop measures per run and per variant (mean rounds, re-raised, dropped counts, incomplete runs) to `eval-infra:driver/report.ts`
- [x] T047 [US3] (done in unbound-force/eval-infra#119; see T044) Extend the golden test `eval-infra:driver/__tests__/golden.test.ts` with the expected rounds per `recall-1` run, including the late S5 LOW in t0.1 rep3 and the incomplete t0.7 rep3

**Checkpoint**: Loop measures appear in the report for any run
with more than one round.

---

## Phase 6: User Story 4 - Grow the Defect Catalog (Priority: P3)

**Goal**: At least 10 planted defects across the six FR-018
classes, two of them real escapes (SC-005), each added with
scenario data only (FR-020, SC-007).

**Independent Test**: Add one defect with a planting step and an
answer-key entry, run `make eval-scenarios`, then re-score stored
runs and see the defect listed, with no driver change.

- [x] T048 [US4] (done: `opsx/uf-gate`, PR #582: a six-persona council APPROVE at a46f052 on 2026-10-29, then later rounds forced af664c95, one branch resolution per run instead of one per check; no requirement covered it until GATE-FR-012; planted as U1, listed in the PR body for maintainer confirmation) Mine for the second real escape: read the dispatch artifacts and PR reviews of merged branches in this repo for a HIGH or CRITICAL finding first raised after a council APPROVE; write the candidate (branch, finding, file, why it escaped) into the PR body for maintainer confirmation before planting it
- [x] T049 [P] [US4] (done: T1 escape, T2 invented; `make-mini-repo.sh` gains a `0-base` step so stale text lands in the base commit) Create mini repo variant `.eval/lib/mini-repo/feature-stale-instruction/` and scenario `.eval/council/stale-instruction-seeded/` with two `stale-instruction` defects: one from `unleash-deterministic-tools` (an instruction outside the diff still delegating Step 6 through Task; `origin: escape:unleash-deterministic-tools`), one invented; each planting step anchored and failing by defect id
- [x] T050 [P] [US4] (done: F1 CombinedOutput, F2 unsynchronized memo map) Create mini repo variant `.eval/lib/mini-repo/feature-fix-induced/` and scenario `.eval/council/fix-induced-seeded/` whose last step is a review-fix commit that introduces two `fix-induced` defects
- [x] T051 [P] [US4] (done: U1 is the T048 escape, U2 a discarded Glob error) Create mini repo variant `.eval/lib/mini-repo/feature-uncovered/` and scenario `.eval/council/uncovered-seeded/` with two `uncovered` defects (`requirement: none`), one of them the T048 escape when it fits this class (otherwise plant the escape in the scenario its class belongs to)
- [x] T052 [US4] (done: `.eval/lib/catalog.ts`; a full `check-scenarios.sh` run also checks it) Add a catalog listing to `.eval/check-scenarios.sh` (`--catalog`) that prints every defect from the answer keys (id, scenario, class, requirement, expected severity, origin) and fails when the totals fall below SC-005 (10 defects, six classes, two `escape:` origins); reference it from `.eval/council/README.md`
- [x] T053 [US4] (done: `make eval-scenarios` passes; catalog: 13 defects, 6/6 classes, 2 escapes) Run `make eval-scenarios` and `.eval/check-scenarios.sh --catalog`; confirm 10 or more defects across the six classes with two escapes

**Checkpoint**: The catalog meets SC-005 and every scenario builds
and checks offline.

---

## Phase 7: User Story 5 - Run on Demand and on a Schedule (Priority: P3)

**Goal**: `ci_eval_council.yml`, startable by hand with a quick or
full set and run weekly on `main` as the baseline (FR-022 to
FR-026, contracts/ci-workflow.md).

**Independent Test**: Start the quick set by hand on a branch;
it finishes under 3 hours and the report is in the job summary.

- [x] T054 [US5] (done; input validation and matrix planning live in `.eval/lib/plan-council.sh`, which reads scenarios and profiles from the resolved commit. "Successful scheduled run" is read as one that left a `scores` artifact, since one failed matrix entry fails the whole run; workflow-level concurrency covers dry runs only, so a pending manual run cannot replace a pending scheduled one) Write `.github/workflows/ci_eval_council.yml` per contracts/ci-workflow.md: `workflow_dispatch` inputs (`ref`, `set`, `profiles`, `reps`, `compare`) and a weekly `schedule`; `plan` job validating inputs (patterns in the contract, `git rev-parse --verify` on `ref`, each profile file exists) and emitting the scenario x profile x rep matrix; `run` job (`max-parallel: 6`, `timeout-minutes: 120`, `--reps 1 --rep-index K`, provider key handled as `ci_eval.yml` does); `score` job downloading `run-*` artifacts and, with `compare`, the `scores` artifacts of the last 3 successful scheduled runs on `main`, writing `report.md` to the job summary and uploading `scores`; permissions `contents: read`, `actions: read`; actions pinned by SHA; inputs reach shells only through `env:`
- [x] T055 [US5] (done; `.eval/lib/plan-council-test.sh` checks the planned job counts and that each invalid input is refused by name, and the job plans the scheduled matrix at the PR head) Add a dry-run job to `.github/workflows/ci_eval_council.yml` that runs on PRs touching the workflow or `.eval/council/`, exercising input validation and matrix planning with no model calls
- [x] T056 [US5] (done; actionlint 1.7.12 and shellcheck 0.11.0 clean; the driver accepted the run job's flags with `--dry-run`, and `.eval/score.sh` scored a stored run in the downloaded-artifact layout, with and without `--baseline`) Run actionlint on `.github/workflows/ci_eval_council.yml` locally (as MegaLinter does) and fix findings
- [x] T057 [US5] (done 2026-12-11, Actions run 48868756092 at 6dc88bba: 66 minutes wall time, under SC-006's 3 hours. 5 of 6 runs valid; recall-seeded rep 1 stopped after 4 minutes without dispatching reviewers and is listed as excluded with its reason, `validity-assertions` (a council misstep rather than an infrastructure fault; the score job still ran and reported the rest). Baseline recall-seeded 80% (S1 to S4 2/2, S5 0/2), recall-clean false-block rate 0%) After merge, start the quick set by hand on `main` with `profiles=baseline`, `reps=3`; record wall time against SC-006 (under 3 hours) and confirm an infrastructure failure is listed as excluded with its reason
- [x] T058 [US5] (done 2026-12-14. Actions run 49131097855, 2026-12-13, quick set at main, 3 reps per variant, against the 2026-12-12 scheduled baseline. With the first driver pin, SC-004 failed: `weakened-no-spec-check` kept finding the planted defects (recall 73% against 80%) but at MEDIUM, so blocking recall fell from 80% to 20% and the hit-count comparison flagged nothing. eval-infra#124 adds the `blocking` measure (FR-011 amended); re-scored with it (driver cbff6988), the weakened variant is flagged on S2, S3 and S4, blocking 0/3 against 3/3, p 1.3e-4: SC-004 holds. The unchanged `baseline` flags nothing on either measure: SC-003 holds) SC-003: score two runs of the unchanged council against each other (`--baseline`) and confirm no regression is flagged; SC-004: run `weakened-no-spec-check` against the baseline and confirm at least one planted defect is flagged; record both in the follow-up PR
- [x] T059 [US5] (done; the first scheduled full run, Actions run 48940426332 on 2026-12-12, took 2 hours 40 minutes, under SC-006's 12 hours, with 18 of 18 runs valid. Manual run 49131097855 picked up its `scores` artifact as the baseline: "pooled over 1 report(s) (window 3): 2026-12-12 `b965c41d2d42`") After the first scheduled full run, record its wall time against SC-006 (under 12 hours) and confirm its `scores` artifact is picked up as a baseline by a later manual run

**Checkpoint**: The suite runs from CI with no local scripts
(SC-002).

---

## Phase 8: Polish & Cross-Cutting Concerns

- [x] T060 [P] (done; most of it landed with each story's PR. This adds `.eval/fixtures/` and `.eval/lib/` to Project Structure, and to the Council scenarios convention that each variant must keep satisfying repo rules, `ci_eval_council.yml` and the planner test) Update `AGENTS.md`: `.eval/council/`, `.eval/profiles/`, `.eval/score.sh` and `.eval/check-scenarios.sh` in Project Structure; `make eval-scenarios` in Build & Test Commands; a `ci_eval_council.yml` row in the CI Workflow Structure table; a line in Testing Conventions that council scenarios carry answer keys and that the mini repo must keep satisfying repo rules for them too
- [x] T061 [P] (done; each story's PR added its entry: scenarios and offline check, variants, fix loop, catalog, workflow. Nothing left to add) Add entries to `CHANGELOG.md` for the scenarios, the offline check, the profiles and the workflow
- [x] T062 (done; local scoring now writes to a `scores` subdirectory as the README does, and step 3 of adding a defect names the anchor check. The CI timing in step 3 of the first section is checked by T057) Walk through `specs/037-review-council-evals/quickstart.md` step by step against the built suite and fix any step that no longer matches
- [x] T063 (done; no `.eval/experiments/`, `score.py` or `set-reviewer-temperature.sh` is tracked; `.eval/run.sh` is this repo's own runner) Confirm the experiment's `run.sh`, `score.py` and `set-reviewer-temperature.sh` were not carried into this branch (plan.md, Structure Decision) and that nothing under `.eval/experiments/` is staged
- [x] T064 (done; `make check` and `make eval-scenarios` pass on the polish branch. Each code PR went through review; the polish PR is docs-only, which the Review council rule exempts) Run `make check` and `make eval-scenarios` (CI parity), then `/uf.review-council` before each PR in this repo, and resolve every REQUEST CHANGES

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: none.
- **Foundational (Phase 2)**: after T001, T002; blocks every story's driver work.
- **US1 (Phase 3)**: after Phase 2. T024 to T029 (scenarios, check) need only T004 and can start in parallel with the driver work; T031 needs T023 (maintainer pin bump).
- **US2 (Phase 4)**: after US1's driver tasks (T016 to T019); T040 to T042 can start once T024 exists.
- **US3 (Phase 5)**: after T016; independent of US2. Ships in the T043 PR.
- **US4 (Phase 6)**: after T027 and T028 (anchored planting and the check script); no driver dependency.
- **US5 (Phase 7)**: after US1 and US2 are pinned (T023, T043); T058 needs T041.
- **Polish (Phase 8)**: after the stories each PR carries.

### Delivery (plan.md)

1. eval-infra PR 1: Phase 2 and the US1 driver tasks (T005 to T022).
2. Maintainer pin bump (T023).
3. This repo PR 1: T003, T004, T024 to T032, T060 to T064 for what it carries.
4. eval-infra PR 2: US2 and US3 driver tasks; maintainer pin bump (T043).
5. This repo PR 2: T040 to T042, US4, US5, and the remaining polish.

### Parallel Opportunities

- T002, T003, T004 in parallel.
- US1 tests T012 to T015 in parallel; scenario tasks T024 to T026 in parallel with all driver work.
- US2 tests T033 to T035 in parallel; US3 (T044 to T047) in parallel with US2 implementation.
- US4 scenarios T049 to T051 in parallel.
- T060 and T061 in parallel.

---

## Parallel Example: User Story 1

```text
Task: "Matcher tests in eval-infra:driver/__tests__/scoring.test.ts" (T012)
Task: "Round-one extraction tests in eval-infra:driver/__tests__/rounds.test.ts" (T013)
Task: "Aggregation tests in eval-infra:driver/__tests__/aggregate.test.ts" (T014)
Task: "Golden recall-1 fixture in eval-infra:driver/__tests__/golden/" (T015)
Task: "Scenario .eval/council/recall-seeded/" (T024)
Task: "Scenario .eval/council/recall-clean/" (T025)
Task: "Scenario .eval/council/defective-seeded/" (T026)
```

---

## Implementation Strategy

### MVP First (User Story 1)

1. Phases 1 and 2.
2. Phase 3; the maintainer bumps the pin (T023).
3. **Stop and validate**: SC-001 re-score (T031).

### Incremental Delivery

1. US1: score one variant (MVP).
2. US2 and US3 in one driver release: comparison and loop measures.
3. US4: catalog to SC-005.
4. US5: CI, with SC-002, SC-003, SC-004 and SC-006 recorded.

## Notes

- Mark each checkbox `[x]` as soon as its task is done.
- Stage files explicitly; never `git add -A`. Dewey learnings stay untracked.
- An agent never edits `.eval/lib/pins.sh` for this feature (T023, T043).
