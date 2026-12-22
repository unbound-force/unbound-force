## Why

Council eval runs that loop through three or four review rounds
hit the 90-minute per-run limit (`timeout_seconds: 5400` in each
`.eval/council/<name>/task.yaml`). In the last two full runs one
job each timed out: defective-seeded rep 2 in Actions run
50101416098 (4 rounds, 32 sessions) and uncovered-seeded rep 2 in
run 50452733348 (3 rounds, 31 sessions). Their siblings that
stopped after one round finished in 19 to 25 minutes.

On `main`, multi-round runs are now the norm: 14 of 18 jobs in
run 50452733348 and 12 of 18 in run 48940426332 dispatched more
than one round, and three-round runs took 65 to 71 minutes. A run
that times out is still stored and scored, but the scores reflect
an unfinished review loop and the workflow is reported as failed.

The "Plugin dependency pre-install failed" line seen in both
timed-out logs is not the cause: all 36 jobs of the two runs log
it, including every passing one.

## What Changes

- Raise `timeout_seconds` from 5400 (90 minutes) to 9000
  (150 minutes) in the six council scenarios under
  `.eval/council/`.
- Raise the `run` job's `timeout-minutes` in
  `.github/workflows/ci_eval_council.yml` from 120 to 180, keeping
  30 minutes for setup, scoring and artifact upload above the
  driver limit.
- Update spec 037's CI workflow contract to the new job limit.

The fixtures under `.eval/fixtures/` and `ci_eval.yml` are not
changed.

## Capabilities

### New Capabilities
- None

### Modified Capabilities
- `ci`: the council eval workflow's per-run and per-job time
  limits.

### Removed Capabilities
- None

## Impact

### Files Affected

| Area | Changes |
|------|---------|
| `.eval/council/*/task.yaml` (6 files) | `timeout_seconds: 9000` |
| `.github/workflows/ci_eval_council.yml` | `timeout-minutes: 180` and its comment |
| `specs/037-review-council-evals/contracts/ci-workflow.md` | Job limit 180 |

### Run time

Worst case, a full run (18 jobs, `max-parallel: 6`) grows from
about 3 x 90 to 3 x 150 minutes, 7.5 hours, within SC-006's
12-hour budget. The quick set runs in one wave of 150 minutes,
within its 3-hour budget. Typical runs are unchanged: the limit
only matters for runs that would otherwise be cut off.

### Gate

`timeout-minutes` is a CI setting under the Gatekeeping rule. Jay
directed this change on 2026-12-22. It raises a limit and weakens
no check: FR-026 requires at least 90 minutes, and the change
keeps that.

### External Dependencies
- None

## Constitution Alignment

### I. Autonomous Collaboration

**Assessment**: N/A — no artifact formats change.

### II. Composability First

**Assessment**: N/A — no hero install or usage changes.

### III. Observable Quality

**Assessment**: PASS — fewer runs end with a scored but
incomplete review loop, so eval scores describe finished reviews.

### IV. Testability

**Assessment**: PASS — `make eval-scenarios` still checks every
scenario offline with no model calls.
