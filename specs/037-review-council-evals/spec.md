# Feature Specification: Review Council Evals

**Feature Branch**: `speckit/037-review-council-evals`
**Created**: 2026-12-01
**Status**: Draft
**Input**: User description: "Can this work be adapted to become
evals in the org-eval repo so we can test various changes to the
review-council?" ("this work" is the review-recall experiment:
a mini repo with planted defects, a clean control, temperature
arms, a runner, and a scorer.)
**Repositories**: unbound-force/unbound-force (scenarios, defect
catalog), unbound-force/eval-infra (eval driver: repetition,
scoring, comparison)

## Background

The review-recall experiment (run `recall-1`, 2026-11-30) ran
`/uf.review-council` 12 times: a change with five planted defects
and a correct change, each at reviewer temperature 0.1 and 0.7,
three repetitions each. It found:

- Both temperatures found the same four defects in every valid
  run; a second run of either arm added nothing.
- Severity varied between runs of the same arm (one defect came
  back CRITICAL, HIGH, HIGH), so blocking recall (53% and 70%)
  moved while recall (80%) did not.
- No run caught a weakened test that no spec requirement covers.
- No run blocked the correct change.
- Each run took 30 to 60 minutes; one hit the 90-minute limit.

The experiment answered one question once, with scripts outside
the eval driver. Every future council change (prompt edits, new
reviewers, model or setting changes, the `review-convergence`
fix loop) raises the same question: does the council still find
what it found before, without blocking correct work? This
feature makes that question a repeatable eval.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Score a Council Change Against Planted Defects (Priority: P1)

A maintainer changes the review council (an agent prompt, a
command step, a tool) on a branch. They run the council eval
suite on that branch and get a report that says, for each
planted defect, how often the council found it and at what
severity, how often it blocked a correct change, how many
findings it raised, and what the runs cost.

**Why this priority**: This is the core value. Without it, a
council change is judged by reading one review by eye, which
the experiment showed is misleading: a single run hides the
severity spread and the misses.

**Independent Test**: Run the suite on an unchanged branch and
check that the report shows per-defect hit counts, severities,
the false-block rate, and cost, produced by the eval driver
without any experiment-specific script.

**Acceptance Scenarios**:

1. **Given** the seeded scenario and its answer key, **When**
   the suite runs with three repetitions, **Then** the report
   lists each planted defect with the number of runs that found
   it and the highest severity each run gave it.
2. **Given** the clean scenario, **When** the suite runs,
   **Then** the report shows the share of runs that raised any
   CRITICAL or HIGH finding (the false-block rate) and the mean
   number of findings per run.
3. **Given** a finding that matches no planted defect, **When**
   the report is written, **Then** that finding is listed in
   full under unmatched findings so a person can check whether
   the answer key missed a description.
4. **Given** the 11 valid runs from `recall-1`, **When** they
   are scored by the new scorer, **Then** the per-defect hit
   counts, recall, blocking recall, and false-block rates equal
   the experiment's report.

---

### User Story 2 - Compare Variants and Catch Regressions (Priority: P2)

A maintainer wants to know whether a change is better, worse,
or the same as what is on `main`, or which of two settings
(a model, a reviewer temperature, a reviewer list) does better.
They run the suite for each variant and get one side-by-side
report, with a regression flagged only when the difference is
larger than run-to-run variation.

**Why this priority**: Scoring one variant (US1) is useful on
its own; comparison is what turns it into a guard against
regressions. It depends on US1's scores.

**Independent Test**: Run two variants on the same scenarios
and check the report shows both side by side; run the same
variant twice and check no regression is flagged.

**Acceptance Scenarios**:

1. **Given** two named variants, **When** the suite runs both,
   **Then** the report shows each variant's per-defect hit
   counts, recall, blocking recall, false-block rate, and cost
   in adjacent columns.
2. **Given** a stored baseline from `main`, **When** a branch's
   results find a planted defect in fewer runs than the
   baseline by more than the allowed margin, **Then** that
   defect is flagged as a regression.
3. **Given** two runs of the unchanged council, **When** they
   are compared, **Then** no regression is flagged.
