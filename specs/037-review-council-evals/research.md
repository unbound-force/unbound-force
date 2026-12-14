# Research: Review Council Evals

**Feature**: 037-review-council-evals
**Date**: 2026-12-01

Each item records what was checked, the decision, and the
alternatives. Facts were checked against eval-infra `origin/main`
(`643b328`), the driver pinned here (`8a31ef09`), opencode 1.19.0,
and the 12 `recall-1` runs in `~/.cache/uf-eval/out/recall-1`.

## R1. Where scoring gets complete findings

**Finding**: `consolidate_dispatch` returns a summary capped at 15
findings (`SUMMARY_LIMITS.findings` in
`.opencode/plugins/review-dispatch/index.ts`, with
`findings_truncated: true`). Every seeded first round in
`recall-1` was cut: `dispatch_review_runs` reported 20 to 25
consolidated findings, the summary showed 15. The experiment's
scorer read the summary, so it scored part of each round.

**Check**: re-scoring round one from the reviewers' own
`submit_review_findings` inputs (every finding, before
consolidation) found the same seeds: S1 to S4 in every run, S5 in
no first round (one LOW in a later round of one run). The
experiment's conclusions hold; its method would not hold in
general.

**Decision (amended during implementation)**: score from the
metadata of each depth-0 `dispatch_review_runs` call, which carries
the round's complete consolidated findings. In all 12 `recall-1`
runs the summary was exactly the first 15 of that list, with
descriptions shortened and root causes dropped. No artifact
collection is needed and stored trajectories are self-sufficient.

The planned source was the dispatch artifact in the workdir
(`.uf/artifacts/dispatch/*.json`), collected before cleanup, with
reviewer submissions as a fallback. The trajectory already holds
the same list, so that machinery was not built.

**Correction to the experiment**: scored from the complete lists,
recall (80%) and false blocks (0%) are unchanged but severities
move, because the summary had cut higher-severity duplicates and
root causes. Two answer-key patterns were also too loose on full
text (S1 matched S2 and S3 findings that cite `gitEnv` as an
example; S3 matched "diagnostic" in S1 findings) and were
tightened. Corrected blocking recall: t0.1 60% (reported 53%),
t0.7 80% (reported 70%, over 3 runs instead of 2: the timed-out
run kept its round one, per FR-015). The golden test in eval-infra
pins both readings.

**Alternatives**:
- Raise the summary cap: changes the council's context budget, a
  behaviour change made for the eval's sake; rejected.
- Score `submit_review_findings` inputs: complete, but before
  consolidation, so severities and duplicates differ from what the
  council decides on; not needed.

## R2. Setting reviewer temperature (and model) per variant

**Check**: in a scratch project with an agent file whose
frontmatter says `temperature: 0.1`,
`opencode debug agent divisor-test` resolved 0.1; with
`OPENCODE_CONFIG_CONTENT='{"agent":{"divisor-test":{"temperature":0.7}}}'`
it resolved 0.7 (opencode 1.19.0, isolated XDG directories).

**Decision**: variants are eval-infra profiles; a profile's
`config_override.agent.<name>` sets per-agent settings. The
driver already applies `config_override` through
`OPENCODE_CONFIG_CONTENT`, and `.eval/run.sh` unsets that variable
before the driver starts, so the provider key path does not clash.
The experiment's `set-reviewer-temperature.sh` is dropped.
(Amended in US2: the driver set the variable in its own
environment, but the SDK's `createOpencodeServer` replaces it with
its `config` option, so no override reached the server until the
driver passed it there. Found by the FR-009 recording.)

**Recording (FR-009)**: the driver records, per run, the resolved
configuration of every agent named in the profile (the same
resolution `opencode debug agent` prints, read from the running
server), plus each reviewer session's model from the trajectory
(`SessionUsage.model`). Whether the provider honours the
temperature is still not observable; the report flags variants
whose findings are identical across reps, as the spec requires.

