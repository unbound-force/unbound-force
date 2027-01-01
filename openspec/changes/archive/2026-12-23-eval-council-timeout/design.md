## Context

See `proposal.md`. Two limits apply to a council eval job: the
driver's per-run `timeout_seconds` (read from each scenario's
`task.yaml`) and the GitHub Actions job's `timeout-minutes`. The
driver limit is the one that fired: both timed-out jobs logged
"Timeout after 5400s" and then stored, scored and uploaded their
run within the job's 120 minutes.

## Goals / Non-Goals

### Goals
- Let three- and four-round council runs finish.
- Keep the job limit above the driver limit so a driver timeout
  still stores and uploads its run.

### Non-Goals
- Capping the council's review rounds inside the eval (that
  would change what the eval measures).
- Changing the older fixtures under `.eval/fixtures/` or
  `ci_eval.yml`.

## Decisions

### D1: 150-minute driver limit

The slowest finished runs took 65 to 71 minutes over three
rounds, and the two timed-out runs were cut off during round 3
or 4. 150 minutes gives each round roughly 35 minutes over four
rounds, and keeps the quick set (one wave) under SC-006's 3 hours.

### D2: 180-minute job limit

Setup takes about one minute and storing, scoring and uploading
under one more, so 30 minutes of margin above the driver limit is
ample, as the existing 120 over 90 was.

## Constitution Alignment

See `proposal.md`: III and IV PASS, I and II N/A.