4. **Given** a variant that changes a reviewer setting, **When**
   the variant runs, **Then** the run records the setting each
   reviewer actually ran with, so a variant whose setting did
   not take effect is visible.

---

### User Story 3 - Measure the Fix Loop, Not Just the First Round (Priority: P3)

A maintainer changes how the council behaves after round one
(for example the `review-convergence` change: a finding ledger,
reporting filters, convergence rules). They need measures of
the whole loop: how many rounds it took, how many findings were
raised again after a fix, whether a planted defect was dropped
between rounds, and the final verdict.

**Why this priority**: The data that started this work showed
late-round findings and non-converging loops are where review
time is lost. First-round recall (US1) cannot see them.

**Independent Test**: Run the seeded scenario through the full
fix loop and check the report gives rounds to verdict, findings
per round, re-raised findings, and the final verdict per run.

**Acceptance Scenarios**:

1. **Given** a council run that loops, **When** it is scored,
   **Then** the report gives the number of rounds, the number
   of findings in each round, and the final verdict.
2. **Given** a planted defect found in round one, **When** a
   later round no longer reports it and the code was not fixed,
   **Then** the report counts it as dropped.
3. **Given** a run that hit its time limit after round one,
   **When** it is scored, **Then** its round-one scores count,
   and its loop measures are marked incomplete rather than
   discarded.

---

### User Story 4 - Grow the Defect Catalog (Priority: P3)

A maintainer finds a defect that slipped past the council on a
real branch. They add it to the catalog as a planted defect, in
the right scenario, with its expected severity and class, so
every later council change is tested against it.

**Why this priority**: Five defects in one scenario measure one
change shape. The defects that matter most are the ones that
escaped review in practice, and those differ from the planted
ones (one was a stale instruction in a file outside the diff).

**Independent Test**: Add one planted defect and its answer-key
entry without editing the eval driver, then run the suite and
see the new defect in the report.

**Acceptance Scenarios**:

1. **Given** a new planted defect, **When** a maintainer adds
   it, **Then** only scenario data changes (the planting step
   and the answer key), not the driver.
2. **Given** a planting step whose target text no longer exists
   in the scenario, **When** the scenario is built, **Then** the
   build fails with a message naming the defect, instead of
   silently producing a scenario without it.
3. **Given** the catalog, **When** a maintainer reads it, **Then**
   each defect states the requirement it breaks (or that none
   does), its class, its expected severity, and where it came
   from (invented, or an escape on a named branch).

---

### User Story 5 - Run on Demand and on a Schedule Within Budget (Priority: P3)

A maintainer starts the suite from CI by hand for a branch, and
the suite also runs on a schedule against `main` to refresh the
baseline. Because each run is long, there is a quick subset for
checking a change in a couple of hours and a full set for the
scheduled run.

**Why this priority**: The suite is only useful if it runs
without someone babysitting a terminal for a day. It builds on
US1 and US2.

**Independent Test**: Start the quick subset from CI by hand and
check it finishes within its budget and posts the report to the
job summary.

**Acceptance Scenarios**:

1. **Given** a branch, **When** a maintainer starts the suite by
   hand and chooses the quick subset, **Then** it finishes
   within the quick budget and the report appears in the job
   summary.
2. **Given** the schedule, **When** the full suite runs against
   `main`, **Then** its results are kept as the next baseline.
3. **Given** a run that fails for an infrastructure reason (the
   model endpoint errors out, the run times out before round
   one), **When** the suite finishes, **Then** the report lists
   it as excluded with the reason, and the other runs are still
   scored.

### Edge Cases

- A run's model endpoint returns errors and the driver retries:
  the run counts if it produced a first round; retries are
  noted in the report.
- A reviewer fails in a round: the run counts, and the report
  shows failed reviewer runs per variant, since a missing
  reviewer lowers recall for reasons unrelated to the change.
- One finding matches two planted defects: both count as found.
- Two findings match the same planted defect at different
  severities: the defect counts once, at the highest severity.
- A reviewer describes a planted defect in words the answer key
  does not match: it appears under unmatched findings; the
  answer key is corrected, then the stored runs are re-scored
  without being run again.
- A variant's setting does not reach the model (the endpoint
  ignores it): the run records the setting sent; identical
  results across variants are called out in the report as a
  possible sign of this.