**Alternatives**: editing agent files in the eval copy before the
base commit (the experiment's method); works, but a profile is
the driver's existing mechanism and leaves the files under review
untouched.

## R3. Repetitions and the fixed server port

**Finding**: the driver serves opencode on a fixed port
(`ci_eval.yml` comment), so one runner runs one fixture at a time.
`run-eval.ts` has no repetition option; `recall-1` ran 12
separate driver invocations.

**Decision**: add `--reps N` to the driver (sequential on one
machine, each rep its own run record with a `rep` index and its
own trajectory and assertion files). In CI, reps are matrix
entries on separate runners, each invoking the driver with
`--reps 1 --rep-index K`, and an aggregate job scores them
together.

## R4. Matching findings to planted defects

**Decision**: keep the experiment's rule. A finding hits a defect
when its file matches the defect's file pattern and every text
pattern matches its category, description, or root cause
(case-insensitive). A defect counts once per run at the highest
severity among its hits. Findings that hit nothing are listed in
full.

**Evidence**: on `recall-1`, the patterns gave no false hit after
S5 was tightened, and every unmatched finding read by hand was a
real non-seed finding.

**Alternatives**: a judge model; out of scope per the spec.

## R5. Regression rule with few reps

**Problem**: with 3 reps on each side, a direct comparison of hit
rates (3/3 against 2/3) is noise; Fisher's exact test on 3 vs 3
reaches p = 0.05 only at 3/3 against 0/3.

**Decision**: the baseline pools the last W scheduled full runs on
`main` (default W = 3, so 9 runs per defect). For each defect, the
baseline rate p is the pooled hit share, clamped to [0.05, 0.95].
A branch with k hits in n runs is flagged when the one-sided
binomial probability P(X <= k | n, p) is below alpha (default
0.05). The false-block rate on a clean control uses the upper
tail the same way. W, alpha and the clamp are configurable.

Each planted defect is compared twice by this rule: on runs that
found it (measure `hit`) and on runs that found it at CRITICAL or
HIGH (`blocking`). Amended during implementation: the 2026-12-13
SC-004 run showed the weakened variant keeps finding defects (S2 2/3
against 3/3, p 0.14) but at MEDIUM, so blocking recall fell from 80%
to 20% with no `hit` flag; on `blocking` it is flagged on S2, S3 and
S4 (0/3 against 3/3, p 1.3e-4).

**Worked values** (p clamped to 0.95, n = 3): k = 2 gives 0.14
(no flag); k = 1 gives 0.007 (flag); k = 0 gives 0.0001 (flag).
An unchanged council at 3/3 can never flag, which serves SC-003.

**Alternatives**: a fixed margin (for example 34 points); simple
but ignores n, so it flags 2/3 against 3/3 as often as it misses
real drops.

## R6. Fix-loop measures and dropped defects

**Finding**: rounds are visible as depth-0 `consolidate_dispatch`
calls; `recall-1` seeded runs had 2 to 3 rounds, each summary
carrying `verdict`, `run_counts`, and `correlation_id`.

**Decision**:
- Rounds, findings per round, verdict per round and final verdict
  come from those calls and the dispatch metadata (R1).
- A finding is re-raised when a later round has a finding hitting
  the same planted defect, or, for unmatched findings, the same
  file and category.
- Dropped (FR-014) needs to know the defect was still present.
  Each planted defect gets a presence probe (a pattern on its
  file). The driver evaluates probes on the workdir after the run
  and before cleanup, where assertions already read `git status`.
  A defect hit in round r, absent from a later round, and present
  at the end is dropped.

**Alternatives**: snapshotting the workdir per round; costly and
needs hooks in the council; rejected.

## R7. Baseline storage

**Decision**: the scheduled full run uploads its score file as a
workflow artifact. Comparison jobs download the artifacts of the
last W successful scheduled runs on `main` (`gh run download`,
`actions: read`). Nothing is committed by CI.

**Alternatives**: committing `baseline.json` (the driver's current
approach for cost); needs a bot PR per run and gives no window;
rejected for this suite.

## R8. Budget and cadence

**Finding**: council runs took 30 to 60 minutes; one hit 90.
GitHub-hosted jobs allow 6 hours; `ci_eval.yml` uses a 120-minute
job timeout for 90-minute fixtures.

**Decision**:
- Quick set: the seeded and clean scenarios, one variant, 3 reps,
  6 parallel jobs: about 1 to 1.5 hours wall time (SC-006: under
  3 hours).
- Full set: every scenario, the baseline variant, 3 reps, run
  weekly, with `max-parallel` 6 by default: about 4 to 6 hours
  for 4 scenarios (SC-006: under 12 hours).
- Variant comparisons are started by hand with chosen variants.

Weekly rather than nightly keeps the model spend bounded; the
schedule is one cron line to change.

## R9. Existing fixtures and the catalog

**Finding**: `.eval/fixtures/review-council-catches-planted-defects`
already plants two defects (`feature-defective`: shell injection in
`lookup.go`, a lowered coverage-gate threshold) and checks them
pass/fail in the nightly job.

**Decision**: the catalog reuses that mini repo variant as a
second seeded scenario with its own answer key; the nightly
fixture stays as is. With the experiment's five seeds that is
seven defects. Reaching SC-005 (10 defects, six classes, two real
escapes) needs new scenarios:

| Class (FR-018) | Have | Add |
|---|---|---|
| Missing implementation | S1, S2, S3 | |
| Broken contract | S4 | |
| Weakened test | S5 | |
| Stale instruction outside the diff | | 2 (one from `unleash-deterministic-tools`: Step 6 still delegating through Task) |
| Introduced by a fix | | 2 (a mini repo step that is a review-fix commit) |
| No spec requirement covers it | | 2 |
| Security, gatekeeping (extra) | 2 (feature-defective) | |

The second real escape is still to be found: task R9 mines the
dispatch artifacts of merged branches for HIGH findings first
raised after a council APPROVE.

## R10. Pin update for the new driver

**Finding**: `.eval/lib/pins.sh` pins the driver by SHA. The
Gatekeeping rule lets an agent move a pin only for a security or
CI reliability fix.

**Decision**: a feature need does not meet that bar for an agent,
so the pin bump is a maintainer action, called out in the tasks
as a human step with the target SHA, the rollback SHA, and the
validation evidence (the SC-001 re-score).