- The scenario's mini repo drifts from this repo's own rules
  (constitution, numbering, coverage format): the scenario build
  fails, as the existing council fixtures already require.
- Fewer valid runs than requested: rates are computed over the
  valid runs, and the report shows the count used.

## Requirements *(mandatory)*

### Functional Requirements

**Scoring (eval driver)**

- **FR-001**: The eval driver MUST support repeating each
  fixture a requested number of times per variant, and MUST
  store each repetition's trajectory and assertion results
  separately.
- **FR-002**: The eval driver MUST support an answer key per
  fixture that lists planted defects, each with a file pattern,
  one or more text patterns that must all match a finding, a
  class, and an expected severity.
- **FR-003**: The eval driver MUST score a run's first-round
  findings against the answer key: which defects were found, at
  what highest severity, and which findings matched no defect.
- **FR-004**: The eval driver MUST score a fixture marked as a
  clean control by the share of runs with any CRITICAL or HIGH
  finding and by the mean number of findings per run.
- **FR-005**: The eval driver MUST aggregate across repetitions
  per variant: per-defect hit counts with each run's severity,
  mean recall, mean blocking recall (CRITICAL or HIGH), the
  recall of two runs combined, false-block rate, findings per
  run, failed reviewer runs, and cost and duration.
- **FR-006**: The eval driver MUST re-score stored runs from
  their trajectories without running the council again.
- **FR-007**: The eval driver MUST exclude a run from scores
  when it has no trajectory, fails its fixture's validity
  checks, or has no first round, and MUST list each excluded
  run with its reason.

**Variants and comparison (eval driver)**

- **FR-008**: The eval driver MUST let a variant set the model
  and per-agent settings (at least temperature) for the agents
  a fixture names, without editing the files under review.
- **FR-009**: The eval driver MUST record, per run, the model
  and per-agent settings each reviewer was dispatched with.
- **FR-010**: The eval driver MUST produce one report comparing
  all variants of a suite run side by side, including the
  recall of one run from each of two variants combined.
- **FR-011**: The eval driver MUST compare a suite run with a
  stored baseline and flag a planted defect as regressed only
  when its hit rate falls by more than a margin that accounts
  for the number of repetitions on each side; the margin MUST
  be configurable. The rule MUST apply both to runs that found
  the defect and to runs that found it at a blocking severity
  (CRITICAL or HIGH), so a council that still finds a defect
  but no longer blocks on it is flagged (amended during
  implementation: the hit rate alone missed SC-004's weakened
  variant, which kept finding defects at MEDIUM).
- **FR-012**: The eval driver MUST flag a false-block rate rise
  on a clean control by the same rule as FR-011.

**Fix-loop measures (eval driver)**

- **FR-013**: The eval driver MUST report, per run, the number
  of review rounds, findings per round, findings raised again
  after a fix round, and the final verdict.
- **FR-014**: The eval driver MUST count a planted defect as
  dropped when a round reports it and a later round does not,
  while the defect is still present in the reviewed code.
- **FR-015**: A run that stops after round one (time limit or
  error) MUST keep its round-one scores, with its loop measures
  marked incomplete.

**Scenarios and catalog (this repository)**

- **FR-016**: This repository MUST hold the review council
  scenarios as eval fixtures: the seeded scenario, the clean
  control, and their answer keys, replacing the experiment's
  scripts.
- **FR-017**: Each planted defect MUST be documented with the
  requirement it breaks (or that none does), its class, its
  expected severity, and its origin.
- **FR-018**: The catalog MUST cover at least these classes:
  missing implementation of a spec requirement, broken contract,
  weakened test, a stale instruction in a file outside the diff,
  a defect introduced by a fix, and a defect no spec requirement
  covers.
- **FR-019**: Planting a defect MUST fail the scenario build,
  naming the defect, when its target text is absent.
- **FR-020**: Adding a planted defect MUST require changes only
  to scenario data, not to the eval driver.
- **FR-021**: The scenarios MUST keep satisfying this
  repository's own rules, as the existing council fixtures do.

**Running (CI)**

- **FR-022**: The suite MUST be startable by hand in CI for a
  chosen branch, choosing the quick subset or the full set, the
  variants, and the repetition count.
- **FR-023**: The full set MUST run on a schedule against
  `main`, and its results MUST be stored as the next baseline.
- **FR-024**: Suite results MUST be report-only: they appear in
  the job summary and as stored artifacts, and they MUST NOT
  fail a pull request's required checks.
- **FR-025**: The suite MUST stay out of the existing nightly
  command eval job, so that job's run time does not grow.
- **FR-026**: The per-run time limit for council fixtures MUST
  be at least the 90 minutes the existing council fixtures use.

### Key Entities

- **Scenario**: A mini repository change the council reviews,
  either seeded (contains planted defects) or a clean control
  (contains none).
- **Planted defect**: One deliberate departure from the
  scenario's spec or test intent, with requirement, class,
  expected severity, and origin.
- **Answer key**: The per-scenario list of planted defects and
  the patterns that decide whether a finding is a hit.
- **Variant**: A named set of settings for a suite run (model,
  per-agent settings), or the code on a given branch.
- **Run**: One council execution of one scenario under one
  variant, with its trajectory, findings per round, verdict,
  cost, and validity.
- **Score report**: The aggregate of runs per variant and the
  side-by-side comparison, including excluded runs and reasons.
- **Baseline**: The stored scores from the latest scheduled full
  run on `main`, used for regression flags.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Scoring the `recall-1` runs from what the
  experiment's scorer read (each round's first 15 findings, with
  its original patterns and its 11 runs) reproduces the
  experiment's report: the same per-defect hit counts and
  severities, recall, blocking recall, and false-block rates.
  Scoring them from the complete findings gives the corrected
  report (research R1, amended during implementation).
- **SC-002**: A maintainer gets a scored comparison of a branch
  against `main` by starting one CI job, with no local scripts.
- **SC-003**: Two suite runs of the unchanged council flag no
  regression.
- **SC-004**: A deliberately weakened council variant (one that
  drops the spec-requirement check from every reviewer) is
  flagged as a regression on at least one planted defect.
- **SC-005**: The catalog holds at least 10 planted defects
  across the six classes of FR-018, including at least two
  taken from defects that escaped review on real branches.
- **SC-006**: The quick subset finishes within 3 hours of wall
  time, and the full scheduled set within 12 hours.
- **SC-007**: Adding a planted defect and seeing it in the next
  report takes changes to scenario data only.

## Assumptions

- "The org-eval repo" is `unbound-force/eval-infra`, the eval
  driver this repository pins in `.eval/lib/pins.sh`. Driver
  capabilities (FR-001 to FR-015) land there; scenarios and the
  catalog (FR-016 to FR-021) stay here, beside the council they
  test, as the existing council fixtures do.
- Matching findings to planted defects by patterns is good
  enough, with unmatched findings listed for a person to check.
  A judge model for matching is out of scope.
- Three repetitions per variant is the default; the report
  shows how many runs each rate rests on.
- Report-only is the right first step (as `ci_eval.yml` is
  today); making the suite a required check is out of scope.
- Fix-loop measures (US3) read what the council already records
  per round; they do not depend on the `review-convergence`
  finding ledger, though that change is a primary user of them.
- Changing the per-agent settings a variant uses is assumed to
  be possible through the session configuration rather than by
  editing agent files; if not, the variant edits the eval copy
  before the base commit, as the experiment did.

## Dependencies

- `unbound-force/eval-infra`: driver changes, released and
  pinned here before this repository's fixtures can use them.
- `.eval/` in this repository: fixture layout, mini repo
  builder, guidance and stubs used by the council fixtures.
- The `review-recall` experiment files (uncommitted, on the
  `opsx/review-convergence` worktree): the starting point for
  the scenarios and answer key.
- `openspec/changes/review-convergence`: a consumer of US3's
  measures, not a prerequisite.

## Out of Scope

- Using a judge model to match findings to planted defects.
- Making the suite a required pull request check.
- Evals for `/uf.review-pr` and `/uf.triage-issue`; the driver
  capabilities should allow them later.
- Choosing the reviewer temperature or model; the suite is how
  such choices get measured.
